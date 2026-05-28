package document

import (
	"bytes"
	"encoding/json"

	"github.com/oumarexhuman/wyzauto-translation-loader/translation"
)

type LocaleLabel map[translation.Locale]string

type Brand struct {
	Code  string      `json:"code"`
	Label LocaleLabel `json:"label"`
}

type LocalizedName struct {
	Locale translation.Locale `json:"locale"`
	Data   string             `json:"data"`
}

type SpecValue struct {
	Code  string      `json:"code"`
	Label LocaleLabel `json:"label"`
}

type SpecField struct {
	Key   string
	Value SpecValue
}

type Product struct {
	UUID        string
	SKU         string
	PartNumber  string
	Brand       Brand
	ProductName []LocalizedName
	Specs       []SpecField
	Attributes  map[string]string
}

type objectField struct {
	key   string
	value json.RawMessage
}

func (p Product) MarshalJSON() ([]byte, error) {
	fields := make([]objectField, 0, 6+len(p.Specs))

	add := func(key string, value any) error {
		raw, err := json.Marshal(value)
		if err != nil {
			return err
		}
		fields = append(fields, objectField{key: key, value: raw})
		return nil
	}

	for _, f := range []struct {
		key   string
		value any
	}{
		{"uuid", p.UUID},
		{"sku", p.SKU},
		{"part_number", p.PartNumber},
		{"brand", p.Brand},
		{"productname", p.ProductName},
	} {
		if err := add(f.key, f.value); err != nil {
			return nil, err
		}
	}

	for _, spec := range p.Specs {
		if err := add(spec.Key, spec.Value); err != nil {
			return nil, err
		}
	}

	if err := add("attributes", p.Attributes); err != nil {
		return nil, err
	}

	return encodeObject(fields), nil
}

func encodeObject(fields []objectField) []byte {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, field := range fields {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(field.key)
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(field.value)
	}
	buf.WriteByte('}')
	return buf.Bytes()
}
