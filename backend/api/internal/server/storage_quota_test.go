package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A picture uploaded before storage limits has no record. At start-up its size is recorded, so the client's storage counts it.
func TestOldPicturesAreCountedAtStartUp(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	tok, clientID := clientToken(t, env, "Old client", uniqEmail("old"))
	api := makeToken(t, env.ts, tok)
	sid, _ := makeScreen(t, env.ts, tok, "Old screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	code, out := upload(t, env.ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api, map[string]string{"name": "Old one", "price": "1000"}, testPNG)
	if code != http.StatusCreated {
		t.Fatalf("create content: status %d, %v", code, out)
	}
	key := mustKey(t, env, gid, int64(out["id"].(float64)))

	// take the record away, as if the picture was uploaded before storage limits
	if err := env.st.ForgetPicture(ctx, key); err != nil {
		t.Fatal(err)
	}
	if q, err := env.st.StorageQuotaOf(ctx, clientID); err != nil || q.UsedBytes != 0 {
		t.Fatalf("before the count: used %d, err %v; want 0", q.UsedBytes, err)
	}
	env.srv.CountOldPictures(ctx)
	if q, err := env.st.StorageQuotaOf(ctx, clientID); err != nil || q.UsedBytes != int64(len(testPNG)) {
		t.Fatalf("after the count: used %d, err %v; want %d", q.UsedBytes, err, len(testPNG))
	}
}

// The free storage is 1 MB. A picture that does not fit is refused with 413 and nothing is uploaded. The client buys one
// 1 MB pack from its wallet. Then a picture that fits is stored, and the next one is refused.
func TestClientBuysStorageAndPicturesStopWhenFull(t *testing.T) {
	env := newTestServer(t, true)
	dev := developerToken(t, env, uniqEmail("dev"))
	email := uniqEmail("quota")
	tok, clientID := clientToken(t, env, "Quota client", email)
	api := makeToken(t, env.ts, tok)
	sid, _ := makeScreen(t, env.ts, tok, "Quota screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	path := fmt.Sprintf("/api/v1/groups/%d/contents", gid)

	// the developer sets the free storage and one pack: 1 MB for 5,000 a month
	code, out := call(t, env.ts, "PUT", "/api/console/storage-settings", dev, map[string]any{
		"free_storage_mb": 1,
		"video_cap_mb":    500,
		"packs":           []map[string]any{{"size_mb": 1, "price_per_month": 5000}},
	})
	if code != http.StatusOK {
		t.Fatalf("save storage settings: status %d, %v", code, out)
	}
	packs, _ := out["packs"].([]any)
	if len(packs) != 1 {
		t.Fatalf("settings packs: %v, want one", out["packs"])
	}
	packID := packs[0].(map[string]any)["id"]

	// a 1.1 MB picture does not fit in the free 1 MB
	big := append(append([]byte{}, testPNG...), make([]byte, 1<<20+100*1024)...)
	code, out = upload(t, env.ts, "POST", path, api, map[string]string{"name": "Big one", "price": "1000"}, big)
	if code != http.StatusRequestEntityTooLarge || !strings.Contains(fmt.Sprint(out["error"]), "Storage full") {
		t.Fatalf("big picture on free storage: status %d, %v; want 413 with the storage full message", code, out)
	}

	// no credit: the pack is refused
	if code, out := call(t, env.ts, "POST", "/api/admin/storage-quota/buy", tok, map[string]any{"pack_id": packID, "quantity": 1}); code != http.StatusPaymentRequired {
		t.Fatalf("buy with no credit: status %d, %v; want 402", code, out)
	}
	if err := env.st.AddCredit(t.Context(), clientID, 100000, "test", false); err != nil {
		t.Fatal(err)
	}
	code, out = call(t, env.ts, "POST", "/api/admin/storage-quota/buy", tok, map[string]any{"pack_id": packID, "quantity": 1})
	if code != http.StatusOK || out["storage_limit_bytes"] != float64(2<<20) || out["balance"] != float64(95000) {
		t.Fatalf("buy: status %d, %v; want 200, limit 2 MB, balance 95000", code, out)
	}

	// the big picture fits now, and a second one does not
	code, out = upload(t, env.ts, "POST", path, api, map[string]string{"name": "Big one", "price": "1000"}, big)
	if code != http.StatusCreated {
		t.Fatalf("big picture after the pack: status %d, %v; want 201", code, out)
	}
	code, out = upload(t, env.ts, "POST", path, api, map[string]string{"name": "Big two", "price": "1000"}, big)
	if code != http.StatusRequestEntityTooLarge {
		t.Fatalf("second big picture: status %d, %v; want 413", code, out)
	}

	// the billing read shows the same numbers the navbar uses
	code, out = call(t, env.ts, "GET", "/api/admin/billing", tok, nil)
	if code != http.StatusOK || out["storage_used_bytes"] == float64(0) || out["storage_limit_bytes"] != float64(2<<20) {
		t.Fatalf("billing after uploads: status %d, %v; want used above 0 and limit 2 MB", code, out)
	}
}

// Only a developer may set storage settings, and a pack must have a size and a price.
func TestStorageSettingsNeedAValidPack(t *testing.T) {
	env := newTestServer(t, false)
	dev := developerToken(t, env, uniqEmail("dev"))
	tok, _ := clientToken(t, env, "Settings client", uniqEmail("settings"))

	if code, _ := call(t, env.ts, "PUT", "/api/console/storage-settings", tok, map[string]any{"free_storage_mb": 1, "video_cap_mb": 500}); code == http.StatusOK {
		t.Fatalf("client saved storage settings: status %d, want refused", code)
	}
	code, out := call(t, env.ts, "PUT", "/api/console/storage-settings", dev, map[string]any{
		"free_storage_mb": 1,
		"video_cap_mb":    500,
		"packs":           []map[string]any{{"size_mb": 0, "price_per_month": 5000}},
	})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("pack with size 0: status %d, %v; want 422", code, out)
	}
}
