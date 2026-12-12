package promocache

import (
	"context"
	"sync"
	"time"

	"promodisplay/internal/source"
)

// Cache keeps one promo list per data connection, so many screens share one trip to the source.
type Cache struct {
	ttl     time.Duration
	mu      sync.Mutex
	entries map[int64]*entry
}

type entry struct {
	mu     sync.Mutex
	promos []source.Promo
	at     time.Time
	loaded bool
}

func New(ttl time.Duration) *Cache {
	return &Cache{ttl: ttl, entries: map[int64]*entry{}}
}

// Get returns the saved list while it is fresh. Otherwise it loads a new one.
// If loading fails, the last good list is returned, so screens keep showing promos.
func (c *Cache) Get(ctx context.Context, id int64, load func(context.Context) ([]source.Promo, error)) ([]source.Promo, time.Time, error) {
	c.mu.Lock()
	e, ok := c.entries[id]
	if !ok {
		e = &entry{}
		c.entries[id] = e
	}
	c.mu.Unlock()

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.loaded && time.Since(e.at) < c.ttl {
		return e.promos, e.at, nil
	}
	promos, err := load(ctx)
	if err != nil {
		if e.loaded {
			return e.promos, e.at, nil
		}
		return nil, time.Time{}, err
	}
	e.promos, e.at, e.loaded = promos, time.Now(), true
	return promos, e.at, nil
}

// Forget drops the saved list, for example after the connection settings change.
func (c *Cache) Forget(id int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, id)
}
