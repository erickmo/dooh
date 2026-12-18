package store

import "context"

// SetClientTimeZone saves the zone a client's times and "today" use. The caller checks the name first.
func (s *Store) SetClientTimeZone(ctx context.Context, clientID int64, zone string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE clients SET time_zone = ? WHERE id = ?`, zone, clientID)
	return err
}
