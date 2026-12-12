package source

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	maxRules      = 50   // shortcut: one request per rule to read its items. Upgrade to one batch query if the server allows it.
	ruleScanLimit = 200  // rules read before the date check
	itemLimit     = 1000 // rows asked for in the item and price lists
)

// ERPNext reads promos from Pricing Rules. Each rule applies to items it lists.
type ERPNext struct {
	cfg  Config
	http *http.Client
	now  func() time.Time
}

func NewERPNext(cfg Config) *ERPNext {
	if cfg.PriceList == "" {
		cfg.PriceList = "Standard Selling"
	}
	return &ERPNext{cfg: cfg, http: &http.Client{Timeout: 20 * time.Second}, now: time.Now}
}

type envelope[T any] struct {
	Data T `json:"data"`
}

type rule struct {
	Name           string  `json:"name"`
	Title          string  `json:"title"`
	ValidFrom      *string `json:"valid_from"`
	ValidUpto      *string `json:"valid_upto"`
	RateOrDiscount string  `json:"rate_or_discount"`
	DiscountPct    float64 `json:"discount_percentage"`
	DiscountAmount float64 `json:"discount_amount"`
	Rate           float64 `json:"rate"`
	Items          []struct {
		ItemCode string `json:"item_code"`
	} `json:"items"`
}

type itemRow struct {
	Name     string `json:"name"`
	ItemName string `json:"item_name"`
	Image    string `json:"image"`
}

type priceRow struct {
	ItemCode string  `json:"item_code"`
	Rate     float64 `json:"price_list_rate"`
	Currency string  `json:"currency"`
}

func (e *ERPNext) Promos(ctx context.Context) ([]Promo, error) {
	today := e.now().Format("2006-01-02")

	var listed envelope[[]rule]
	err := e.get(ctx, url.PathEscape("Pricing Rule"), url.Values{
		"fields":            {mustJSON([]string{"name", "title", "valid_from", "valid_upto", "rate_or_discount", "discount_percentage", "discount_amount", "rate"})},
		"filters":           {mustJSON([][]any{{"disable", "=", 0}, {"selling", "=", 1}, {"price_or_product_discount", "=", "Price"}})},
		"limit_page_length": {strconv.Itoa(ruleScanLimit)},
	}, &listed)
	if err != nil {
		return nil, err
	}

	var rules []rule
	for _, r := range listed.Data {
		if usable(r, today) {
			rules = append(rules, r)
		}
		if len(rules) == maxRules {
			break
		}
	}

	var codes []string
	seen := map[string]bool{}
	for i := range rules {
		var doc envelope[rule]
		if err := e.get(ctx, docPath("Pricing Rule", rules[i].Name), nil, &doc); err != nil {
			return nil, err
		}
		rules[i].Items = doc.Data.Items
		for _, it := range doc.Data.Items {
			if it.ItemCode != "" && !seen[it.ItemCode] {
				seen[it.ItemCode] = true
				codes = append(codes, it.ItemCode)
			}
		}
	}
	out := []Promo{}
	if len(codes) == 0 {
		return out, nil
	}

	items, err := e.items(ctx, codes)
	if err != nil {
		return nil, err
	}
	prices, err := e.prices(ctx, codes)
	if err != nil {
		return nil, err
	}

	for _, r := range rules {
		for _, it := range r.Items {
			price, ok := prices[it.ItemCode]
			if !ok {
				continue
			}
			info := items[it.ItemCode]
			name := info.ItemName
			if name == "" {
				name = it.ItemCode
			}
			now := promoPrice(r, price.Rate)
			out = append(out, Promo{
				ID:              promoID(r.Name, it.ItemCode),
				Name:            name,
				Price:           round2(now),
				OldPrice:        round2(price.Rate),
				Currency:        price.Currency,
				PromoTitle:      r.Title,
				PromoStart:      r.ValidFrom,
				PromoEnd:        r.ValidUpto,
				DiscountPercent: discountPct(price.Rate, now),
				SourceImage:     e.absolute(info.Image),
			})
		}
	}
	return out, nil
}

// Picture fetches one image from the source. Only the connector builds source URLs, so this is not an open proxy.
func (e *ERPNext) Picture(ctx context.Context, src string) (io.ReadCloser, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return nil, "", err
	}
	e.auth(req)
	resp, err := e.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, "", fmt.Errorf("picture answered HTTP %d", resp.StatusCode)
	}
	return resp.Body, resp.Header.Get("Content-Type"), nil
}

func (e *ERPNext) items(ctx context.Context, codes []string) (map[string]itemRow, error) {
	var resp envelope[[]itemRow]
	err := e.get(ctx, url.PathEscape("Item"), url.Values{
		"fields":            {mustJSON([]string{"name", "item_name", "image"})},
		"filters":           {mustJSON([][]any{{"name", "in", codes}})},
		"limit_page_length": {strconv.Itoa(itemLimit)},
	}, &resp)
	m := map[string]itemRow{}
	for _, r := range resp.Data {
		m[r.Name] = r
	}
	return m, err
}

// prices keeps the first price row per item in the connection's price list.
func (e *ERPNext) prices(ctx context.Context, codes []string) (map[string]priceRow, error) {
	var resp envelope[[]priceRow]
	err := e.get(ctx, url.PathEscape("Item Price"), url.Values{
		"fields":            {mustJSON([]string{"item_code", "price_list_rate", "currency"})},
		"filters":           {mustJSON([][]any{{"price_list", "=", e.cfg.PriceList}, {"item_code", "in", codes}})},
		"limit_page_length": {strconv.Itoa(itemLimit)},
	}, &resp)
	m := map[string]priceRow{}
	for _, r := range resp.Data {
		if _, ok := m[r.ItemCode]; !ok {
			m[r.ItemCode] = r
		}
	}
	return m, err
}

func (e *ERPNext) get(ctx context.Context, path string, params url.Values, out any) error {
	u := strings.TrimRight(e.cfg.BaseURL, "/") + "/api/resource/" + path
	if params != nil {
		u += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	e.auth(req)
	resp, err := e.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ERPNext answered HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 20<<20)).Decode(out)
}

func (e *ERPNext) auth(req *http.Request) {
	if e.cfg.APIKey != "" && e.cfg.APISecret != "" {
		req.Header.Set("Authorization", "token "+e.cfg.APIKey+":"+e.cfg.APISecret)
	}
}

func (e *ERPNext) absolute(path string) string {
	if path == "" || strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	return strings.TrimRight(e.cfg.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")
}

func usable(r rule, today string) bool {
	switch r.RateOrDiscount {
	case "Discount Percentage", "Discount Amount", "Rate":
	default:
		return false
	}
	if r.ValidFrom != nil && *r.ValidFrom > today {
		return false
	}
	return r.ValidUpto == nil || *r.ValidUpto >= today
}

func promoPrice(r rule, base float64) float64 {
	switch r.RateOrDiscount {
	case "Discount Percentage":
		return base * (1 - r.DiscountPct/100)
	case "Discount Amount":
		return math.Max(0, base-r.DiscountAmount)
	case "Rate":
		if r.Rate > 0 {
			return r.Rate
		}
	}
	return base
}

func discountPct(old, now float64) float64 {
	if old <= 0 {
		return 0
	}
	return round2((old - now) / old * 100)
}

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// promoID is stable for one rule and item pair, and safe in a web address.
func promoID(rule, code string) string {
	h := sha1.Sum([]byte(rule + "|" + code))
	return hex.EncodeToString(h[:8])
}

func docPath(doctype, name string) string {
	return url.PathEscape(doctype) + "/" + url.PathEscape(name)
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
