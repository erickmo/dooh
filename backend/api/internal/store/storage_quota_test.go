package store

import (
	"context"
	"errors"
	"testing"
)

// A client buys a storage pack for one month. The pack adds its MB to the free storage. The month renews from the wallet
// at the price it cost. When the wallet is empty at renewal, the packs go away. Pictures already stored stay.
func TestStoragePacksRenewFromTheWalletAndLapse(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if err := s.SaveStoragePacks(ctx, []StoragePack{{SizeMB: 5, PricePerMonth: 20000}}); err != nil {
		t.Fatal(err)
	}
	packs, err := s.ListStoragePacks(ctx)
	if err != nil || len(packs) != 1 {
		t.Fatalf("packs: %v, err %v; want one pack", packs, err)
	}
	id := billedClient(t, s, 1)
	if _, err := s.BuyStoragePack(ctx, id, packs[0].ID, 1); !errors.Is(err, ErrNotEnoughCredit) {
		t.Fatalf("buy with no credit: %v, want ErrNotEnoughCredit", err)
	}
	if err := s.AddCredit(ctx, id, 100000, "test"); err != nil {
		t.Fatal(err)
	}

	// one pack: 5 MB more for one month, 20,000 rupiah
	if cost, err := s.BuyStoragePack(ctx, id, packs[0].ID, 1); err != nil || cost != 20000 {
		t.Fatalf("buy one: cost %d, err %v, want 20000", cost, err)
	}
	// two more packs while the month runs: 10 MB more, 40,000 rupiah, same month
	if cost, err := s.BuyStoragePack(ctx, id, packs[0].ID, 2); err != nil || cost != 40000 {
		t.Fatalf("buy two: cost %d, err %v, want 40000", cost, err)
	}
	b, err := s.BillingFor(ctx, id)
	if err != nil || b.StorageExtraMB != 15 || b.StorageLimitBytes != 16*BytesPerMB || b.StorageUntil == nil || b.Balance != 40000 {
		t.Fatalf("after buys: extra %d MB, limit %d, until %v, balance %d, err %v; want 15 MB extra, limit 16 MB, balance 40000",
			b.StorageExtraMB, b.StorageLimitBytes, b.StorageUntil, b.Balance, err)
	}
	if len(b.StoragePacks) != 1 {
		t.Fatalf("billing packs: %v, want one", b.StoragePacks)
	}

	// the month runs out; the wallet pays the renewal of 60,000 (the cost of all the packs) once it has enough
	if _, err := s.db.ExecContext(ctx, `UPDATE clients SET storage_quota_until = DATE_SUB(NOW(3), INTERVAL 1 SECOND) WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCredit(ctx, id, 60000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.StorageExtraMB != 15 || b.Balance != 40000 {
		t.Fatalf("after renewal: extra %d MB, balance %d, err %v; want 15 MB kept, balance 40000", b.StorageExtraMB, b.Balance, err)
	}

	// the wallet is empty at the next renewal: the packs go away
	if err := s.AddCredit(ctx, id, -40000, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE clients SET storage_quota_until = DATE_SUB(NOW(3), INTERVAL 1 SECOND) WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	b, err = s.BillingFor(ctx, id)
	if err != nil || b.StorageExtraMB != 0 || b.StorageUntil != nil || b.StorageLimitBytes != BytesPerMB {
		t.Fatalf("after lapse: extra %d MB, until %v, limit %d, err %v; want no extra, limit 1 MB", b.StorageExtraMB, b.StorageUntil, b.StorageLimitBytes, err)
	}
}

// A picture is recorded only when it fits. The free storage is 1 MB by default. A refused picture leaves nothing behind,
// and a forgotten picture frees its bytes.
func TestStorageReserveRefusesWhatDoesNotFit(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	id := billedClient(t, s, 1)

	if err := s.ReservePicture(ctx, id, "dooh/test/a.jpg", 600000, ""); err != nil {
		t.Fatalf("first picture: %v", err)
	}
	err := s.ReservePicture(ctx, id, "dooh/test/b.jpg", 600000, "")
	var full StorageFullError
	if !errors.As(err, &full) || full.LimitBytes != BytesPerMB || full.UsedBytes != 600000 {
		t.Fatalf("second picture: %v, want StorageFullError with 600000 used of 1 MB", err)
	}
	if err := s.ForgetPicture(ctx, "dooh/test/a.jpg"); err != nil {
		t.Fatal(err)
	}
	if err := s.ReservePicture(ctx, id, "dooh/test/b.jpg", 600000, ""); err != nil {
		t.Fatalf("second picture after forget: %v", err)
	}
}

// A replacement counts only the new picture: the old one goes once the change is saved. 600,000 bytes stored, then a
// 500,000-byte picture replaces it: 500,000 bytes after the change, which fits in 1 MB. A third picture that does not
// replace anything (600,000 more) does not fit.
func TestStorageReplacementCountsOnlyTheNewPicture(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	id := billedClient(t, s, 1)
	if err := s.ReservePicture(ctx, id, "dooh/test/old.jpg", 600000, ""); err != nil {
		t.Fatalf("first picture: %v", err)
	}
	if err := s.ReservePicture(ctx, id, "dooh/test/new.jpg", 500000, "dooh/test/old.jpg"); err != nil {
		t.Fatalf("replacement that fits after the swap: %v", err)
	}
	// the old picture is deleted once the change is saved: only the new 500,000 bytes remain
	if err := s.ForgetPicture(ctx, "dooh/test/old.jpg"); err != nil {
		t.Fatal(err)
	}
	err := s.ReservePicture(ctx, id, "dooh/test/extra.jpg", 600000, "")
	var full StorageFullError
	if !errors.As(err, &full) {
		t.Fatalf("extra picture with nothing replaced: %v, want StorageFullError", err)
	}
}

// The developer sets the free storage and the video cap. Both are kept in MB, and the packs come back smallest first.
func TestStorageSettingsAreSaved(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	freeMB, videoMB, err := s.GetStorageAllowance(ctx)
	if err != nil || freeMB != 1 || videoMB != 500 {
		t.Fatalf("defaults: free %d, video %d, err %v; want 1 and 500", freeMB, videoMB, err)
	}
	if err := s.SaveStorageAllowance(ctx, 2, 300); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveStoragePacks(ctx, []StoragePack{{SizeMB: 50, PricePerMonth: 9000}, {SizeMB: 10, PricePerMonth: 3000}}); err != nil {
		t.Fatal(err)
	}
	freeMB, videoMB, err = s.GetStorageAllowance(ctx)
	packs, perr := s.ListStoragePacks(ctx)
	if err != nil || perr != nil || freeMB != 2 || videoMB != 300 || len(packs) != 2 || packs[0].SizeMB != 10 {
		t.Fatalf("saved: free %d, video %d, packs %v, errs %v %v", freeMB, videoMB, packs, err, perr)
	}
}
