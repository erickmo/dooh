package store

import (
	"context"
	"testing"
)

func TestClientFreeStorageAddsOnTopOfTheDefault(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	id := billedClient(t, s, 1)
	def, _, err := s.GetStorageAllowance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetClientFree(ctx, id, 0, 49); err != nil {
		t.Fatal(err)
	}
	q, err := s.StorageQuotaOf(ctx, id)
	if err != nil || q.DefaultMB != def || q.BonusMB != 49 || q.LimitBytes != int64(def+49)*BytesPerMB {
		t.Fatalf("bonus 49 MB: default %d, bonus %d, limit %d, err %v; want default %d, bonus 49, limit %d MB", q.DefaultMB, q.BonusMB, q.LimitBytes, err, def, def+49)
	}
	if err := s.SetClientFree(ctx, id, 0, 0); err != nil {
		t.Fatal(err)
	}
	q, err = s.StorageQuotaOf(ctx, id)
	if err != nil || q.LimitBytes != int64(def)*BytesPerMB {
		t.Fatalf("cleared bonus: limit %d, err %v; want the default %d MB", q.LimitBytes, err, def)
	}
}
