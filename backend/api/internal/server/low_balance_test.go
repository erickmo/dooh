package server

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"promodisplay/internal/store"
)

// A paid month that ends within 4 days and a wallet that is too small: one email, not a second one the same day.
func TestLowBalanceEmail(t *testing.T) {
	_, _, clientID, _, env := billingSetup(t)
	ctx := context.Background()
	mailer := &fakeMail{}
	env.srv.mailOverride = mailer
	db, err := sql.Open("mysql", env.dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	warn := func(want int, why string) {
		t.Helper()
		if err := env.srv.WarnLowBalances(ctx); err != nil {
			t.Fatal(err)
		}
		if got := mailer.count(); got != want {
			t.Fatalf("%s: %d emails, want %d", why, got, want)
		}
	}
	if err := env.st.SaveFreeScreens(ctx, 0); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 2 DAY) WHERE client_id = ?`, clientID)
	exec(`UPDATE clients SET balance = 20000 WHERE id = ?`, clientID)
	warn(0, "no dashboard address saved")
	if err := env.st.SaveDashboardAddress(ctx, "https://dashboard.test"); err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE clients SET balance = 50000 WHERE id = ?`, clientID)
	warn(0, "the wallet covers it")
	exec(`UPDATE clients SET balance = 20000 WHERE id = ?`, clientID)
	exec(`UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 5 DAY) WHERE client_id = ?`, clientID)
	warn(0, "due in 5 days, too early")
	exec(`UPDATE screens SET paid_until = DATE_ADD(NOW(3), INTERVAL 2 DAY) WHERE client_id = ?`, clientID)
	exec(`UPDATE clients SET active = 0 WHERE id = ?`, clientID)
	warn(0, "the client is turned off")
	exec(`UPDATE clients SET active = 1 WHERE id = ?`, clientID)

	mailer.setFail(true)
	if err := env.srv.WarnLowBalances(ctx); err == nil {
		t.Fatal("a failed email gives no error")
	}
	mailer.setFail(false)
	warn(1, "short by 30.000, tried again after the failure")
	m := mailer.last(t)
	for _, part := range []string{store.Rupiah(50000), store.Rupiah(20000), store.Rupiah(30000), "https://dashboard.test/billing"} {
		if !strings.Contains(m.body, part) {
			t.Errorf("the email has no %q: %s", part, m.body)
		}
	}
	warn(1, "again at once")
	exec(`UPDATE clients SET low_balance_mail_at = DATE_SUB(NOW(3), INTERVAL 73 HOUR) WHERE id = ?`, clientID)
	warn(2, "three days later, still short")
}
