package translation

import (
	"sync"
	"time"
)

type cacheEntry struct {
	translations []Translation
	locales      map[Locale]struct{}
	storedAt     time.Time
}

type Cache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	ttl     time.Duration
	now     func() time.Time
}

func NewCache(ttl time.Duration) *Cache {
	return &Cache{
		entries: make(map[string]cacheEntry),
		ttl:     ttl,
		now:     time.Now,
	}
}

func (c *Cache) Get(ref EntityRef, locales []Locale) ([]Translation, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.entries[ref.Key()]
	if !ok {
		return nil, false
	}
	if c.now().Sub(entry.storedAt) > c.ttl {
		return nil, false
	}
	for _, locale := range locales {
		if _, ok := entry.locales[locale]; !ok {
			return nil, false
		}
	}
	return entry.translations, true
}

func (c *Cache) Put(ref EntityRef, locales []Locale, translations []Translation) {
	covered := make(map[Locale]struct{}, len(locales))
	for _, locale := range locales {
		covered[locale] = struct{}{}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[ref.Key()] = cacheEntry{
		translations: translations,
		locales:      covered,
		storedAt:     c.now(),
	}
}

func (c *Cache) Invalidate(ref EntityRef) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, ref.Key())
}
