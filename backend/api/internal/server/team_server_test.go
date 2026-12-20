package server

import (
	"context"
	"fmt"
	"testing"

	"promodisplay/internal/auth"
)

// TestTeamRolesAndGuards: the owner adds an editor and a viewer. The editor changes groups but not the team, billing or
// API tokens. The viewer only reads. The owner cannot change their own sign-in. A reset password or a removal signs the
// person out at once. The sign-in reply carries the role.
func TestTeamRolesAndGuards(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	ownerEmail := uniqEmail("team-owner")
	clientID, err := st.CreateClient(ctx, "Team client", ownerEmail, hash)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetScreenQuota(ctx, clientID, 5, 1); err != nil {
		t.Fatal(err)
	}
	owner := tokenFor(t, st, tk, ownerEmail)
	ownerUser, err := st.UserByEmail(ctx, ownerEmail)
	if err != nil {
		t.Fatal(err)
	}

	editorEmail := uniqEmail("team-editor")
	viewerEmail := uniqEmail("team-viewer")
	code, out := call(t, ts, "POST", "/api/admin/team", owner, map[string]string{"email": editorEmail, "password": "editor-pass-1", "role": "editor"})
	if code != 201 {
		t.Fatalf("add editor: status %d, body %v", code, out)
	}
	editorID := int64(out["id"].(float64))
	code, out = call(t, ts, "POST", "/api/admin/team", owner, map[string]string{"email": viewerEmail, "password": "viewer-pass-1", "role": "viewer"})
	if code != 201 {
		t.Fatalf("add viewer: status %d, body %v", code, out)
	}
	viewerID := int64(out["id"].(float64))
	if code, _ := call(t, ts, "POST", "/api/admin/team", owner, map[string]string{"email": editorEmail, "password": "another-pass-2", "role": "viewer"}); code != 409 {
		t.Fatalf("add with an email in use: status %d, want 409", code)
	}
	if code, _ := call(t, ts, "POST", "/api/admin/team", owner, map[string]string{"email": uniqEmail("team-bad"), "password": "short", "role": "viewer"}); code != 422 {
		t.Fatalf("add with a short password: status %d, want 422", code)
	}
	if code, _ := call(t, ts, "POST", "/api/admin/team", owner, map[string]string{"email": uniqEmail("team-role"), "password": "viewer-pass-9", "role": "boss"}); code != 422 {
		t.Fatalf("add with an unknown role: status %d, want 422", code)
	}

	editor := tokenFor(t, st, tk, editorEmail)
	viewer := tokenFor(t, st, tk, viewerEmail)

	// the editor changes content; the viewer only reads
	if code, out := call(t, ts, "POST", "/api/admin/groups", editor, map[string]string{"name": "Editor group"}); code != 201 {
		t.Fatalf("editor creates a group: status %d, body %v", code, out)
	}
	if code, _ := call(t, ts, "POST", "/api/admin/groups", viewer, map[string]string{"name": "Viewer group"}); code != 403 {
		t.Fatalf("viewer creates a group: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "GET", "/api/admin/groups", viewer, nil); code != 200 {
		t.Fatalf("viewer reads groups: status %d, want 200", code)
	}

	// the editor does not run the team, the API tokens or the time zone
	if code, _ := call(t, ts, "POST", "/api/admin/team", editor, map[string]string{"email": uniqEmail("team-x"), "password": "editor-pass-3", "role": "viewer"}); code != 403 {
		t.Fatalf("editor adds a sign-in: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "POST", "/api/admin/api-tokens", editor, map[string]string{"name": "shop"}); code != 403 {
		t.Fatalf("editor creates an API token: status %d, want 403", code)
	}
	if code, _ := call(t, ts, "PUT", "/api/admin/time-zone", editor, nil); code != 403 {
		t.Fatalf("editor changes the time zone: status %d, want 403", code)
	}

	// everyone sees the team, owners first; the owner's own row is marked
	_, members := rawList(t, ts, "/api/admin/team", viewer)
	if len(members) != 3 || members[0]["role"] != "owner" || members[0]["you"] != false || members[2]["role"] != "viewer" {
		t.Fatalf("viewer's team list %v, want three rows, owner first", members)
	}
	_, ownerRows := rawList(t, ts, "/api/admin/team", owner)
	marked := 0
	for _, m := range ownerRows {
		if m["you"] == true {
			marked++
			if fmt.Sprint(m["id"]) != fmt.Sprint(float64(ownerUser.ID)) {
				t.Fatalf("row marked you is %v, want the owner %d", m["id"], ownerUser.ID)
			}
		}
	}
	if marked != 1 {
		t.Fatalf("%d rows marked you, want 1", marked)
	}

	// the owner promotes the viewer; the owner cannot change their own sign-in
	if code, out := call(t, ts, "PUT", fmt.Sprintf("/api/admin/team/%d", viewerID), owner, map[string]string{"role": "editor"}); code != 204 {
		t.Fatalf("owner promotes the viewer: status %d, body %v", code, out)
	}
	if code, _ := call(t, ts, "PUT", fmt.Sprintf("/api/admin/team/%d", ownerUser.ID), owner, map[string]string{"role": "viewer"}); code != 422 {
		t.Fatalf("owner demotes own sign-in: status %d, want 422", code)
	}
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/team/%d", ownerUser.ID), owner, nil); code != 422 {
		t.Fatalf("owner removes own sign-in: status %d, want 422", code)
	}

	// a reset password signs out the old token, and the new password signs in with the role in the reply
	if code, out := call(t, ts, "POST", fmt.Sprintf("/api/admin/team/%d/password", editorID), owner, map[string]string{"password": "editor-pass-new"}); code != 204 {
		t.Fatalf("owner resets the editor's password: status %d, body %v", code, out)
	}
	if code, _ := call(t, ts, "GET", "/api/admin/groups", editor, nil); code != 401 {
		t.Fatalf("editor's old token after a reset: status %d, want 401", code)
	}
	code, out = call(t, ts, "POST", "/api/login", "", map[string]string{"email": editorEmail, "password": "editor-pass-new"})
	if code != 200 || out["client_role"] != "editor" || out["role"] != "client" {
		t.Fatalf("editor signs in with the new password: status %d, body %v; want 200 with client_role editor", code, out)
	}

	// a removed sign-in cannot sign in or use its old token
	if code, out := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/team/%d", viewerID), owner, nil); code != 204 {
		t.Fatalf("owner removes the viewer: status %d, body %v", code, out)
	}
	if code, _ := call(t, ts, "GET", "/api/admin/groups", viewer, nil); code != 401 {
		t.Fatalf("removed sign-in's token: status %d, want 401", code)
	}
	if code, _ := call(t, ts, "POST", "/api/login", "", map[string]string{"email": viewerEmail, "password": "viewer-pass-1"}); code != 401 {
		t.Fatalf("removed sign-in signs in: status %d, want 401", code)
	}
	if code, _ := call(t, ts, "PUT", fmt.Sprintf("/api/admin/team/%d", 987654321), owner, map[string]string{"role": "viewer"}); code != 404 {
		t.Fatalf("change a sign-in outside the team: status %d, want 404", code)
	}

	// the developer's client list shows the client once, although it has two sign-ins
	devEmail := uniqEmail("team-dev")
	if err := st.CreateDeveloper(ctx, devEmail, hash); err != nil {
		t.Fatal(err)
	}
	dev := tokenFor(t, st, tk, devEmail)
	_, clients := rawList(t, ts, "/api/console/clients", dev)
	rows := 0
	for _, c := range clients {
		if fmt.Sprint(c["id"]) == fmt.Sprint(float64(clientID)) {
			rows++
		}
	}
	if rows != 1 {
		t.Fatalf("client listed %d times in the developer console, want 1", rows)
	}
}
