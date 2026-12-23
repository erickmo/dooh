package store

import "context"

// PaymentSettings is the one saved Midtrans setup. Each side of Midtrans has its own server key, stored encrypted.
// Both can be saved at once, so an order opened on one side can still be checked after the mode changes.
type PaymentSettings struct {
	Mode          string // PayOff, PaySandbox or PayProduction
	SandboxEnc    string
	ProductionEnc string
}

// Payment modes. Sandbox is Midtrans' test site: no real money moves.
const (
	PayOff        = "off"
	PaySandbox    = "sandbox"
	PayProduction = "production"
)

// GetPaymentSettings returns the saved Midtrans setup. ErrNotFound means none is saved yet.
func (s *Store) GetPaymentSettings(ctx context.Context) (PaymentSettings, error) {
	var v PaymentSettings
	err := s.db.QueryRowContext(ctx, `SELECT mode, sandbox_key_enc, production_key_enc FROM payment_settings WHERE id = 1`).Scan(&v.Mode, &v.SandboxEnc, &v.ProductionEnc)
	return v, notFound(err)
}

// SavePaymentSettings replaces the one settings row. The caller has already encrypted the keys.
func (s *Store) SavePaymentSettings(ctx context.Context, v PaymentSettings) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO payment_settings (id, mode, sandbox_key_enc, production_key_enc) VALUES (1, ?, ?, ?)
		ON DUPLICATE KEY UPDATE mode = VALUES(mode), sandbox_key_enc = VALUES(sandbox_key_enc), production_key_enc = VALUES(production_key_enc)`,
		v.Mode, v.SandboxEnc, v.ProductionEnc)
	return err
}

// DeletePaymentSettings removes the saved setup, so the environment key applies again. Used by the tests.
func (s *Store) DeletePaymentSettings(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM payment_settings WHERE id = 1`)
	return err
}
