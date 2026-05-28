package translation

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestCacheExpiresAfterTTL(t *testing.T) {
	cache := NewCache(time.Minute)
	clock := time.Unix(0, 0)
	cache.now = func() time.Time { return clock }

	ref := EntityRef{Type: EntityProduct, ID: "p1"}
	cache.Put(ref, []Locale{LocaleEN}, []Translation{{Ref: ref, Locale: LocaleEN, Field: FieldProductName, Value: "Oil"}})

	if _, ok := cache.Get(ref, []Locale{LocaleEN}); !ok {
		t.Fatal("expected hit immediately after put")
	}

	clock = clock.Add(2 * time.Minute)

	if _, ok := cache.Get(ref, []Locale{LocaleEN}); ok {
		t.Fatal("expected miss after ttl expiry")
	}
}

func TestCacheMissWhenLocaleNotCovered(t *testing.T) {
	cache := NewCache(time.Minute)
	ref := EntityRef{Type: EntityProduct, ID: "p1"}
	cache.Put(ref, []Locale{LocaleEN}, nil)

	if _, ok := cache.Get(ref, []Locale{LocaleEN, LocaleTH}); ok {
		t.Fatal("expected miss when a requested locale is not cached")
	}
}

func TestCacheInvalidationIsEntityScoped(t *testing.T) {
	cache := NewCache(time.Minute)
	kept := EntityRef{Type: EntityProduct, ID: "kept"}
	dropped := EntityRef{Type: EntityProduct, ID: "dropped"}

	cache.Put(kept, []Locale{LocaleEN}, nil)
	cache.Put(dropped, []Locale{LocaleEN}, nil)

	cache.Invalidate(dropped)

	if _, ok := cache.Get(dropped, []Locale{LocaleEN}); ok {
		t.Error("invalidated entity should miss")
	}
	if _, ok := cache.Get(kept, []Locale{LocaleEN}); !ok {
		t.Error("other entities must remain cached after a scoped invalidation")
	}
}

func TestCacheIsSafeForConcurrentUse(t *testing.T) {
	cache := NewCache(time.Minute)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ref := EntityRef{Type: EntityProduct, ID: fmt.Sprint(n % 8)}
			cache.Put(ref, []Locale{LocaleEN}, nil)
			cache.Get(ref, []Locale{LocaleEN})
			cache.Invalidate(ref)
		}(i)
	}

	wg.Wait()
}
