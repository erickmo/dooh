package server

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"promodisplay/internal/store"
)

// WarnLowBalances emails the owners of each client whose wallet cannot pay what falls due in the next days.
// It does nothing while no mail server or dashboard address is saved. One email that fails does not stop the others;
// that client is tried again at the next call.
func (s *Server) WarnLowBalances(ctx context.Context) error {
	sender, base, err := s.signUpSetup(ctx)
	if err != nil || sender == nil {
		return err
	}
	list, err := s.store.LowBalances(ctx)
	if err != nil {
		return err
	}
	var failed error
	for _, c := range list {
		zone, err := clientLocation(c.TimeZone)
		if err != nil {
			failed = errors.Join(failed, fmt.Errorf("client %d: %w", c.ClientID, err))
			continue
		}
		subject, body := lowBalanceMail(c, zone, base)
		sent := false
		for _, to := range c.Emails {
			if err := sender.Send(ctx, to, subject, body); err != nil {
				failed = errors.Join(failed, fmt.Errorf("client %d: %w", c.ClientID, err))
				continue
			}
			sent = true
		}
		if sent {
			if err := s.store.LowBalanceMailed(ctx, c.ClientID); err != nil {
				return errors.Join(failed, err)
			}
		}
	}
	return failed
}

// lowBalanceMail is in Indonesian first, then English: the account does not keep a language.
func lowBalanceMail(c store.LowBalance, zone *time.Location, base string) (subject, body string) {
	var id, en strings.Builder
	for _, charge := range c.Charges {
		day := charge.Date.In(zone).Format("02/01/2006 15:04")
		idName, enName := "Layar", "Screens"
		if charge.Kind == "storage" {
			idName, enName = "Penyimpanan tambahan", "Extra storage"
		}
		fmt.Fprintf(&id, "- %s: %s, jatuh tempo %s\n", idName, store.Rupiah(charge.Amount), day)
		fmt.Fprintf(&en, "- %s: %s, due %s\n", enName, store.Rupiah(charge.Amount), day)
	}
	short, link := store.Rupiah(c.Total-c.Balance), base+"/billing"
	return "Saldo dompet TAMPILNO kurang " + short,
		"Halo,\n\nSaldo dompet Anda belum cukup untuk pembayaran berikut:\n" + id.String() +
			"\nSaldo sekarang: " + store.Rupiah(c.Balance) + "\nKurang: " + short +
			"\n\nIsi saldo sebelum tanggal itu. Jika tidak, yang belum terbayar akan berhenti:\n" + link +
			"\n\n---\n\nHello,\n\nYour wallet is too low for these payments:\n" + en.String() +
			"\nBalance now: " + store.Rupiah(c.Balance) + "\nShort: " + short +
			"\n\nTop up before that date. If not, what is not paid will stop:\n" + link + "\n"
}
