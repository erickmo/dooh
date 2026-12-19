package server

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"promodisplay/internal/auth"
)

// TestSectionsSplitAGroupAndScreensPickOne: a group has sections; each promo is in one section or none; a screen shows
// every section, or only the one it picked. Sections stay in their group, deleting a section moves its promos to no
// section, and moving a screen to another group resets its pick. Another client cannot touch them.
func TestSectionsSplitAGroupAndScreensPickOne(t *testing.T) {
	ts, st, tk := setup(t)
	ctx := context.Background()
	hash, err := auth.HashPassword("correct-horse")
	if err != nil {
		t.Fatal(err)
	}
	email := uniqEmail("sections")
	sectionID, err := st.CreateClient(ctx, "Section client", email, hash)
	if err != nil {
		t.Fatal(err)
	}
	// every client is capped at its free screens; this one buys room for the screens it makes
	if err := st.SetScreenQuota(ctx, sectionID, 5, 1); err != nil {
		t.Fatal(err)
	}
	tok := tokenFor(t, st, tk, email)
	api := makeToken(t, ts, tok)
	sid, key := makeScreen(t, ts, tok, "Lobby screen")
	gid := groupOfScreen(t, ts, tok, sid)
	osid, otherKey := makeScreen(t, ts, tok, "Other screen")
	ogid := groupOfScreen(t, ts, tok, osid)

	// two sections in the group, one section in the other group; a blank name is refused
	newSection := func(group int64, name string) (int, map[string]any) {
		return call(t, ts, "POST", fmt.Sprintf("/api/admin/groups/%d/sections", group), tok, map[string]string{"name": name})
	}
	code, out := newSection(gid, "Product promo")
	if code != 201 {
		t.Fatalf("create section: status %d, body %v", code, out)
	}
	promo := int64(out["id"].(float64))
	code, out = newSection(gid, "Membership invitation")
	if code != 201 {
		t.Fatalf("create section: status %d, body %v", code, out)
	}
	invite := int64(out["id"].(float64))
	if code, _ := newSection(gid, "   "); code != 422 {
		t.Fatalf("blank section name: status %d, want 422", code)
	}
	code, out = newSection(ogid, "Other group's section")
	if code != 201 {
		t.Fatalf("create section in other group: status %d, body %v", code, out)
	}
	otherSection := int64(out["id"].(float64))

	// one promo in each section, one in no section
	addPromo := func(name string, section int64) (int, map[string]any) {
		return upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api,
			map[string]string{"name": name, "price": "1000", "section_id": fmt.Sprint(section)}, testPNG)
	}
	if code, out := addPromo("Shoes", promo); code != 201 || out["section_id"] != float64(promo) {
		t.Fatalf("promo in a section: status %d, body %v", code, out)
	}
	if code, out := addPromo("Concert ticket", invite); code != 201 || out["section_id"] != float64(invite) {
		t.Fatalf("invitation promo: status %d, body %v", code, out)
	}
	if code, out := addPromo("Loose promo", 0); code != 201 || out["section_id"] != 0.0 {
		t.Fatalf("promo with no section: status %d, body %v", code, out)
	}
	// a section of another group, or a number that is not a section, is refused
	if code, out := addPromo("Wrong group", otherSection); code != 400 || !strings.Contains(fmt.Sprint(out["error"]), "section") {
		t.Fatalf("promo in another group's section: status %d, body %v", code, out)
	}
	if code, out := upload(t, ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api,
		map[string]string{"name": "Bad number", "price": "1", "section_id": "abc"}, testPNG); code != 400 {
		t.Fatalf("section_id abc: status %d, body %v", code, out)
	}
	// the section list counts the promos in each section
	code, list := rawList(t, ts, fmt.Sprintf("/api/v1/groups/%d/sections", gid), api)
	if code != 200 || len(list) != 2 || list[0]["content_count"] != 1.0 || list[1]["content_count"] != 1.0 {
		t.Fatalf("sections = %v (status %d); want two, one promo each", list, code)
	}

	// what a screen shows: all promos by default, then only the picked section
	promoNames := func(key string) []string {
		_, _, body := getRaw(t, ts, "/screen/"+key+"/promos")
		var reply struct {
			Promos []struct {
				Name string `json:"name"`
			} `json:"promos"`
		}
		json.Unmarshal(body, &reply)
		var names []string
		for _, p := range reply.Promos {
			names = append(names, p.Name)
		}
		return names
	}
	pick := func(screen, section int64) (int, map[string]any) {
		return call(t, ts, "PUT", fmt.Sprintf("/api/admin/screens/%d/shown-section", screen), tok, map[string]int64{"section_id": section})
	}
	if got := promoNames(key); len(got) != 3 {
		t.Fatalf("screen shows %v; want all three promos", got)
	}
	if code, out := pick(sid, invite); code != 200 || out["shown_section_id"] != float64(invite) {
		t.Fatalf("pick a section: status %d, body %v", code, out)
	}
	if got := promoNames(key); len(got) != 1 || got[0] != "Concert ticket" {
		t.Fatalf("screen shows %v; want only Concert ticket", got)
	}
	if code, _ := pick(sid, otherSection); code != 400 {
		t.Fatalf("pick a section of another group: status %d, want 400", code)
	}
	if got := promoNames(key); len(got) != 1 {
		t.Fatalf("screen changed after a refused pick: %v", got)
	}
	if code, out := pick(sid, 0); code != 200 || out["shown_section_id"] != 0.0 || len(promoNames(key)) != 3 {
		t.Fatalf("show all sections again: status %d, body %v", code, out)
	}

	// rename a section; a rival client cannot see, rename or delete it
	if code, out := call(t, ts, "PUT", fmt.Sprintf("/api/admin/sections/%d", promo), tok, map[string]string{"name": "Product promos"}); code != 200 || out["name"] != "Product promos" || out["content_count"] != 1.0 {
		t.Fatalf("rename section: status %d, body %v", code, out)
	}
	rivalEmail := uniqEmail("rival")
	if _, err := st.CreateClient(ctx, "Rival client", rivalEmail, hash); err != nil {
		t.Fatal(err)
	}
	rival := tokenFor(t, st, tk, rivalEmail)
	if code, _ := call(t, ts, "GET", fmt.Sprintf("/api/admin/groups/%d/sections", gid), rival, nil); code != 404 {
		t.Fatalf("rival lists sections: status %d, want 404", code)
	}
	if code, _ := call(t, ts, "PUT", fmt.Sprintf("/api/admin/sections/%d", promo), rival, map[string]string{"name": "Stolen"}); code != 404 {
		t.Fatalf("rival renames a section: status %d, want 404", code)
	}
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/sections/%d", promo), rival, nil); code != 404 {
		t.Fatalf("rival deletes a section: status %d, want 404", code)
	}

	// delete the invitation section while the screen shows it: its promo goes to no section and the screen shows all again
	if code, _ := pick(sid, invite); code != 200 {
		t.Fatalf("pick before delete: status %d", code)
	}
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/sections/%d", invite), tok, nil); code != 204 {
		t.Fatalf("delete section: status %d, want 204", code)
	}
	if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/sections/%d", invite), tok, nil); code != 404 {
		t.Fatalf("delete section twice: status %d, want 404", code)
	}
	if _, screen := call(t, ts, "GET", fmt.Sprintf("/api/admin/screens/%d", sid), tok, nil); screen["shown_section_id"] != 0.0 {
		t.Fatalf("screen still picks the deleted section: %v", screen["shown_section_id"])
	}
	if _, promos := rawList(t, ts, fmt.Sprintf("/api/admin/groups/%d/contents", gid), tok); !hasPromo(promos, "Concert ticket", 0) {
		t.Fatalf("Concert ticket should have no section now: %v", promos)
	}
	if got := promoNames(key); len(got) != 3 {
		t.Fatalf("screen shows %v after the delete; want all three promos", got)
	}

	// moving a screen to another group resets its pick
	if code, _ := pick(sid, promo); code != 200 {
		t.Fatalf("pick before move: status %d", code)
	}
	code, out = call(t, ts, "PUT", fmt.Sprintf("/api/admin/screens/%d", sid), tok, map[string]any{
		"name": "Lobby screen", "template": "classic", "width": 1920, "height": 1080, "group_id": ogid,
		"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6, "use_group_settings": false,
	})
	if code != 200 || out["shown_section_id"] != 0.0 {
		t.Fatalf("move screen: status %d, body %v; want shown_section_id 0", code, out)
	}
	if got := promoNames(otherKey); len(got) != 0 {
		t.Fatalf("other group's screen shows %v; want none", got)
	}

	// a group that still has sections deletes once its screens are gone, and its sections go with it
	for _, id := range []int64{sid, osid} {
		if code, _ := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/screens/%d", id), tok, nil); code != 204 {
			t.Fatalf("delete screen %d: status %d", id, code)
		}
	}
	if code, out := call(t, ts, "DELETE", fmt.Sprintf("/api/admin/groups/%d", gid), tok, nil); code != 204 {
		t.Fatalf("delete group with sections: status %d, body %v; want 204", code, out)
	}
}

// hasPromo tells whether a content list has a promo with this name and section.
func hasPromo(list []map[string]any, name string, section float64) bool {
	for _, p := range list {
		if p["name"] == name && p["section_id"] == section {
			return true
		}
	}
	return false
}
