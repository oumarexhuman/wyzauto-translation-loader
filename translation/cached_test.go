package translation

import (
	"context"
	"testing"
	"time"
)

type recordingLoader struct {
	calls   [][]EntityRef
	backing *Set
}

func (r *recordingLoader) Load(_ context.Context, refs []EntityRef, _ []Locale) (*Set, error) {
	r.calls = append(r.calls, append([]EntityRef(nil), refs...))
	return r.backing, nil
}

func newBackingSet() *Set {
	set := NewSet()
	set.Add(Translation{Ref: EntityRef{Type: EntityProduct, ID: "a"}, Locale: LocaleEN, Field: FieldProductName, Value: "Oil A"})
	set.Add(Translation{Ref: EntityRef{Type: EntityProduct, ID: "b"}, Locale: LocaleEN, Field: FieldProductName, Value: "Oil B"})
	return set
}

func TestCachedLoaderServesRepeatRequestsFromCache(t *testing.T) {
	rec := &recordingLoader{backing: newBackingSet()}
	cached := NewCachedLoader(rec, NewCache(time.Minute))
	ref := EntityRef{Type: EntityProduct, ID: "a"}

	for i := 0; i < 3; i++ {
		if _, err := cached.Load(context.Background(), []EntityRef{ref}, []Locale{LocaleEN}); err != nil {
			t.Fatalf("load %d: %v", i, err)
		}
	}

	if len(rec.calls) != 1 {
		t.Fatalf("underlying loader called %d times, want 1", len(rec.calls))
	}
}

func TestCachedLoaderOnlyFetchesMisses(t *testing.T) {
	rec := &recordingLoader{backing: newBackingSet()}
	cached := NewCachedLoader(rec, NewCache(time.Minute))
	a := EntityRef{Type: EntityProduct, ID: "a"}
	b := EntityRef{Type: EntityProduct, ID: "b"}
	locales := []Locale{LocaleEN}

	if _, err := cached.Load(context.Background(), []EntityRef{a}, locales); err != nil {
		t.Fatal(err)
	}
	if _, err := cached.Load(context.Background(), []EntityRef{a, b}, locales); err != nil {
		t.Fatal(err)
	}

	if len(rec.calls) != 2 {
		t.Fatalf("expected 2 underlying calls, got %d", len(rec.calls))
	}
	if got := rec.calls[1]; len(got) != 1 || got[0] != b {
		t.Fatalf("second call should fetch only the miss %v, got %v", b, got)
	}
}

func TestCachedLoaderRefetchesAfterInvalidation(t *testing.T) {
	rec := &recordingLoader{backing: newBackingSet()}
	cached := NewCachedLoader(rec, NewCache(time.Minute))
	ref := EntityRef{Type: EntityProduct, ID: "a"}
	locales := []Locale{LocaleEN}

	if _, err := cached.Load(context.Background(), []EntityRef{ref}, locales); err != nil {
		t.Fatal(err)
	}
	cached.Invalidate(ref)
	if _, err := cached.Load(context.Background(), []EntityRef{ref}, locales); err != nil {
		t.Fatal(err)
	}

	if len(rec.calls) != 2 {
		t.Fatalf("expected refetch after invalidation (2 calls), got %d", len(rec.calls))
	}
}
