package source

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// fakeERP answers the calls ERPNext would answer for two active rules and one expired rule.
func fakeERP(t *testing.T) *httptest.Server {
	t.Helper()
	write := func(w http.ResponseWriter, v any) { json.NewEncoder(w).Encode(v) }
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token key1:secret1" {
			http.Error(w, "no auth", http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/api/resource/Pricing Rule":
			write(w, map[string]any{"data": []map[string]any{
				{"name": "R1", "title": "Weekend 15", "valid_from": "2026-12-01", "valid_upto": nil, "rate_or_discount": "Discount Percentage", "discount_percentage": 15},
				{"name": "R2", "title": "Cash off 5000", "valid_from": "2026-12-01", "valid_upto": "2026-12-31", "rate_or_discount": "Discount Amount", "discount_amount": 5000},
				{"name": "OLD", "title": "Expired", "valid_from": "2026-01-01", "valid_upto": "2026-01-31", "rate_or_discount": "Rate", "rate": 1},
			}})
		case "/api/resource/Pricing Rule/R1":
			write(w, map[string]any{"data": map[string]any{"items": []map[string]any{{"item_code": "A"}, {"item_code": "NOPRICE"}}}})
		case "/api/resource/Pricing Rule/R2":
			write(w, map[string]any{"data": map[string]any{"items": []map[string]any{{"item_code": "A"}, {"item_code": "B"}}}})
		case "/api/resource/Pricing Rule/OLD":
			t.Error("expired rule must not be read")
			http.Error(w, "should not be asked", http.StatusTeapot)
		case "/api/resource/Item":
			write(w, map[string]any{"data": []map[string]any{
				{"name": "A", "item_name": "Item A", "image": "/files/a.svg"},
				{"name": "B", "item_name": "", "image": ""},
			}})
		case "/api/resource/Item Price":
			write(w, map[string]any{"data": []map[string]any{
				{"item_code": "A", "price_list_rate": 100000, "currency": "IDR"},
				{"item_code": "B", "price_list_rate": 30000, "currency": "IDR"},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestPromosFromRules(t *testing.T) {
	srv := fakeERP(t)
	defer srv.Close()

	e := NewERPNext(Config{BaseURL: srv.URL, APIKey: "key1", APISecret: "secret1"})
	e.now = func() time.Time { return time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC) }

	promos, err := e.Promos(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(promos) != 3 {
		t.Fatalf("got %d promos, want 3 (NOPRICE and the expired rule are skipped): %+v", len(promos), promos)
	}

	// R1 on A: 15% off 100000
	p := promos[0]
	if p.Name != "Item A" || p.Price != 85000 || p.OldPrice != 100000 || p.DiscountPercent != 15 {
		t.Errorf("R1/A wrong: %+v", p)
	}
	if p.PromoTitle != "Weekend 15" || p.PromoStart == nil || *p.PromoStart != "2026-12-01" || p.PromoEnd != nil {
		t.Errorf("R1/A dates or title wrong: %+v", p)
	}
	if p.SourceImage != srv.URL+"/files/a.svg" {
		t.Errorf("picture address = %q", p.SourceImage)
	}

	// R2 on A: 5000 off; R2 on B: 5000 off 30000, name falls back to the code
	if promos[1].Price != 95000 {
		t.Errorf("R2/A price = %v, want 95000", promos[1].Price)
	}
	if promos[2].Name != "B" || promos[2].Price != 25000 || promos[2].SourceImage != "" {
		t.Errorf("R2/B wrong: %+v", promos[2])
	}
	if promos[0].ID == promos[1].ID {
		t.Error("two promos share an id")
	}
}

func TestPicture(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		io.WriteString(w, "<svg/>")
	}))
	defer srv.Close()

	e := NewERPNext(Config{BaseURL: srv.URL})
	rc, ctype, err := e.Picture(context.Background(), srv.URL+"/files/a.svg")
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	body, _ := io.ReadAll(rc)
	if string(body) != "<svg/>" || ctype != "image/svg+xml" {
		t.Errorf("got %q (%s)", body, ctype)
	}
}
