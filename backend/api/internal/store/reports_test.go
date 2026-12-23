package store

import (
	"context"
	"testing"
	"time"
)

// reportOf returns one client's line of the client report.
func reportOf(t *testing.T, s *Store, id int64) *ClientReport {
	t.Helper()
	list, _, err := s.ClientReports(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("client %d is not in the report", id)
	return nil
}

func reasonsOf(t *testing.T, s *Store, id int64) map[string]string {
	t.Helper()
	list, err := s.CallList(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, c := range list {
		if c.ClientID == id {
			out[c.Reason] = c.Detail
		}
	}
	return out
}

func exec(t *testing.T, s *Store, q string, args ...any) {
	t.Helper()
	if _, err := s.db.ExecContext(context.Background(), q, args...); err != nil {
		t.Fatal(err)
	}
}

// A billed client with three screens, one free: the report counts them the way billing does, and its money stays apart.
func TestClientReportMatchesBilling(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	exec(t, s, `INSERT INTO signup_settings (id, free_screens) VALUES (1, 1) ON DUPLICATE KEY UPDATE free_screens = 1`)
	if err := s.SetPriceTiers(ctx, []PriceTier{{1, 50000}, {3, 40000}}); err != nil {
		t.Fatal(err)
	}
	id, err := s.CreateClient(ctx, "Report client", uniq("rep")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	g := Group{ClientID: id, Name: "Lobby"}
	if err := s.SaveGroup(ctx, &g); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one", "two", "three"} {
		st := Screen{ClientID: id, GroupID: g.ID, Name: name, Key: uniq("k")[:20] + name, Template: "classic", Width: 1920, Height: 1080, SlideSeconds: 5, RefreshSeconds: 60, ItemsPerPage: 6}
		if err := s.AddScreen(ctx, &st); err != nil {
			t.Fatal(err)
		}
	}
	// charging off: more screens than free ones is worth a call
	if r := reasonsOf(t, s, id); r[CallNotCharged] == "" {
		t.Fatalf("reasons with charging off = %v, want %s", r, CallNotCharged)
	}
	if err := s.SetBilled(ctx, id, true); err != nil {
		t.Fatal(err)
	}
	before, err := s.MoneyByMonth(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddCredit(ctx, id, 100000, "transfer", false); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCredit(ctx, id, 30000, "welcome", true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Buy(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	c := reportOf(t, s, id)
	b, err := s.BillingFor(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.FreeScreens != b.FreeScreens || c.Billable != b.BillableScreens || c.Off != b.Off || c.Balance != b.Balance {
		t.Fatalf("report %+v does not match billing %+v", c, b)
	}
	if c.Paid != 2 || c.MonthlySpend != 100000 || c.CashIn != 100000 || !c.Bought {
		t.Fatalf("paid %d, monthly %d, cash in %d, bought %v; want 2, 100000, 100000 (the gift is no cash), true", c.Paid, c.MonthlySpend, c.CashIn, c.Bought)
	}
	after, err := s.MoneyByMonth(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var old Money
	if len(before.Months) > 0 && before.Months[0].Month == after.Months[0].Month {
		old = before.Months[0]
	}
	m := after.Months[0]
	if m.CashHand-old.CashHand != 100000 || m.Gifts-old.Gifts != 30000 || m.Screens-old.Screens != 100000 {
		t.Fatalf("month moved by cash %d, gifts %d, screens %d; want 100000, 30000, 100000", m.CashHand-old.CashHand, m.Gifts-old.Gifts, m.Screens-old.Screens)
	}
	if got := m.Opening + m.CashOnline + m.CashHand + m.Gifts + m.Refunds - m.Screens - m.Storage; got != m.Closing {
		t.Fatalf("the month does not add up: %d, closing %d", got, m.Closing)
	}

	// the month ends in 3 days and the wallet holds 30,000: a call before the screens go dark
	exec(t, s, `UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 3 DAY) WHERE client_id = ? AND paid_until IS NOT NULL`, id)
	r := reasonsOf(t, s, id)
	if want := "Renewals of Rp 100.000 in the next 7 days, wallet holds Rp 30.000."; r[CallGoingDark] != want {
		t.Fatalf("going dark says %q, want %q", r[CallGoingDark], want)
	}
	// dealt with: off the list for that reason only
	if err := s.AddFollowUp(ctx, id, CallGoingDark, "pays on Friday"); err != nil {
		t.Fatal(err)
	}
	if r := reasonsOf(t, s, id); r[CallGoingDark] != "" {
		t.Fatalf("still listed after the follow-up: %v", r)
	}
	// the month ran out yesterday
	exec(t, s, `UPDATE screens SET paid_until = DATE_SUB(NOW(3), INTERVAL 1 DAY) WHERE client_id = ? AND paid_until IS NOT NULL`, id)
	if r := reasonsOf(t, s, id); r[CallDark] == "" {
		t.Fatalf("reasons after the month ran out = %v, want %s", r, CallDark)
	}
}

// A sign-up is billed, keeps where it came from, and is called after 3 days when no screen was ever opened.
func TestSignUpIsBilledAndCalledWhenStuck(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	email := uniq("src") + "@example.com"
	if _, err := s.SignUp(ctx, SignUpInput{Name: "From a link", Email: email, PasswordHash: "h", TimeZone: "Asia/Jakarta", LinkHash: LinkHash(uniq("tok")), Source: "instagram"}); err != nil {
		t.Fatal(err)
	}
	u, err := s.UserByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	c := reportOf(t, s, u.ClientID)
	if !c.Billed || c.Source != "instagram" || c.Verified {
		t.Fatalf("billed %v, source %q, verified %v; want true, instagram, false", c.Billed, c.Source, c.Verified)
	}
	if r := reasonsOf(t, s, u.ClientID); len(r) != 0 {
		t.Fatalf("a new sign-up is already on the call list: %v", r)
	}
	exec(t, s, `UPDATE clients SET created_at = DATE_SUB(NOW(3), INTERVAL 5 DAY) WHERE id = ?`, u.ClientID)
	if r := reasonsOf(t, s, u.ClientID); r[CallStuckSignUp] != "Joined 5 days ago: email not confirmed." {
		t.Fatalf("reasons = %v", r)
	}
}

func TestStepsAndSources(t *testing.T) {
	seen, at := time.Now(), time.Date(2026, 11, 30, 20, 0, 0, 0, time.UTC) // 1 December in Jakarta
	r := stepsOf([]*ClientReport{
		{SelfSigned: true, Source: "ig", CreatedAt: at, Verified: true, Screens: 1, Contents: 2, LastSeenAt: &seen, CashIn: 5, Bought: true},
		{SelfSigned: true, Source: "ig", CreatedAt: at},
		{CreatedAt: at.AddDate(0, -1, 0), Verified: true},
	})
	if r.Total != (Steps{Joined: 3, Verified: 2, Content: 1, Screen: 1, Seen: 1, ToppedUp: 1, Bought: 1}) {
		t.Fatalf("total = %+v", r.Total)
	}
	if len(r.Months) != 2 || r.Months[0].Month != "2026-12" || r.Months[0].Joined != 2 {
		t.Fatalf("months = %+v", r.Months)
	}
	if len(r.Sources) != 2 || r.Sources[0] != (SourceCount{Source: "ig", Joined: 2, Seen: 1, Bought: 1}) || r.Sources[1].Source != "added by you" {
		t.Fatalf("sources = %+v", r.Sources)
	}
}

// The daily row can be written twice, and a day that was never recorded is nil, not zeros.
func TestDailyNumbers(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	now := time.Now()
	for range 2 {
		if err := s.RecordDay(ctx, now); err != nil {
			t.Fatal(err)
		}
	}
	d, err := s.dayOn(ctx, now.In(jakarta).Format("2006-01-02"))
	if err != nil || d == nil || d.Clients == 0 {
		t.Fatalf("today = %+v, %v", d, err)
	}
	if d, err := s.dayOn(ctx, "2001-01-01"); err != nil || d != nil {
		t.Fatalf("a day never recorded = %+v, %v; want nil", d, err)
	}
	if _, err := s.ReportSummary(ctx, now); err != nil {
		t.Fatal(err)
	}
}

func TestRupiah(t *testing.T) {
	for n, want := range map[int64]string{0: "Rp 0", 999: "Rp 999", 1000: "Rp 1.000", 1500000: "Rp 1.500.000", -25000: "-Rp 25.000"} {
		if got := rupiah(n); got != want {
			t.Errorf("rupiah(%d) = %q, want %q", n, got, want)
		}
	}
}

// A client that only ever used gifts or test payments is not a paying client, whatever screens it has on.
func TestOnlyRealMoneyMakesAPayingClient(t *testing.T) {
	d := statsOf([]*ClientReport{
		{Screens: 3, Paid: 2, MonthlySpend: 100000, CashIn: 100000, Balance: 5},
		{Screens: 3, Paid: 2, MonthlySpend: 100000, Balance: 7}, // paid with a test payment
		{Screens: 1, CashIn: 50000},                             // paid once, has nothing paid now
	})
	if d.PayingClients != 1 || d.PaidScreens != 2 || d.RunRate != 100000 || d.WalletOwed != 12 || d.Screens != 7 {
		t.Fatalf("numbers = %+v", d)
	}
	r := stepsOf([]*ClientReport{{SelfSigned: true, Bought: true, CreatedAt: time.Now()}})
	if r.Total.Bought != 0 || r.Sources[0].Bought != 0 {
		t.Fatalf("a test purchase counts as bought: %+v", r)
	}
}

// A later test order must not hide a real order that went wrong.
func TestATestOrderDoesNotHideAFailedOrder(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	id, err := s.CreateClient(ctx, "Failed order", uniq("fail")+"@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	add := func(status string, sandbox bool) {
		exec(t, s, `INSERT INTO payments (client_id, order_id, amount, months, status, sandbox) VALUES (?, ?, 50000, 1, ?, ?)`, id, uniq("DOOH"), status, sandbox)
	}
	add(PaymentFailed, false)
	add(PaymentDone, true)
	if r := reasonsOf(t, s, id); r[CallStuckPayment] == "" {
		t.Fatalf("the failed order is not on the call list: %v", r)
	}
	add(PaymentDone, false) // paid for real
	if r := reasonsOf(t, s, id); r[CallStuckPayment] != "" {
		t.Fatalf("still on the call list after paying: %v", r)
	}
}
