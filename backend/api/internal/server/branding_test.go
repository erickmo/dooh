package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestTwoGridsShowTwoSectionsOfTheGroup: the split template needs two different sections of its own group, one for
// each grid. A screen shows only those two sections' promos, and deleting one of them clears the grid's pick.
func TestTwoGridsShowTwoSectionsOfTheGroup(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Grid client", uniqEmail("grids"))
	api := makeToken(t, env.ts, tok)
	sid, key := makeScreen(t, env.ts, tok, "Grid screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	group := fmt.Sprintf("/api/admin/groups/%d", gid)

	newSection := func(name string) int64 {
		code, out := call(t, env.ts, "POST", fmt.Sprintf("/api/admin/groups/%d/sections", gid), tok, map[string]string{"name": name})
		if code != 201 {
			t.Fatalf("create section %s: status %d, body %v", name, code, out)
		}
		return int64(out["id"].(float64))
	}
	left, right, other := newSection("Product promo"), newSection("Membership invitation"), newSection("Other")
	for _, p := range []struct {
		name    string
		section int64
	}{{"Shoes", left}, {"Concert ticket", right}, {"Hat", other}} {
		if code, out := upload(t, env.ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api,
			map[string]string{"name": p.name, "price": "1000", "section_id": fmt.Sprint(p.section)}, testPNG); code != 201 {
			t.Fatalf("add %s: status %d, body %v", p.name, code, out)
		}
	}

	split := func(l, r int64) (int, map[string]any) {
		return call(t, env.ts, "PUT", group, tok, map[string]any{"template": "split", "split_left": l, "split_right": r})
	}
	for _, pair := range [][2]int64{{left, 0}, {left, left}, {left, 999999}} {
		if code, out := split(pair[0], pair[1]); code != 422 {
			t.Fatalf("split %v: status %d, body %v; want 422", pair, code, out)
		}
	}
	if code, out := split(left, right); code != 200 || out["split_left"] != float64(left) || out["split_right"] != float64(right) {
		t.Fatalf("split: status %d, body %v", code, out)
	}

	// the screen takes its group's settings, so it gets the two picks and shows only their promos
	if code, out := call(t, env.ts, "PUT", fmt.Sprintf("/api/admin/stations/%d", sid), tok, map[string]any{
		"name": "Grid screen", "template": "classic", "width": 1920, "height": 1080, "group_id": gid,
		"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6, "use_group_settings": true,
	}); code != 200 || out["template"] != "split" {
		t.Fatalf("screen takes group settings: status %d, body %v", code, out)
	}
	_, _, cfg := getRaw(t, env.ts, "/station/"+key+"/config")
	if !strings.Contains(string(cfg), fmt.Sprintf(`"split":[%d,%d]`, left, right)) {
		t.Fatalf("config %s does not carry the split sections", cfg)
	}
	_, _, promos := getRaw(t, env.ts, "/station/"+key+"/promos")
	var reply struct {
		Promos []struct {
			Name string `json:"name"`
		} `json:"promos"`
	}
	if err := json.Unmarshal(promos, &reply); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range reply.Promos {
		names = append(names, p.Name)
	}
	if fmt.Sprint(names) != "[Shoes Concert ticket]" {
		t.Fatalf("split screen shows %v; want Shoes and Concert ticket only", names)
	}

	// deleting the left section clears that pick
	if code, _ := call(t, env.ts, "DELETE", fmt.Sprintf("/api/admin/sections/%d", left), tok, nil); code != 204 {
		t.Fatalf("delete section: status %d", code)
	}
	if _, out := call(t, env.ts, "GET", group, tok, nil); out["split_left"] != 0.0 || out["split_right"] != float64(right) {
		t.Fatalf("after delete: split_left %v, split_right %v; want 0 and %d", out["split_left"], out["split_right"], right)
	}
}

// TestSectionLooksPickOneSectionForEachGrid: a three-section look needs three different sections of its group. A
// screen shows only those three, and switching to a two-section look shows only its first two picks.
func TestSectionLooksPickOneSectionForEachGrid(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Three client", uniqEmail("three"))
	api := makeToken(t, env.ts, tok)
	sid, key := makeScreen(t, env.ts, tok, "Three screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	group := fmt.Sprintf("/api/admin/groups/%d", gid)

	newSection := func(name string) int64 {
		code, out := call(t, env.ts, "POST", fmt.Sprintf("/api/admin/groups/%d/sections", gid), tok, map[string]string{"name": name})
		if code != 201 {
			t.Fatalf("create section %s: status %d, body %v", name, code, out)
		}
		return int64(out["id"].(float64))
	}
	a, b, c, d := newSection("A"), newSection("B"), newSection("C"), newSection("D")
	for _, p := range []struct {
		name    string
		section int64
	}{{"One", a}, {"Two", b}, {"Three", c}, {"Four", d}} {
		if code, out := upload(t, env.ts, "POST", fmt.Sprintf("/api/v1/groups/%d/contents", gid), api,
			map[string]string{"name": p.name, "price": "1000", "section_id": fmt.Sprint(p.section)}, testPNG); code != 201 {
			t.Fatalf("add %s: status %d, body %v", p.name, code, out)
		}
	}

	// picks are the grids in order: left (or top), right (or bottom), third
	pick := func(template string, picks ...int64) (int, map[string]any) {
		body := map[string]any{"template": template}
		for i, id := range picks {
			body[[]string{"split_left", "split_right", "split_third"}[i]] = id
		}
		return call(t, env.ts, "PUT", group, tok, body)
	}
	if code, out := pick("three-big-left", a, b); code != 422 {
		t.Fatalf("two picks for a three-section look: status %d, body %v; want 422", code, out)
	}
	if code, out := pick("three-big-left", a, a, b); code != 422 {
		t.Fatalf("a section twice: status %d, body %v; want 422", code, out)
	}
	if code, out := pick("three-big-left", a, b, c); code != 200 || out["split_third"] != float64(c) {
		t.Fatalf("three picks: status %d, body %v", code, out)
	}

	// the screen takes its group's settings, so it gets the three picks and shows only their promos
	if code, out := call(t, env.ts, "PUT", fmt.Sprintf("/api/admin/stations/%d", sid), tok, map[string]any{
		"name": "Three screen", "template": "classic", "width": 1920, "height": 1080, "group_id": gid,
		"slide_seconds": 5, "refresh_seconds": 300, "items_per_page": 6, "use_group_settings": true,
	}); code != 200 || out["template"] != "three-big-left" {
		t.Fatalf("screen takes group settings: status %d, body %v", code, out)
	}
	_, _, cfg := getRaw(t, env.ts, "/station/"+key+"/config")
	if !strings.Contains(string(cfg), fmt.Sprintf(`"split":[%d,%d,%d]`, a, b, c)) {
		t.Fatalf("config %s does not carry the three sections", cfg)
	}
	if got := screenPromoNames(t, env.ts, key); got != "[One Two Three]" {
		t.Fatalf("three-section screen shows %s; want One, Two and Three only", got)
	}

	// a two-section look uses only its first two picks
	if code, out := pick("split", a, b); code != 200 {
		t.Fatalf("switch to two grids: status %d, body %v", code, out)
	}
	_, _, cfg = getRaw(t, env.ts, "/station/"+key+"/config")
	if !strings.Contains(string(cfg), fmt.Sprintf(`"split":[%d,%d]`, a, b)) {
		t.Fatalf("config %s after switching does not carry two sections", cfg)
	}
	if got := screenPromoNames(t, env.ts, key); got != "[One Two]" {
		t.Fatalf("two-grid screen shows %s; want One and Two only", got)
	}
}

// screenPromoNames returns the names of the promos a screen gets, in order, as fmt prints them.
func screenPromoNames(t *testing.T, ts *httptest.Server, key string) string {
	t.Helper()
	_, _, promos := getRaw(t, ts, "/station/"+key+"/promos")
	var reply struct {
		Promos []struct {
			Name string `json:"name"`
		} `json:"promos"`
	}
	if err := json.Unmarshal(promos, &reply); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range reply.Promos {
		names = append(names, p.Name)
	}
	return fmt.Sprint(names)
}

// TestGroupBrandingReachesTheScreen: footer news, a color and the logo reach the group's screens. A bad color or
// too much news is refused, and an empty color gives the template's own colors back.
func TestGroupBrandingReachesTheScreen(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Brand client", uniqEmail("brand"))
	sid, key := makeScreen(t, env.ts, tok, "Brand screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	group := fmt.Sprintf("/api/admin/groups/%d", gid)

	if code, out := call(t, env.ts, "PUT", group, tok, map[string]string{"color": "pink"}); code != 422 {
		t.Fatalf("unknown color: status %d, body %v; want 422", code, out)
	}
	if code, out := call(t, env.ts, "PUT", group, tok, map[string]string{"news": strings.Repeat("a", 1001)}); code != 422 {
		t.Fatalf("news of 1001 characters: status %d, body %v; want 422", code, out)
	}
	code, out := call(t, env.ts, "PUT", group, tok, map[string]string{"news": "Store opens at 9\n\n  Free coffee on Monday  \n", "color": "#b91c1c"})
	if code != 200 || out["color"] != "#b91c1c" || out["news"] == "" {
		t.Fatalf("save branding: status %d, body %v", code, out)
	}
	cfg := func() string {
		_, _, body := getRaw(t, env.ts, "/station/"+key+"/config")
		return string(body)
	}
	if c := cfg(); !strings.Contains(c, `"news":["Store opens at 9","Free coffee on Monday"]`) || !strings.Contains(c, `"accent":"#b91c1c"`) || !strings.Contains(c, `"logo":""`) {
		t.Fatalf("config = %s; want the news lines, the red accent and no logo", c)
	}
	if code, _ := call(t, env.ts, "PUT", group, tok, map[string]string{"color": ""}); code != 200 {
		t.Fatalf("clear color: status %d", code)
	}
	if c := cfg(); !strings.Contains(c, `"accent":""`) {
		t.Fatalf("config after clearing the color = %s; want an empty accent", c)
	}
}

// TestGroupLogoIsSavedShownAndRemoved: a logo is kept in the Space, the screen gets it through its own address, a
// new logo replaces the old object, and removing the group removes the logo object.
func TestGroupLogoIsSavedShownAndRemoved(t *testing.T) {
	env := newTestServer(t, true)
	ctx := context.Background()
	email := uniqEmail("logo")
	tok, clientID := clientToken(t, env, "Logo client", email)
	sid, key := makeScreen(t, env.ts, tok, "Logo screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	logoPath := fmt.Sprintf("/api/admin/groups/%d/logo", gid)

	if code, out := upload(t, env.ts, "PUT", logoPath, tok, map[string]string{}, nil); code != 400 {
		t.Fatalf("logo without a file: status %d, body %v; want 400", code, out)
	}
	if code, out := upload(t, env.ts, "PUT", logoPath, tok, map[string]string{}, testPNG); code != 200 || out["logo"] != true {
		t.Fatalf("save logo: status %d, body %v", code, out)
	}
	g, err := env.st.GetGroup(ctx, clientID, gid)
	if err != nil {
		t.Fatal(err)
	}
	first := g.LogoKey
	if !strings.HasPrefix(first, fmt.Sprintf("dooh/%d/%d/", clientID, gid)) || !env.objs.has(first) {
		t.Fatalf("logo key %q is not kept in the Space", first)
	}
	if _, _, cfg := getRaw(t, env.ts, "/station/"+key+"/config"); !strings.Contains(string(cfg), fmt.Sprintf(`"logo":"/station/%s/logo?v=`, key)) {
		t.Fatalf("config %s does not point at the logo", cfg)
	}
	if code, _ := getNoRedirect(t, env.ts, "/station/"+key+"/logo"); code != 302 {
		t.Fatalf("screen logo: status %d, want 302 to the signed link", code)
	}

	// a new logo replaces the old object
	if code, out := upload(t, env.ts, "PUT", logoPath, tok, map[string]string{}, testWEBP); code != 200 {
		t.Fatalf("replace logo: status %d, body %v", code, out)
	}
	g, _ = env.st.GetGroup(ctx, clientID, gid)
	if g.LogoKey == first || env.objs.has(first) || !env.objs.has(g.LogoKey) {
		t.Fatalf("after replace: old %q still there, or new %q missing", first, g.LogoKey)
	}

	// removing the logo: screens show none, and the object goes
	if code, out := call(t, env.ts, "DELETE", logoPath, tok, nil); code != 200 || out["logo"] != false {
		t.Fatalf("remove logo: status %d, body %v", code, out)
	}
	if code, _ := getNoRedirect(t, env.ts, "/station/"+key+"/logo"); code != 404 {
		t.Fatalf("screen logo after removal: status %d, want 404", code)
	}
	if env.objs.has(g.LogoKey) {
		t.Fatal("removed logo object is still in the Space")
	}

	// a group deleted with a logo takes the logo object with it
	code, out := call(t, env.ts, "POST", "/api/admin/groups", tok, map[string]string{"name": "Spare group"})
	if code != 201 {
		t.Fatalf("create group: status %d, body %v", code, out)
	}
	spare := int64(out["id"].(float64))
	if code, out := upload(t, env.ts, "PUT", fmt.Sprintf("/api/admin/groups/%d/logo", spare), tok, map[string]string{}, testPNG); code != 200 {
		t.Fatalf("logo for spare group: status %d, body %v", code, out)
	}
	sg, _ := env.st.GetGroup(ctx, clientID, spare)
	if code, _ := call(t, env.ts, "DELETE", fmt.Sprintf("/api/admin/groups/%d", spare), tok, nil); code != 204 {
		t.Fatalf("delete spare group: status %d", code)
	}
	if env.objs.has(sg.LogoKey) {
		t.Fatal("logo object of a deleted group is still in the Space")
	}
}

// TestGroupLookReachesTheScreen: the background, footer text color and logo side reach the screen. A bad color or
// logo side is refused, and the colors are saved in lower case.
func TestGroupLookReachesTheScreen(t *testing.T) {
	env := newTestServer(t, true)
	tok, _ := clientToken(t, env, "Look client", uniqEmail("look"))
	sid, key := makeScreen(t, env.ts, tok, "Look screen")
	gid := groupOfScreen(t, env.ts, tok, sid)
	group := fmt.Sprintf("/api/admin/groups/%d", gid)

	for _, body := range []map[string]string{{"background_color": "blue"}, {"footer_text_color": "#12345"}, {"logo_side": "top"}} {
		if code, out := call(t, env.ts, "PUT", group, tok, body); code != 422 {
			t.Fatalf("%v: status %d, body %v; want 422", body, code, out)
		}
	}
	code, out := call(t, env.ts, "PUT", group, tok, map[string]string{"background_color": "#EEF0F3", "footer_text_color": "#FFFFFF", "logo_side": "right"})
	if code != 200 || out["background_color"] != "#eef0f3" || out["footer_text_color"] != "#ffffff" || out["logo_side"] != "right" {
		t.Fatalf("save look: status %d, body %v", code, out)
	}
	_, _, body := getRaw(t, env.ts, "/station/"+key+"/config")
	if c := string(body); !strings.Contains(c, `"background":"#eef0f3"`) || !strings.Contains(c, `"footer_text":"#ffffff"`) || !strings.Contains(c, `"logo_side":"right"`) {
		t.Fatalf("config = %s; want the background, footer text and right logo side", c)
	}
}
