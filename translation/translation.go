package translation

import (
	"context"
	"time"
)

type Locale string

const (
	LocaleEN Locale = "en"
	LocaleTH Locale = "th"
	LocaleKO Locale = "ko"
)

type EntityType string

const (
	EntityProduct       EntityType = "product"
	EntityAttribute     EntityType = "attribute"
	EntitySpecification EntityType = "product_specification"
	EntityBrand         EntityType = "brand"
)

const (
	FieldProductName = "productname"
	FieldDescription = "description"
	FieldRemark      = "remark"
	FieldLabel       = "label"
	FieldValueLabel  = "value_label"
)

type EntityRef struct {
	Type EntityType
	ID   string
}

func (r EntityRef) Key() string {
	return string(r.Type) + ":" + r.ID
}

type Translation struct {
	Ref       EntityRef
	Locale    Locale
	Field     string
	Value     string
	UpdatedAt time.Time
}

type Loader interface {
	Load(ctx context.Context, refs []EntityRef, locales []Locale) (*Set, error)
}

type TranslationLoader = Loader

type localeValues map[Locale]string

type Set struct {
	fields map[string]map[string]localeValues
}

func NewSet() *Set {
	return &Set{fields: make(map[string]map[string]localeValues)}
}

func (s *Set) Add(t Translation) {
	key := t.Ref.Key()
	byField, ok := s.fields[key]
	if !ok {
		byField = make(map[string]localeValues)
		s.fields[key] = byField
	}
	values, ok := byField[t.Field]
	if !ok {
		values = make(localeValues)
		byField[t.Field] = values
	}
	values[t.Locale] = t.Value
}

func (s *Set) Resolve(ref EntityRef, field string, locale Locale) string {
	values := s.valuesFor(ref, field)
	if v, ok := values[locale]; ok {
		return v
	}
	if v, ok := values[LocaleEN]; ok {
		return v
	}
	return ""
}

func (s *Set) LocaleMap(ref EntityRef, field string, locales []Locale) map[Locale]string {
	out := make(map[Locale]string, len(locales))
	for _, locale := range locales {
		out[locale] = s.Resolve(ref, field, locale)
	}
	return out
}

func (s *Set) Has(ref EntityRef, field string) bool {
	return len(s.valuesFor(ref, field)) > 0
}

func (s *Set) valuesFor(ref EntityRef, field string) localeValues {
	byField, ok := s.fields[ref.Key()]
	if !ok {
		return nil
	}
	return byField[field]
}

func (s *Set) For(ref EntityRef) []Translation {
	byField, ok := s.fields[ref.Key()]
	if !ok {
		return nil
	}
	var out []Translation
	for field, values := range byField {
		for locale, value := range values {
			out = append(out, Translation{
				Ref:    ref,
				Field:  field,
				Locale: locale,
				Value:  value,
			})
		}
	}
	return out
}
