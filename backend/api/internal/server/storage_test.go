package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"promodisplay/internal/auth"
	"promodisplay/internal/secret"
	"promodisplay/internal/storage"
	"promodisplay/internal/store"
)

// fakeObjects stands in for the Space. It keeps the objects in memory and records each put and delete, in order.
type fakeObjects struct {
	mu       sync.Mutex
	objects  map[string]string // key -> content type
	sizes    map[string]int64  // key -> size in bytes
	calls    []string          // "put <key>" or "delete <key>"
	checkErr error             // what Check returns
	settings storage.Settings  // the settings the server last built its client from
}

func (f *fakeObjects) Put(_ context.Context, key, contentType string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.objects[key] = contentType
	if f.sizes == nil {
		f.sizes = map[string]int64{}
	}
	f.sizes[key] = int64(len(data))
	f.calls = append(f.calls, "put "+key)
	return nil
}

func (f *fakeObjects) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.objects, key)
	delete(f.sizes, key)
	f.calls = append(f.calls, "delete "+key)
	return nil
}

func (f *fakeObjects) Size(_ context.Context, key string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n, ok := f.sizes[key]
	if !ok {
		return 0, storage.ErrMissing
	}
	return n, nil
}

func (f *fakeObjects) SignedURL(_ context.Context, key string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.objects[key]; !ok {
		return "", errors.New("no such object")
	}
	return "https://spaces.example/" + key + "?X-Amz-Signature=test", nil
}

func (f *fakeObjects) Check(context.Context) error { return f.checkErr }

// getNoRedirect sends a plain GET and does not follow redirects, so a 302 can be checked.
func getNoRedirect(t *testing.T, ts *httptest.Server, path string) (int, http.Header) {
	t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Get(ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	return res.StatusCode, res.Header
}

// developerToken makes a developer sign-in and returns its token.
func developerToken(t *testing.T, env *testServer, email string) string {
	t.Helper()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	if err := env.st.CreateDeveloper(context.Background(), email, hash); err != nil {
		t.Fatal(err)
	}
	return tokenFor(t, env.st, env.tk, email)
}

// clientToken makes a client with a sign-in and returns its sign-in token and client id.
func clientToken(t *testing.T, env *testServer, name, email string) (string, int64) {
	t.Helper()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	id, err := env.st.CreateClient(context.Background(), name, email, hash)
	if err != nil {
		t.Fatal(err)
	}
	// every client is capped at its free screens; these tests make several screens
	if err := env.st.SetScreenQuota(context.Background(), id, 5, 1); err != nil {
		t.Fatal(err)
	}
	return tokenFor(t, env.st, env.tk, email), id
}

func TestStorageSettingsAreSavedEncryptedAndNeverShown(t *testing.T) {
	env := newTestServer(t, false)
	dev := developerToken(t, env, uniqEmail("dev"))
	const secretKey = "first-secret-value"
	box, err := secret.NewBox(testSecret)
	if err != nil {
		t.Fatal(err)
	}

	// nothing saved yet
	code, out := call(t, env.ts, "GET", "/api/console/storage", dev, nil)
	if code != 200 || out["configured"] != false || out["secret_saved"] != false || out["endpoint"] != "" {
		t.Fatalf("GET before a save: status %d, body %v", code, out)
	}
	base := func(kv ...string) map[string]string {
		m := map[string]string{"endpoint": "https://sgp1.digitaloceanspaces.com", "region": "sgp1", "bucket": "dooh-dev", "access_key": "dev-access", "secret_key": secretKey}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}

	// a first save without a secret key is refused
	if code, out := call(t, env.ts, "PUT", "/api/console/storage", dev, base("secret_key", "")); code != 422 || out["error"] != "Enter the secret key." {
		t.Fatalf("first save without a secret: status %d, body %v", code, out)
	}
	// bad values are refused with 422 and nothing is saved
	for _, body := range []map[string]string{
		base("endpoint", "http://sgp1.digitaloceanspaces.com"),
		base("endpoint", "https://sgp1.digitaloceanspaces.com/dooh-dev"),
		base("region", "s"),
		base("bucket", "Dooh_Dev"),
		base("access_key", "dev access"),
		base("secret_key", "has space"),
	} {
		if code, out := call(t, env.ts, "PUT", "/api/console/storage", dev, body); code != 422 {
			t.Errorf("PUT with %v: status %d, body %v; want 422", body, code, out)
		}
	}
	if _, err := env.st.GetStorageSettings(context.Background()); err == nil {
		t.Fatal("a refused save still stored settings")
	}

	// a valid first save stores the secret encrypted
	code, out = call(t, env.ts, "PUT", "/api/console/storage", dev, base())
	if code != 200 || out["configured"] != true || out["secret_saved"] != true || out["bucket"] != "dooh-dev" {
		t.Fatalf("first save: status %d, body %v", code, out)
	}
	if strings.Contains(fmt.Sprint(out), secretKey) {
		t.Fatal("the save reply has the secret key")
	}
	row, err := env.st.GetStorageSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if plain, err := box.Open(row.SecretEnc); err != nil || plain != secretKey || row.SecretEnc == secretKey {
		t.Fatalf("stored secret: decrypts to %q, %v; want the saved key, kept encrypted", plain, err)
	}

	// the first client is built from the first save
	if code, out := call(t, env.ts, "POST", "/api/console/storage/test", dev, nil); code != 200 || out["ok"] != true {
		t.Fatalf("test after the first save: status %d, body %v", code, out)
	}
	if env.objs.settings.Bucket != "dooh-dev" {
		t.Fatalf("first client built for bucket %q, want dooh-dev", env.objs.settings.Bucket)
	}

	// a later save with a blank secret keeps the stored one, and the client is built again for the new bucket
	code, out = call(t, env.ts, "PUT", "/api/console/storage", dev, base("bucket", "dooh-prod", "secret_key", ""))
	if code != 200 || out["bucket"] != "dooh-prod" {
		t.Fatalf("save with blank secret: status %d, body %v", code, out)
	}
	row, err = env.st.GetStorageSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if plain, err := box.Open(row.SecretEnc); err != nil || plain != secretKey {
		t.Fatalf("after a blank-secret save the stored secret decrypts to %q, %v; want the old one", plain, err)
	}
	code, out = call(t, env.ts, "POST", "/api/console/storage/test", dev, nil)
	if code != 200 || out["ok"] != true || out["message"] != "Connected to bucket dooh-prod." {
		t.Fatalf("test connection: status %d, body %v", code, out)
	}
	if env.objs.settings.SecretKey != secretKey || env.objs.settings.Bucket != "dooh-prod" {
		t.Fatalf("client built from %+v; want the saved secret and the new bucket", env.objs.settings)
	}

	// the read-back never has the secret, and a failed test shows the reason without the secret
	code, out = call(t, env.ts, "GET", "/api/console/storage", dev, nil)
	if code != 200 || out["secret_saved"] != true || strings.Contains(fmt.Sprint(out), secretKey) {
		t.Fatalf("GET after a save: status %d, body %v; want secret_saved and no secret", code, out)
	}
	env.objs.checkErr = fmt.Errorf("access denied for key %s", secretKey) // the reason mentions the secret on purpose
	code, out = call(t, env.ts, "POST", "/api/console/storage/test", dev, nil)
	if code != 200 || out["ok"] != false || out["message"] == nil || strings.Contains(fmt.Sprint(out), secretKey) {
		t.Fatalf("failed test: status %d, body %v; want ok false and no secret", code, out)
	}
}

func TestUploadsNeedStorageSetup(t *testing.T) {
	env := newTestServer(t, false)
	dev := developerToken(t, env, uniqEmail("dev"))
	email := uniqEmail("unset")
	tok, _ := clientToken(t, env, "Unset client", email)
	api := makeToken(t, env.ts, tok)
	sid, _ := makeScreen(t, env.ts, tok, "Unset screen")
	gid := groupOfScreen(t, env.ts, tok, sid)

	code, out := upload(t, env.ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api, map[string]string{"name": "Shoes", "price": "1000"}, testPNG)
	if code != 503 || out["error"] != storageNotSet {
		t.Fatalf("upload with no storage: status %d, body %v; want 503 with the setup message", code, out)
	}
	if _, list := rawList(t, env.ts, fmt.Sprintf("/api/v1/groups/%d/contents", gid), api); len(list) != 0 {
		t.Fatalf("a refused upload left %d contents", len(list))
	}
	if code, out := call(t, env.ts, "POST", "/api/console/storage/test", dev, nil); code != 422 || out["error"] != "Save the storage settings first." {
		t.Fatalf("test with nothing saved: status %d, body %v", code, out)
	}
}

func TestPictureObjectsFollowTheirContents(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	email := uniqEmail("pics")
	tok, clientID := clientToken(t, env, "Picture client", email)
	api := makeToken(t, env.ts, tok)
	sid, _ := makeScreen(t, env.ts, tok, "Pictures screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	path := fmt.Sprintf("/api/v1/groups/%d/contents", gid)

	// the upload is stored under <client>/<group>/ with the picture's extension
	code, out := upload(t, env.ts, "POST", path, api, map[string]string{"name": "Shoes", "price": "1000"}, testPNG)
	if code != 201 {
		t.Fatalf("create content: status %d, body %v", code, out)
	}
	cid := int64(out["id"].(float64))
	first, err := env.st.ContentPicture(ctx, gid, cid)
	if err != nil {
		t.Fatal(err)
	}
	if prefix := fmt.Sprintf("dooh/%d/%d/", clientID, gid); !strings.HasPrefix(first.Key, prefix) || !strings.HasSuffix(first.Key, ".png") || env.objs.objects[first.Key] != "image/png" {
		t.Fatalf("first key %q: want prefix %q, a .png name, stored as image/png", first.Key, prefix)
	}

	// a replaced picture: the new object is uploaded first, then the old one is deleted
	before := len(env.objs.calls)
	if code, out := upload(t, env.ts, "PUT", fmt.Sprintf("/api/v1/contents/%d", cid), api, map[string]string{}, testWEBP); code != 200 {
		t.Fatalf("replace picture: status %d, body %v", code, out)
	}
	second, err := env.st.ContentPicture(ctx, gid, cid)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprint(env.objs.calls[before:]), fmt.Sprint([]string{"put " + second.Key, "delete " + first.Key}); got != want {
		t.Fatalf("calls on replace = %s, want %s", got, want)
	}
	if second.Key == first.Key || !strings.HasSuffix(second.Key, ".webp") || env.objs.has(first.Key) || !env.objs.has(second.Key) {
		t.Fatalf("after replace: old %q still there or new %q missing", first.Key, second.Key)
	}

	// a text-only update uploads and deletes nothing
	before = len(env.objs.calls)
	if code, out := upload(t, env.ts, "PUT", fmt.Sprintf("/api/v1/contents/%d", cid), api, map[string]string{"promo_title": "New title"}, nil); code != 200 {
		t.Fatalf("text update: status %d, body %v", code, out)
	}
	if len(env.objs.calls) != before {
		t.Fatalf("a text-only update made storage calls: %v", env.objs.calls[before:])
	}

	// another group, with its own screen and picture
	other, _ := makeScreen(t, env.ts, tok, "Other screen")
	ogid := groupOfScreen(t, env.ts, tok, other)
	code, out = upload(t, env.ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api, map[string]string{"name": "Hat", "price": "5"}, testJPEG)
	if code != 201 {
		t.Fatalf("second content: status %d, body %v", code, out)
	}
	hatKey := mustKey(t, env, gid, int64(out["id"].(float64)))
	code, out = upload(t, env.ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", ogid), api, map[string]string{"name": "Bag", "price": "7"}, testPNG)
	if code != 201 {
		t.Fatalf("other group content: status %d, body %v", code, out)
	}
	otherKey := mustKey(t, env, ogid, int64(out["id"].(float64)))

	// deleting a screen keeps its group's contents: the pictures stay
	if code, _ := call(t, env.ts, "DELETE", fmt.Sprintf("/api/admin/screens/%d", sid), tok, nil); code != 204 {
		t.Fatalf("delete screen: status %d, want 204", code)
	}
	if !env.objs.has(second.Key) || !env.objs.has(hatKey) {
		t.Fatal("deleting a screen removed its group's pictures")
	}

	// deleting a group deletes the objects of its contents, and leaves another group's object alone
	if code, _ := call(t, env.ts, "DELETE", fmt.Sprintf("/api/admin/groups/%d", gid), tok, nil); code != 204 {
		t.Fatalf("delete group: status %d, want 204", code)
	}
	if env.objs.has(second.Key) || env.objs.has(hatKey) {
		t.Fatal("deleting a group left its picture objects behind")
	}
	if !env.objs.has(otherKey) {
		t.Fatal("deleting a group removed another group's picture")
	}

	// deleting a content deletes its object
	if code, _ := call(t, env.ts, "DELETE", fmt.Sprintf("/api/v1/contents/%d", int64(out["id"].(float64))), api, nil); code != 204 {
		t.Fatalf("delete content: status %d, want 204", code)
	}
	if env.objs.has(otherKey) || len(env.objs.objects) != 0 {
		t.Fatalf("after deleting the content, objects left: %v", env.objs.objects)
	}
}

// mustKey returns the picture key of a content, for the test.
func mustKey(t *testing.T, env *testServer, groupID, contentID int64) string {
	t.Helper()
	pic, err := env.st.ContentPicture(context.Background(), groupID, contentID)
	if err != nil || pic.Key == "" {
		t.Fatalf("picture key of content %d = %q, %v", contentID, pic.Key, err)
	}
	return pic.Key
}

func (f *fakeObjects) has(key string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.objects[key]
	return ok
}

func TestFailedSaveRemovesItsUpload(t *testing.T) {
	env := newTestServer(t, true)
	_, clientID := clientToken(t, env, "Ghost client", uniqEmail("ghost")) // a picture needs a real client: its storage is counted there
	// a group that does not exist: the upload happens, then the database refuses the row
	c := store.Content{GroupID: 999999999, Name: "Ghost", Currency: "IDR", Price: 1}
	if _, err := env.srv.saveContent(context.Background(), &c, clientID, "image/png", testPNG); err == nil {
		t.Fatal("a row for a screen that does not exist was saved")
	}
	if len(env.objs.objects) != 0 || len(env.objs.calls) != 2 {
		t.Fatalf("objects after the failed save = %v, calls %v; want none left, one put and its delete", env.objs.objects, env.objs.calls)
	}
	if env.objs.calls[0] != "put "+strings.TrimPrefix(env.objs.calls[1], "delete ") {
		t.Fatalf("calls %v: the delete is not for the object that was put", env.objs.calls)
	}
}
