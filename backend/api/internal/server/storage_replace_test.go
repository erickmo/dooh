package server

import (
	"fmt"
	"net/http"
	"testing"
)

// The free storage is 1 MB. A client stores a 600,000-byte picture. Replacing it with a 500,000-byte picture must work:
// the old picture goes once the change is saved, so only the new one counts. A second new 600,000-byte picture is refused.
func TestReplacingAPictureCountsOnlyTheNewOne(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Replace client", uniqEmail("replace"))
	api := makeToken(t, env.ts, tok)
	sid, _ := makeScreen(t, env.ts, tok, "Replace screen")
	gid := groupOfScreen(t, env.ts, tok, sid)

	pic := func(n int) []byte {
		return append(append([]byte{}, testPNG...), make([]byte, n-len(testPNG))...)
	}
	code, out := upload(t, env.ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api, map[string]string{"name": "First", "price": "1000"}, pic(600000))
	if code != http.StatusCreated {
		t.Fatalf("first picture: status %d, %v; want 201", code, out)
	}
	cid := int64(out["id"].(float64))

	code, out = upload(t, env.ts, "PUT", fmt.Sprintf("/api/v1/contents/%d", cid), api, map[string]string{"name": "First"}, pic(500000))
	if code != http.StatusOK {
		t.Fatalf("replace with a smaller picture: status %d, %v; want 200", code, out)
	}

	code, out = upload(t, env.ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api, map[string]string{"name": "Second", "price": "1000"}, pic(600000))
	if code != http.StatusRequestEntityTooLarge {
		t.Fatalf("second new picture: status %d, %v; want 413", code, out)
	}
}
