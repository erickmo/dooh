package store

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"
)

// Reports for the developer console. Three kinds of money are never mixed:
//   - cash in: money that reached us (QR payments, and credit added by hand that is not a gift)
//   - earned: wallet money the clients spent on screens and storage, less refunds
//   - owed: what is still in the wallets. It is a debt to the clients until they spend it.
//
// Times are compared with the database's own clock. Days and months are cut in Jakarta time, passed in by the caller.

// day is 24 hours.
const day = 24 * time.Hour

// ClientReport is one client with everything the reports need. All other client reports are made from this list.
type ClientReport struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Active      bool       `json:"active"`
	SelfSigned  bool       `json:"self_signed"`
	Source      string     `json:"source"`
	CreatedAt   time.Time  `json:"created_at"`
	Verified    bool       `json:"verified"`
	LastLoginAt *time.Time `json:"last_login_at"`

	Billed       bool       `json:"billed"`
	Balance      int64      `json:"balance"`
	Screens      int        `json:"screens"`      // without the unused places of its quota
	FreeLimit    int        `json:"free_limit"`   // free screens this client may have
	FreeScreens  int        `json:"free_screens"` // free screens it uses
	Billable     int        `json:"billable_screens"`
	Paid         int        `json:"paid_screens"` // billable screens inside a paid month now
	Off          int        `json:"off"`          // billable screens with no paid or grace month
	NextEnd      *time.Time `json:"next_end"`     // when the first paid month ends
	MonthlySpend int64      `json:"monthly_spend"`
	CashIn       int64      `json:"cash_in"` // all time

	Seen24h      int        `json:"seen_24h"`
	Seen7d       int        `json:"seen_7d"`
	LastSeenAt   *time.Time `json:"last_seen_at"`
	Contents     int        `json:"contents"`
	LastContent  *time.Time `json:"last_content_at"`
	Bought       bool       `json:"bought"` // ever bought a screen month
	StorageBytes int64      `json:"storage_bytes"`

	due7        int64 // renewals in the next 7 days
	lastEnd     *time.Time
	quietPaid   int // paid screens not seen for 3 days
	storageCost int64
}

// ClientReports reads every client with its screens, contents and wallet totals, by name. Four queries, whatever the
// number of clients.
func (s *Store) ClientReports(ctx context.Context) ([]*ClientReport, time.Time, error) {
	var now time.Time
	var freeDefault int
	if err := s.db.QueryRowContext(ctx, `SELECT NOW(3), COALESCE((SELECT free_screens FROM signup_settings WHERE id = 1), ?)`, defaultFreeScreens).Scan(&now, &freeDefault); err != nil {
		return nil, now, err
	}
	tiers, err := s.PriceTiers(ctx)
	if err != nil {
		return nil, now, err
	}
	out := []*ClientReport{}
	byID := map[int64]*ClientReport{}

	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.name, c.active, c.self_signed, c.source, c.created_at, c.billed, c.balance, COALESCE(c.free_screens, 0),
		IF(c.storage_quota_until > NOW(3), c.storage_quota_cost, 0), IF(c.storage_quota_until > NOW(3), c.storage_quota_until, NULL),
		COALESCE(u.email, ''), COALESCE(u.email_verified, 0), (SELECT MAX(l.last_login_at) FROM users l WHERE l.client_id = c.id),
		(SELECT COALESCE(SUM(o.size_bytes), 0) FROM storage_objects o WHERE o.client_id = c.id)
		FROM clients c LEFT JOIN users u ON u.id = (SELECT MIN(o.id) FROM users o WHERE o.client_id = c.id AND o.client_role = 'owner')
		ORDER BY c.name, c.id`)
	if err != nil {
		return nil, now, err
	}
	defer rows.Close()
	for rows.Next() {
		c := &ClientReport{}
		var bonus int
		var storageEnd, login sql.NullTime
		if err := rows.Scan(&c.ID, &c.Name, &c.Active, &c.SelfSigned, &c.Source, &c.CreatedAt, &c.Billed, &c.Balance, &bonus,
			&c.storageCost, &storageEnd, &c.Email, &c.Verified, &login, &c.StorageBytes); err != nil {
			return nil, now, err
		}
		c.FreeLimit = freeDefault + bonus
		c.LastLoginAt = timePtr(login)
		if storageEnd.Valid && storageEnd.Time.Sub(now) <= 7*day {
			c.due7 += c.storageCost
		}
		out = append(out, c)
		byID[c.ID] = c
	}
	if err := rows.Err(); err != nil {
		return nil, now, err
	}

	// oldest first: the first FreeLimit screens of a client are its free ones, the same rule as splitFree
	type paidScreen struct {
		until, seen *time.Time
		created     time.Time
		unused      bool
	}
	billable := map[int64][]paidScreen{}
	sr, err := s.db.QueryContext(ctx, `SELECT client_id, paid_until, grace_until, last_seen_at, created_at, group_id IS NULL FROM screens ORDER BY client_id, id`)
	if err != nil {
		return nil, now, err
	}
	defer sr.Close()
	for sr.Next() {
		var id int64
		var paid, grace, seen sql.NullTime
		var created time.Time
		var unused bool // a paid place that no screen uses yet
		if err := sr.Scan(&id, &paid, &grace, &seen, &created, &unused); err != nil {
			return nil, now, err
		}
		c := byID[id]
		if c == nil {
			continue
		}
		if !unused {
			c.Screens++
		}
		if seen.Valid {
			if now.Sub(seen.Time) <= day {
				c.Seen24h++
			}
			if now.Sub(seen.Time) <= 7*day {
				c.Seen7d++
			}
			c.LastSeenAt = later(c.LastSeenAt, seen.Time)
		}
		if c.FreeScreens < c.FreeLimit {
			c.FreeScreens++
			continue
		}
		c.Billable++
		if !c.Billed {
			continue
		}
		switch {
		case paid.Valid && paid.Time.After(now):
			c.Paid++
			billable[id] = append(billable[id], paidScreen{until: &paid.Time, seen: timePtr(seen), created: created, unused: unused})
			if c.NextEnd == nil || paid.Time.Before(*c.NextEnd) {
				c.NextEnd = &paid.Time
			}
		case grace.Valid && grace.Time.After(now): // on for one month at no charge
		default:
			c.Off++
			for _, t := range []sql.NullTime{paid, grace} {
				if t.Valid {
					c.lastEnd = later(c.lastEnd, t.Time)
				}
			}
		}
	}
	if err := sr.Err(); err != nil {
		return nil, now, err
	}
	for id, list := range billable {
		c := byID[id]
		price := priceFor(tiers, c.Billable)
		for _, p := range list {
			c.MonthlySpend += price
			if p.until.Sub(now) <= 7*day {
				c.due7 += price
			}
			if last := p.seen; !p.unused && ((last == nil && now.Sub(p.created) > 3*day) || (last != nil && now.Sub(*last) > 3*day)) {
				c.quietPaid++
			}
		}
	}
	for _, c := range out {
		c.MonthlySpend += c.storageCost
	}

	kr, err := s.db.QueryContext(ctx, `SELECT g.client_id, COUNT(*), MAX(k.created_at) FROM contents k JOIN screen_groups g ON g.id = k.group_id GROUP BY g.client_id`)
	if err != nil {
		return nil, now, err
	}
	defer kr.Close()
	for kr.Next() {
		var id int64
		var n int
		var last time.Time
		if err := kr.Scan(&id, &n, &last); err != nil {
			return nil, now, err
		}
		if c := byID[id]; c != nil {
			c.Contents, c.LastContent = n, &last
		}
	}
	if err := kr.Err(); err != nil {
		return nil, now, err
	}

	wr, err := s.db.QueryContext(ctx, `SELECT client_id, COALESCE(SUM(IF(kind IN ('payment', 'credit'), amount, 0)), 0), COALESCE(SUM(kind = 'purchase'), 0) FROM wallet_entries GROUP BY client_id`)
	if err != nil {
		return nil, now, err
	}
	defer wr.Close()
	for wr.Next() {
		var id, cash, bought int64
		if err := wr.Scan(&id, &cash, &bought); err != nil {
			return nil, now, err
		}
		if c := byID[id]; c != nil {
			c.CashIn, c.Bought = cash, bought > 0
		}
	}
	return out, now, wr.Err()
}

func timePtr(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func later(a *time.Time, b time.Time) *time.Time {
	if a == nil || b.After(*a) {
		return &b
	}
	return a
}

// priceFor is tierFor on tiers already read, lowest first. 0 when no price applies.
func priceFor(tiers []PriceTier, n int) int64 {
	var price int64
	for _, t := range tiers {
		if t.FromScreens <= n {
			price = t.PricePerMonth
		}
	}
	return price
}

// DayStats is one day of the daily numbers.
type DayStats struct {
	Day           string `json:"day"`
	Clients       int    `json:"clients"`
	LiveClients   int    `json:"live_clients"`   // a screen seen in the last 7 days
	PayingClients int    `json:"paying_clients"` // see paying
	Screens       int    `json:"screens"`
	PaidScreens   int    `json:"paid_screens"`
	SeenScreens   int    `json:"seen_screens"` // seen in the last 24 hours
	RunRate       int64  `json:"run_rate"`     // what the paying clients' screens and storage packs cost a month
	WalletOwed    int64  `json:"wallet_owed"`
	StorageBytes  int64  `json:"storage_bytes"`
}

// paying reports whether the client pays us: something it has now is paid by the month, and it once paid real money.
// Screens bought only with gifts or test payments bring nothing in, so they do not count.
func (c *ClientReport) paying() bool { return c.MonthlySpend > 0 && c.CashIn > 0 }

func statsOf(list []*ClientReport) DayStats {
	var d DayStats
	for _, c := range list {
		d.Clients++
		if c.Seen7d > 0 {
			d.LiveClients++
		}
		if c.paying() {
			d.PayingClients++
			d.PaidScreens += c.Paid
			d.RunRate += c.MonthlySpend
		}
		d.Screens += c.Screens
		d.SeenScreens += c.Seen24h
		d.WalletOwed += c.Balance
		d.StorageBytes += c.StorageBytes
	}
	return d
}

// RecordDay saves today's numbers (today in at's zone). Running it again the same day replaces them.
func (s *Store) RecordDay(ctx context.Context, at time.Time) error {
	list, _, err := s.ClientReports(ctx)
	if err != nil {
		return err
	}
	d := statsOf(list)
	_, err = s.db.ExecContext(ctx, `REPLACE INTO daily_stats (day, clients, live_clients, paying_clients, screens, paid_screens, seen_screens, run_rate, wallet_owed, storage_bytes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		at.In(jakarta).Format("2006-01-02"), d.Clients, d.LiveClients, d.PayingClients, d.Screens, d.PaidScreens, d.SeenScreens, d.RunRate, d.WalletOwed, d.StorageBytes)
	return err
}

// jakarta is the business's own zone. It has no daylight saving, so a fixed offset is right all year.
var jakarta = time.FixedZone("WIB", 7*60*60)

// dayOn reads the saved numbers of one day. Nil when that day was not recorded.
func (s *Store) dayOn(ctx context.Context, date string) (*DayStats, error) {
	d := DayStats{Day: date}
	err := s.db.QueryRowContext(ctx, `SELECT clients, live_clients, paying_clients, screens, paid_screens, seen_screens, run_rate, wallet_owed, storage_bytes FROM daily_stats WHERE day = ?`, date).
		Scan(&d.Clients, &d.LiveClients, &d.PayingClients, &d.Screens, &d.PaidScreens, &d.SeenScreens, &d.RunRate, &d.WalletOwed, &d.StorageBytes)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &d, err
}

// Summary is the first screen: the numbers now, the same numbers a week ago, and this month's money.
type Summary struct {
	Now       DayStats  `json:"now"`
	WeekAgo   *DayStats `json:"week_ago"` // nil until a week has been recorded
	NewWeek   int       `json:"new_week"` // sign-ups in the last 7 days
	Month     Money     `json:"month"`
	LastMonth Money     `json:"last_month"`
	Calls     int       `json:"calls"`
}

func (s *Store) ReportSummary(ctx context.Context, at time.Time) (Summary, error) {
	var out Summary
	list, now, err := s.ClientReports(ctx)
	if err != nil {
		return out, err
	}
	local := at.In(jakarta)
	out.Now = statsOf(list)
	out.Now.Day = local.Format("2006-01-02")
	if out.WeekAgo, err = s.dayOn(ctx, local.AddDate(0, 0, -7).Format("2006-01-02")); err != nil {
		return out, err
	}
	for _, c := range list {
		if now.Sub(c.CreatedAt) <= 7*day {
			out.NewWeek++
		}
	}
	money, err := s.MoneyByMonth(ctx)
	if err != nil {
		return out, err
	}
	first := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, jakarta)
	thisMonth, lastMonth := first.Format("2006-01"), first.AddDate(0, -1, 0).Format("2006-01")
	out.Month.Month, out.LastMonth.Month = thisMonth, lastMonth
	for _, m := range money.Months {
		switch m.Month {
		case thisMonth:
			out.Month = m
		case lastMonth:
			out.LastMonth = m
		}
	}
	calls, err := s.callsFrom(ctx, list, now)
	out.Calls = len(calls)
	return out, err
}

// Money is one month of the wallets.
type Money struct {
	Month      string `json:"month"` // 2026-12
	Opening    int64  `json:"opening"`
	CashOnline int64  `json:"cash_online"`
	CashHand   int64  `json:"cash_hand"`
	Gifts      int64  `json:"gifts"`   // gifts and test payments: credit nobody paid for
	Screens    int64  `json:"screens"` // spent on screens
	Storage    int64  `json:"storage"` // spent on storage
	Refunds    int64  `json:"refunds"` // given back to the wallets
	Closing    int64  `json:"closing"`
}

// MoneyReport is every month with wallet entries, newest first. Balanced is false when the entries do not add up to what
// the wallets hold now: something changed a wallet without writing it down.
type MoneyReport struct {
	Months   []Money `json:"months"`
	Balanced bool    `json:"balanced"`
	Entries  int64   `json:"entries_total"`
	Wallets  int64   `json:"wallets_total"`
}

func (s *Store) MoneyByMonth(ctx context.Context) (MoneyReport, error) {
	out := MoneyReport{Months: []Money{}}
	rows, err := s.db.QueryContext(ctx, `SELECT DATE_FORMAT(CONVERT_TZ(created_at, @@session.time_zone, '+07:00'), '%Y-%m') AS m, kind, SUM(amount) FROM wallet_entries GROUP BY m, kind ORDER BY m`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var month, kind string
		var sum int64
		if err := rows.Scan(&month, &kind, &sum); err != nil {
			return out, err
		}
		if n := len(out.Months); n == 0 || out.Months[n-1].Month != month {
			out.Months = append(out.Months, Money{Month: month, Opening: out.Entries})
		}
		m := &out.Months[len(out.Months)-1]
		switch kind {
		case "payment":
			m.CashOnline += sum
		case "credit":
			m.CashHand += sum
		case "gift", "test payment":
			m.Gifts += sum
		case "storage quota":
			m.Storage -= sum
		case "refund":
			m.Refunds += sum
		default: // purchase, renewal, and kinds no longer written: screens
			m.Screens -= sum
		}
		out.Entries += sum
		m.Closing = out.Entries
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(balance), 0) FROM clients`).Scan(&out.Wallets); err != nil {
		return out, err
	}
	out.Balanced = out.Entries == out.Wallets
	sort.SliceStable(out.Months, func(a, b int) bool { return out.Months[a].Month > out.Months[b].Month })
	return out, nil
}

// Steps counts, for the clients that joined in one month, how many reached each step. The steps are in order, but a client
// may skip one, so each is counted by itself.
type Steps struct {
	Month    string `json:"month"`
	Joined   int    `json:"joined"`
	Verified int    `json:"verified"`
	Content  int    `json:"content"`
	Screen   int    `json:"screen"`
	Seen     int    `json:"seen"`
	ToppedUp int    `json:"topped_up"`
	Bought   int    `json:"bought"`
}

// SourceCount is how many clients came from one place, and how many of them ever bought a screen month.
type SourceCount struct {
	Source string `json:"source"`
	Joined int    `json:"joined"`
	Seen   int    `json:"seen"`
	Bought int    `json:"bought"`
}

type StepsReport struct {
	Total   Steps         `json:"total"`
	Months  []Steps       `json:"months"` // newest first
	Sources []SourceCount `json:"sources"`
}

func (s *Store) SignUpSteps(ctx context.Context) (StepsReport, error) {
	list, _, err := s.ClientReports(ctx)
	if err != nil {
		return StepsReport{}, err
	}
	return stepsOf(list), nil
}

func stepsOf(list []*ClientReport) StepsReport {
	out := StepsReport{Months: []Steps{}, Sources: []SourceCount{}}
	months, sources := map[string]*Steps{}, map[string]*SourceCount{}
	for _, c := range list {
		key := c.CreatedAt.In(jakarta).Format("2006-01")
		if months[key] == nil {
			months[key] = &Steps{Month: key}
		}
		source := c.Source
		if !c.SelfSigned {
			source = "added by you"
		}
		if sources[source] == nil {
			sources[source] = &SourceCount{Source: source}
		}
		from := sources[source]
		from.Joined++
		for _, st := range []*Steps{&out.Total, months[key]} {
			st.Joined++
			for _, step := range []struct {
				reached bool
				n       *int
			}{
				{c.Verified, &st.Verified}, {c.Contents > 0, &st.Content}, {c.Screens > 0, &st.Screen},
				{c.LastSeenAt != nil, &st.Seen}, {c.CashIn > 0, &st.ToppedUp}, {c.Bought && c.CashIn > 0, &st.Bought},
			} {
				if step.reached {
					*step.n++
				}
			}
		}
		if c.LastSeenAt != nil {
			from.Seen++
		}
		if c.Bought && c.CashIn > 0 {
			from.Bought++
		}
	}
	for _, m := range months {
		out.Months = append(out.Months, *m)
	}
	sort.Slice(out.Months, func(a, b int) bool { return out.Months[a].Month > out.Months[b].Month })
	for _, f := range sources {
		out.Sources = append(out.Sources, *f)
	}
	sort.Slice(out.Sources, func(a, b int) bool {
		if out.Sources[a].Joined != out.Sources[b].Joined {
			return out.Sources[a].Joined > out.Sources[b].Joined
		}
		return out.Sources[a].Source < out.Sources[b].Source
	})
	return out
}

// Reasons to call a client, most urgent first.
const (
	CallStuckPayment = "stuck_payment"
	CallGoingDark    = "going_dark"
	CallDark         = "dark"
	CallNotCharged   = "not_charged"
	CallQuietPayer   = "quiet_payer"
	CallReady        = "ready_to_buy"
	CallStuckSignUp  = "stuck_sign_up"
)

var callOrder = []string{CallStuckPayment, CallGoingDark, CallDark, CallNotCharged, CallQuietPayer, CallReady, CallStuckSignUp}

// KnownCall reports whether reason is one of the call list's reasons.
func KnownCall(reason string) bool {
	for _, r := range callOrder {
		if r == reason {
			return true
		}
	}
	return false
}

// Call is one client to call and why. Detail holds the numbers for the reason, in plain words.
type Call struct {
	ClientID int64  `json:"client_id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Reason   string `json:"reason"`
	Detail   string `json:"detail"`
	LastNote string `json:"last_note"` // the newest note kept for this client
}

// followUpHides is how long a client stays off the list for a reason that was dealt with.
const followUpHides = 14

// CallList is who to call now.
func (s *Store) CallList(ctx context.Context) ([]Call, error) {
	list, now, err := s.ClientReports(ctx)
	if err != nil {
		return nil, err
	}
	return s.callsFrom(ctx, list, now)
}

func (s *Store) callsFrom(ctx context.Context, list []*ClientReport, now time.Time) ([]Call, error) {
	stuck, err := s.stuckPayments(ctx)
	if err != nil {
		return nil, err
	}
	done := map[string]bool{}
	notes := map[int64]string{}
	rows, err := s.db.QueryContext(ctx, `SELECT client_id, reason, note, created_at > DATE_SUB(NOW(3), INTERVAL ? DAY) FROM follow_ups ORDER BY id`, followUpHides)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var reason, note string
		var recent bool
		if err := rows.Scan(&id, &reason, &note, &recent); err != nil {
			return nil, err
		}
		if recent {
			done[fmt.Sprint(id, reason)] = true
		}
		if note != "" {
			notes[id] = note
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []Call{}
	for _, reason := range callOrder {
		for _, c := range list {
			detail := callFor(c, reason, now, stuck[c.ID])
			if detail == "" || done[fmt.Sprint(c.ID, reason)] {
				continue
			}
			out = append(out, Call{ClientID: c.ID, Name: c.Name, Email: c.Email, Reason: reason, Detail: detail, LastNote: notes[c.ID]})
		}
	}
	return out, nil
}

// callFor says why client c is on the list for reason, or "" when it is not. A client that is turned off is never listed,
// except for a payment that went wrong.
func callFor(c *ClientReport, reason string, now time.Time, stuck string) string {
	if reason == CallStuckPayment {
		return stuck
	}
	if !c.Active {
		return ""
	}
	extra := c.FreeScreens + c.Billable - c.FreeLimit
	switch reason {
	case CallGoingDark:
		if c.due7 > c.Balance {
			return fmt.Sprintf("Renewals of %s in the next 7 days, wallet holds %s.", Rupiah(c.due7), Rupiah(c.Balance))
		}
	case CallDark:
		if c.Off > 0 && c.lastEnd != nil && now.Sub(*c.lastEnd) <= 14*day {
			return fmt.Sprintf("%s went off on %s.", plural(c.Off, "screen"), c.lastEnd.In(jakarta).Format("2 Jan"))
		}
	case CallNotCharged:
		if !c.Billed && extra > 0 {
			return fmt.Sprintf("Uses %s above the free ones, and charging is off.", plural(extra, "screen"))
		}
	case CallQuietPayer:
		if c.quietPaid > 0 {
			return fmt.Sprintf("%s paid for but not seen for 3 days.", plural(c.quietPaid, "screen"))
		}
	case CallReady:
		if c.FreeLimit > 0 && extra == 0 && c.Seen7d > 0 && c.LastContent != nil && now.Sub(*c.LastContent) <= 14*day {
			return fmt.Sprintf("Uses all its free screens (%d) and added promos in the last 14 days. Offer one more screen.", c.FreeLimit)
		}
	case CallStuckSignUp:
		if age := now.Sub(c.CreatedAt); c.LastSeenAt == nil && age > 3*day && age <= 60*day {
			step := "no screen yet"
			switch {
			case !c.Verified:
				step = "email not confirmed"
			case c.Screens > 0:
				step = "screen made, but never opened on a TV"
			case c.Contents > 0:
				step = "promos added, but no screen yet"
			}
			return fmt.Sprintf("Joined %d days ago: %s.", int(age/day), step)
		}
	}
	return ""
}

func plural(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %ss", n, one)
}

// Rupiah writes an amount the Indonesian way: Rp 1.500.000.
func Rupiah(n int64) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	digits := fmt.Sprint(n)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "." + digits[i:]
	}
	return sign + "Rp " + digits
}

// problemPayment is the SQL test for an order that needs a person: the paid amount was wrong, the money came in but the
// purchase did not go through, or the client did not finish paying and has not paid since. Test orders do not count.
const problemPayment = `p.sandbox = 0 AND p.created_at > DATE_SUB(NOW(3), INTERVAL 30 DAY) AND (p.status = 'review' OR (p.status = 'paid' AND p.paid_at < DATE_SUB(NOW(3), INTERVAL 1 HOUR))
	OR ((p.status = 'failed' OR (p.status = 'pending' AND p.created_at < DATE_SUB(NOW(3), INTERVAL 1 HOUR)))
		AND NOT EXISTS (SELECT 1 FROM payments n WHERE n.client_id = p.client_id AND n.id > p.id AND n.sandbox = 0 AND n.status IN ('paid', 'done'))))`

// stuckPayments says, for each client, what is wrong with its newest problem order.
func (s *Store) stuckPayments(ctx context.Context) (map[int64]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.client_id, p.status, p.amount FROM payments p WHERE `+problemPayment+` ORDER BY p.status = 'review', p.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]string{}
	for rows.Next() {
		var id, amount int64
		var status string
		if err := rows.Scan(&id, &status, &amount); err != nil {
			return nil, err
		}
		what := "started but not finished"
		switch status {
		case PaymentReview:
			what = "paid with a wrong amount. Nothing was credited; check it in Midtrans"
		case PaymentPaid:
			what = "paid, but the purchase did not go through"
		}
		out[id] = fmt.Sprintf("Order of %s %s.", Rupiah(amount), what)
	}
	return out, rows.Err()
}

// AddFollowUp keeps that the developer dealt with one reason for one client. The client leaves the list for that reason
// for followUpHides days.
func (s *Store) AddFollowUp(ctx context.Context, clientID int64, reason, note string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO follow_ups (client_id, reason, note) VALUES (?, ?, ?)`, clientID, reason, note)
	return err
}

// PaymentRow is one online order in the payments report.
type PaymentRow struct {
	ID        int64      `json:"id"`
	ClientID  int64      `json:"client_id"`
	Client    string     `json:"client"`
	OrderID   string     `json:"order_id"`
	Amount    int64      `json:"amount"`
	Months    int        `json:"months"`
	PackQty   int        `json:"pack_qty"`
	Status    string     `json:"status"`
	Test      bool       `json:"test"`
	Problem   bool       `json:"problem"`
	Note      string     `json:"note"`
	CreatedAt time.Time  `json:"created_at"`
	PaidAt    *time.Time `json:"paid_at"`
}

// PaymentsReport is the last 30 days of online orders, newest first (at most 200). The totals leave out test orders.
type PaymentsReport struct {
	Opened     int          `json:"opened"`
	Paid       int          `json:"paid"`
	PaidAmount int64        `json:"paid_amount"`
	Unfinished int          `json:"unfinished"` // failed, or waiting for payment
	Review     int          `json:"review"`
	Orders     []PaymentRow `json:"orders"`
}

func (s *Store) PaymentsReport(ctx context.Context) (PaymentsReport, error) {
	out := PaymentsReport{Orders: []PaymentRow{}}
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(status IN ('paid', 'done')), 0), COALESCE(SUM(IF(status IN ('paid', 'done'), amount, 0)), 0),
		COALESCE(SUM(status IN ('failed', 'pending')), 0), COALESCE(SUM(status = 'review'), 0)
		FROM payments WHERE sandbox = 0 AND created_at > DATE_SUB(NOW(3), INTERVAL 30 DAY)`).Scan(&out.Opened, &out.Paid, &out.PaidAmount, &out.Unfinished, &out.Review)
	if err != nil {
		return out, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT p.id, p.client_id, COALESCE(c.name, ''), p.order_id, p.amount, p.months, p.pack_qty, p.status, p.sandbox, (`+problemPayment+`), p.note, p.created_at, p.paid_at
		FROM payments p LEFT JOIN clients c ON c.id = p.client_id WHERE p.created_at > DATE_SUB(NOW(3), INTERVAL 30 DAY) ORDER BY p.id DESC LIMIT 200`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var p PaymentRow
		var paid sql.NullTime
		if err := rows.Scan(&p.ID, &p.ClientID, &p.Client, &p.OrderID, &p.Amount, &p.Months, &p.PackQty, &p.Status, &p.Test, &p.Problem, &p.Note, &p.CreatedAt, &paid); err != nil {
			return out, err
		}
		p.PaidAt = timePtr(paid)
		out.Orders = append(out.Orders, p)
	}
	return out, rows.Err()
}

// TouchLogin records a sign-in.
func (s *Store) TouchLogin(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET last_login_at = NOW(3) WHERE id = ?`, userID)
	return err
}
