// Package source turns data from an outside system into the common promo format.
package source

import (
	"context"
	"fmt"
	"io"
)

// Promo is the common format every data source must produce.
type Promo struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Picture         string  `json:"picture"` // set by the server, a path on the master
	Price           float64 `json:"price"`
	OldPrice        float64 `json:"old_price"`
	Currency        string  `json:"currency"`
	PromoTitle      string  `json:"promo_title"`
	PromoStart      *string `json:"promo_start"`
	PromoEnd        *string `json:"promo_end"`
	DiscountPercent float64 `json:"discount_percent"`
	SourceImage     string  `json:"-"` // address at the source, never sent to screens
}

// Config is what a connection needs to reach its source.
type Config struct {
	BaseURL   string
	APIKey    string
	APISecret string
	PriceList string
	Company   string
}

type Connector interface {
	Promos(ctx context.Context) ([]Promo, error)
	Picture(ctx context.Context, src string) (io.ReadCloser, string, error)
}

// New picks the connector for a connection type. Add new types here.
func New(kind string, cfg Config) (Connector, error) {
	switch kind {
	case "erpnext":
		return NewERPNext(cfg), nil
	}
	return nil, fmt.Errorf("unknown connection type %q", kind)
}
