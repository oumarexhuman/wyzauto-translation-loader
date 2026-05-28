package document_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/oumarexhuman/wyzauto-translation-loader/catalog"
	"github.com/oumarexhuman/wyzauto-translation-loader/document"
	"github.com/oumarexhuman/wyzauto-translation-loader/translation"
)

type fakeRepo struct {
	product catalog.Product
	specs   []catalog.Specification
}

func (f fakeRepo) Load(context.Context, string) (catalog.Product, []catalog.Specification, error) {
	return f.product, f.specs, nil
}

type fakeLoader struct {
	set *translation.Set
}

func (f fakeLoader) Load(context.Context, []translation.EntityRef, []translation.Locale) (*translation.Set, error) {
	return f.set, nil
}

func sampleRepo() fakeRepo {
	return fakeRepo{
		product: catalog.Product{
			ID:         "11111111-1111-1111-1111-111111111111",
			SKU:        "BP-OIL-5W30-1L",
			PartNumber: "5W30-1L",
			Brand:      "bosch",
		},
		specs: []catalog.Specification{
			{ID: "s1", Value: "5w30", Attribute: catalog.Attribute{ID: "a1", Code: "oil_grade"}},
			{ID: "s2", Value: "petrol", Attribute: catalog.Attribute{ID: "a2", Code: "engine_type"}},
		},
	}
}

func sampleTranslations() *translation.Set {
	set := translation.NewSet()
	brand := translation.EntityRef{Type: translation.EntityBrand, ID: "bosch"}
	product := translation.EntityRef{Type: translation.EntityProduct, ID: "11111111-1111-1111-1111-111111111111"}
	oilGrade := translation.EntityRef{Type: translation.EntitySpecification, ID: "s1"}

	set.Add(translation.Translation{Ref: brand, Locale: translation.LocaleEN, Field: translation.FieldLabel, Value: "Bosch"})
	set.Add(translation.Translation{Ref: brand, Locale: translation.LocaleTH, Field: translation.FieldLabel, Value: "บอช"})
	set.Add(translation.Translation{Ref: product, Locale: translation.LocaleEN, Field: translation.FieldProductName, Value: "5W-30 Engine Oil 1L"})
	set.Add(translation.Translation{Ref: product, Locale: translation.LocaleTH, Field: translation.FieldProductName, Value: "น้ำมันเครื่อง 5W-30 1 ลิตร"})
	set.Add(translation.Translation{Ref: oilGrade, Locale: translation.LocaleEN, Field: translation.FieldValueLabel, Value: "5W-30"})
	set.Add(translation.Translation{Ref: oilGrade, Locale: translation.LocaleTH, Field: translation.FieldValueLabel, Value: "5W-30"})
	return set
}

func TestBuildProducesTargetDocumentShape(t *testing.T) {
	builder := document.NewBuilder(sampleRepo(), fakeLoader{set: sampleTranslations()},
		[]translation.Locale{translation.LocaleEN, translation.LocaleTH})

	doc, err := builder.Build(context.Background(), "11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	got := marshalToMap(t, doc)

	want := map[string]any{
		"uuid":        "11111111-1111-1111-1111-111111111111",
		"sku":         "BP-OIL-5W30-1L",
		"part_number": "5W30-1L",
		"brand": map[string]any{
			"code":  "bosch",
			"label": map[string]any{"en": "Bosch", "th": "บอช"},
		},
		"productname": []any{
			map[string]any{"locale": "en", "data": "5W-30 Engine Oil 1L"},
			map[string]any{"locale": "th", "data": "น้ำมันเครื่อง 5W-30 1 ลิตร"},
		},
		"oil_grade": map[string]any{
			"code":  "5w30",
			"label": map[string]any{"en": "5W-30", "th": "5W-30"},
		},
		"attributes": map[string]any{
			"oil_grade":   "5w30",
			"engine_type": "petrol",
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("document mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestBuildFallsBackWhenTranslationsMissing(t *testing.T) {
	set := translation.NewSet()
	set.Add(translation.Translation{
		Ref:    translation.EntityRef{Type: translation.EntityProduct, ID: "11111111-1111-1111-1111-111111111111"},
		Locale: translation.LocaleEN,
		Field:  translation.FieldProductName,
		Value:  "Only English Name",
	})

	builder := document.NewBuilder(sampleRepo(), fakeLoader{set: set},
		[]translation.Locale{translation.LocaleEN, translation.LocaleTH})

	doc, err := builder.Build(context.Background(), "11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	if doc.ProductName[1].Data != "Only English Name" {
		t.Errorf("expected Thai name to fall back to English, got %q", doc.ProductName[1].Data)
	}
	if doc.Brand.Label[translation.LocaleTH] != "" {
		t.Errorf("expected empty brand label when no translation exists, got %q", doc.Brand.Label[translation.LocaleTH])
	}
	if len(doc.Specs) != 0 {
		t.Errorf("expected no expanded specs when value labels are missing, got %d", len(doc.Specs))
	}
}

func TestBuildSupportsKoreanLocale(t *testing.T) {
	set := sampleTranslations()
	brand := translation.EntityRef{Type: translation.EntityBrand, ID: "bosch"}
	product := translation.EntityRef{Type: translation.EntityProduct, ID: "11111111-1111-1111-1111-111111111111"}
	set.Add(translation.Translation{Ref: brand, Locale: translation.LocaleKO, Field: translation.FieldLabel, Value: "보쉬"})
	set.Add(translation.Translation{Ref: product, Locale: translation.LocaleKO, Field: translation.FieldProductName, Value: "5W-30 엔진 오일 1L"})

	builder := document.NewBuilder(sampleRepo(), fakeLoader{set: set},
		[]translation.Locale{translation.LocaleEN, translation.LocaleTH, translation.LocaleKO})

	doc, err := builder.Build(context.Background(), "11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	if doc.Brand.Label[translation.LocaleKO] != "보쉬" {
		t.Errorf("korean brand label = %q, want %q", doc.Brand.Label[translation.LocaleKO], "보쉬")
	}
	if len(doc.ProductName) != 3 || doc.ProductName[2].Locale != translation.LocaleKO {
		t.Fatalf("expected three localized names ending in ko, got %+v", doc.ProductName)
	}
	if doc.ProductName[2].Data != "5W-30 엔진 오일 1L" {
		t.Errorf("korean product name = %q", doc.ProductName[2].Data)
	}
}

func TestBuildExcludesUnrequestedLocales(t *testing.T) {
	builder := document.NewBuilder(sampleRepo(), fakeLoader{set: sampleTranslations()},
		[]translation.Locale{translation.LocaleEN, translation.LocaleTH})

	doc, err := builder.Build(context.Background(), "11111111-1111-1111-1111-111111111111")
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	if _, present := doc.Brand.Label[translation.LocaleKO]; present {
		t.Error("ko must not appear when only en and th are requested")
	}
}

func marshalToMap(t *testing.T, doc document.Product) map[string]any {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return out
}
