package translation

import "context"

type Invalidator interface {
	Invalidate(ref EntityRef)
}

type CachedLoader struct {
	loader Loader
	cache  *Cache
}

func NewCachedLoader(loader Loader, cache *Cache) *CachedLoader {
	return &CachedLoader{loader: loader, cache: cache}
}

func (l *CachedLoader) Load(ctx context.Context, refs []EntityRef, locales []Locale) (*Set, error) {
	set := NewSet()

	var misses []EntityRef
	for _, ref := range refs {
		cached, ok := l.cache.Get(ref, locales)
		if !ok {
			misses = append(misses, ref)
			continue
		}
		for _, t := range cached {
			set.Add(t)
		}
	}

	if len(misses) == 0 {
		return set, nil
	}

	loaded, err := l.loader.Load(ctx, misses, locales)
	if err != nil {
		return nil, err
	}

	for _, ref := range misses {
		translations := loaded.For(ref)
		l.cache.Put(ref, locales, translations)
		for _, t := range translations {
			set.Add(t)
		}
	}

	return set, nil
}

func (l *CachedLoader) Invalidate(ref EntityRef) {
	l.cache.Invalidate(ref)
}
