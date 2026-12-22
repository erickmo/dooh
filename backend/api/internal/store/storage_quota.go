package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Storage quota: a client may keep pictures up to the default free storage, plus its bonus, plus the packs bought for the current month.
// One picture counts by its size in bytes. One MB is 1,048,576 bytes. Packs are set by the developer in the console, each
// with a size in MB and a price a month. A pack bought in the middle of a month joins that month. Each month the client's
// packs renew from the wallet at the price they cost. When the wallet cannot pay, the packs go away. Pictures already
// uploaded stay.

// BytesPerMB is one megabyte for storage: 2 to the power of 20 bytes.
const BytesPerMB = 1 << 20

// defaultFreeStorageMB and defaultVideoCapMB apply until the developer saves other numbers in the console.
const (
	defaultFreeStorageMB = 1
	defaultVideoCapMB    = 500
)

// StoragePack is one pack a client can buy: SizeMB more storage for a month, at PricePerMonth rupiah.
type StoragePack struct {
	ID            int64 `json:"id"`
	SizeMB        int   `json:"size_mb"`
	PricePerMonth int64 `json:"price_per_month"`
}

// StorageQuota is how much a client stores now and how much it may store.
type StorageQuota struct {
	UsedBytes  int64
	LimitBytes int64
	DefaultMB  int // default free storage, from the Storage setting, in MB
	BonusMB    int // free storage the developer added for this client, in MB; 0 when none
	ExtraMB    int // packs bought for the current month
	Until      *time.Time
}

// StorageFullError means a picture does not fit in what is left. The numbers are for the message.
type StorageFullError struct {
	UsedBytes  int64
	LimitBytes int64
	SizeBytes  int64
}

func (e StorageFullError) Error() string { return "storage full" }

// GetStorageAllowance returns the free storage in MB and the largest video a client may upload, in MB.
func (s *Store) GetStorageAllowance(ctx context.Context) (freeMB, videoCapMB int, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT free_storage_mb, video_cap_mb FROM signup_settings WHERE id = 1`).Scan(&freeMB, &videoCapMB)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultFreeStorageMB, defaultVideoCapMB, nil
	}
	return freeMB, videoCapMB, err
}

// SaveStorageAllowance replaces the free storage and the video cap, in MB.
func (s *Store) SaveStorageAllowance(ctx context.Context, freeMB, videoCapMB int) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO signup_settings (id, free_screens, free_storage_mb, video_cap_mb) VALUES (1, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE free_storage_mb = VALUES(free_storage_mb), video_cap_mb = VALUES(video_cap_mb)`,
		defaultFreeScreens, freeMB, videoCapMB)
	return err
}

// ListStoragePacks returns the packs the developer set, smallest first.
func (s *Store) ListStoragePacks(ctx context.Context) ([]StoragePack, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, size_mb, price_per_month FROM storage_packs ORDER BY size_mb, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []StoragePack{}
	for rows.Next() {
		var p StoragePack
		if err := rows.Scan(&p.ID, &p.SizeMB, &p.PricePerMonth); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SaveStoragePacks replaces every pack at once. A client's bought packs keep their size and price; they do not point at a row here.
func (s *Store) SaveStoragePacks(ctx context.Context, packs []StoragePack) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM storage_packs`); err != nil {
			return err
		}
		for _, p := range packs {
			if _, err := tx.ExecContext(ctx, `INSERT INTO storage_packs (size_mb, price_per_month) VALUES (?, ?)`, p.SizeMB, p.PricePerMonth); err != nil {
				return err
			}
		}
		return nil
	})
}

// storageQuotaIn reads what a client stores and may store. q is the database or a transaction, so a caller inside a
// transaction reads the numbers after its lock.
func storageQuotaIn(ctx context.Context, q rowQuerier, clientID int64) (StorageQuota, error) {
	var out StorageQuota
	var until sql.NullTime
	err := q.QueryRowContext(ctx, `SELECT
		(SELECT COALESCE(SUM(size_bytes), 0) FROM storage_objects WHERE client_id = c.id),
		COALESCE((SELECT free_storage_mb FROM signup_settings WHERE id = 1), ?),
		COALESCE(c.free_storage_mb, 0),
		CASE WHEN c.storage_quota_until > NOW(3) THEN c.storage_quota_mb ELSE 0 END,
		CASE WHEN c.storage_quota_until > NOW(3) THEN c.storage_quota_until ELSE NULL END
		FROM clients c WHERE c.id = ?`, defaultFreeStorageMB, clientID).Scan(&out.UsedBytes, &out.DefaultMB, &out.BonusMB, &out.ExtraMB, &until)
	if err != nil {
		return StorageQuota{}, err
	}
	out.LimitBytes = int64(out.DefaultMB+out.BonusMB+out.ExtraMB) * BytesPerMB
	if until.Valid {
		out.Until = &until.Time
	}
	return out, nil
}

// StorageQuotaOf returns what a client stores now and what it may store.
func (s *Store) StorageQuotaOf(ctx context.Context, clientID int64) (StorageQuota, error) {
	return storageQuotaIn(ctx, s.db, clientID)
}

// BuyStoragePack buys quantity packs of one kind, paid from the wallet, for the current month. It returns the cost in rupiah.
func (s *Store) BuyStoragePack(ctx context.Context, clientID, packID int64, quantity int) (int64, error) {
	var cost int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var err error
		cost, err = s.buyStoragePackTx(ctx, tx, clientID, packID, quantity)
		return err
	})
	return cost, err
}

// buyStoragePackTx is BuyStoragePack inside a transaction that the caller runs.
func (s *Store) buyStoragePackTx(ctx context.Context, tx *sql.Tx, clientID, packID int64, quantity int) (int64, error) {
	var cost int64
	err := func() error {
		_, balance, err := lockClient(ctx, tx, clientID)
		if err != nil {
			return err
		}
		var sizeMB int
		var price int64
		if err := tx.QueryRowContext(ctx, `SELECT size_mb, price_per_month FROM storage_packs WHERE id = ?`, packID).Scan(&sizeMB, &price); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		cost = price * int64(quantity)
		if balance < cost {
			return ErrNotEnoughCredit
		}
		if err := move(ctx, tx, clientID, -cost, "storage quota", fmt.Sprintf("%d MB for one month (%d pack)", sizeMB*quantity, quantity)); err != nil {
			return err
		}
		// NULL until (no packs yet) reads as not active
		var active sql.NullBool
		if err := tx.QueryRowContext(ctx, `SELECT storage_quota_until > NOW(3) FROM clients WHERE id = ?`, clientID).Scan(&active); err != nil {
			return err
		}
		if active.Valid && active.Bool {
			_, err = tx.ExecContext(ctx, `UPDATE clients SET storage_quota_mb = storage_quota_mb + ?, storage_quota_cost = storage_quota_cost + ? WHERE id = ?`,
				sizeMB*quantity, cost, clientID)
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE clients SET storage_quota_mb = ?, storage_quota_cost = ?, storage_quota_until = DATE_ADD(NOW(3), INTERVAL 1 MONTH) WHERE id = ?`,
				sizeMB*quantity, cost, clientID)
		}
		return err
	}()
	return cost, err
}

// renewStorageQuotas renews the packs of every client whose month has run out. It returns how many renewed.
func (s *Store) renewStorageQuotas(ctx context.Context) (int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM clients WHERE storage_quota_mb > 0 AND storage_quota_until IS NOT NULL AND storage_quota_until <= NOW(3)`)
	if err != nil {
		return 0, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	renewed := 0
	for _, id := range ids {
		ok, err := s.renewStorageQuota(ctx, id)
		if err != nil {
			return renewed, err
		}
		if ok {
			renewed++
		}
	}
	return renewed, nil
}

// renewStorageQuota renews one client's packs if its month is still due, under the client row lock. When the wallet cannot pay,
// the packs go away. It reports whether the packs were renewed.
func (s *Store) renewStorageQuota(ctx context.Context, clientID int64) (bool, error) {
	renewed := false
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		_, balance, err := lockClient(ctx, tx, clientID)
		if err != nil {
			return err
		}
		var mb int
		var cost int64
		var due bool
		err = tx.QueryRowContext(ctx, `SELECT storage_quota_mb, storage_quota_cost, storage_quota_until IS NOT NULL AND storage_quota_until <= NOW(3) FROM clients WHERE id = ?`, clientID).Scan(&mb, &cost, &due)
		if err != nil {
			return err
		}
		if mb == 0 || !due {
			return nil
		}
		if balance < cost {
			_, err := tx.ExecContext(ctx, `UPDATE clients SET storage_quota_mb = 0, storage_quota_cost = 0, storage_quota_until = NULL WHERE id = ?`, clientID)
			return err
		}
		if err := move(ctx, tx, clientID, -cost, "storage quota", fmt.Sprintf("%d MB renewed for one month", mb)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE clients SET storage_quota_until = DATE_ADD(NOW(3), INTERVAL 1 MONTH) WHERE id = ?`, clientID); err != nil {
			return err
		}
		renewed = true
		return nil
	})
	return renewed, err
}

// ReservePicture records one picture of a client, but only when it fits in the client's storage. replacing is the key of
// the picture this one replaces ("" for none): its size is not counted, because it goes once the change is saved.
// The client row is locked for the short transaction only, so two uploads cannot both pass the limit. The caller uploads
// the object after this returns, and calls ForgetPicture if the upload fails. The record exists before the object does,
// so the lock is never held during the network upload.
func (s *Store) ReservePicture(ctx context.Context, clientID int64, key string, size int64, replacing string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, _, err := lockClient(ctx, tx, clientID); err != nil {
			return err
		}
		q, err := storageQuotaIn(ctx, tx, clientID)
		if err != nil {
			return err
		}
		if replacing != "" {
			var old int64
			if err := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT size_bytes FROM storage_objects WHERE object_key = ? AND client_id = ?), 0)`, replacing, clientID).Scan(&old); err != nil {
				return err
			}
			q.UsedBytes -= old
		}
		if q.UsedBytes+size > q.LimitBytes {
			return StorageFullError{UsedBytes: q.UsedBytes, LimitBytes: q.LimitBytes, SizeBytes: size}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO storage_objects (object_key, client_id, size_bytes) VALUES (?, ?, ?)`, key, clientID, size)
		return err
	})
}

// ForgetPicture removes a picture from the client's use. Call it once the object is gone from the Space.
func (s *Store) ForgetPicture(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM storage_objects WHERE object_key = ?`, key)
	return err
}

// UnrecordedPicture is a picture that exists in the database but has no size recorded yet (pictures uploaded before storage limits).
type UnrecordedPicture struct {
	Key      string
	ClientID int64
}

// UnrecordedPictures lists the content pictures and group logos that have no recorded size.
func (s *Store) UnrecordedPictures(ctx context.Context) ([]UnrecordedPicture, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT x.k, x.cid FROM (
		SELECT k.picture_key AS k, g.client_id AS cid FROM contents k JOIN screen_groups g ON g.id = k.group_id WHERE k.picture_key IS NOT NULL AND k.picture_key <> ''
		UNION
		SELECT g.logo_key, g.client_id FROM screen_groups g WHERE g.logo_key IS NOT NULL AND g.logo_key <> ''
	) x WHERE x.k NOT IN (SELECT object_key FROM storage_objects)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []UnrecordedPicture
	for rows.Next() {
		var p UnrecordedPicture
		if err := rows.Scan(&p.Key, &p.ClientID); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RecordPicture records the size of a picture that was uploaded before storage limits. An existing record is kept.
func (s *Store) RecordPicture(ctx context.Context, key string, clientID, size int64) error {
	_, err := s.db.ExecContext(ctx, `INSERT IGNORE INTO storage_objects (object_key, client_id, size_bytes) VALUES (?, ?, ?)`, key, clientID, size)
	return err
}
