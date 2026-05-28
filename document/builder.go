package document

import (
	"context"
	"fmt"

	"github.com/oumarexhuman/wyzauto-translation-loader/catalog"
	"github.com/oumarexhuman/wyzauto-translation-loader/translation"
)

type Builder struct {
	catalog catalog.Repository
	loader  translation.Loader
	locales []translation.Locale
}

func NewBuilder(repo catalog.Repository, loader translation.Loader, locales []translation.Locale) *Builder {
	return &Builder{catalog: repo, loader: loader, locales: locales}
}

func (b *Builder) Build(ctx context.Context, productID string) (Product, error) {
	product, specs, err := b.catalog.Load(ctx, productID)
	if err != nil {
		return Product{}, fmt.Errorf("document: load catalog data: %w", err)
	}

	productRef := translation.EntityRef{Type: translation.EntityProduct, ID: product.ID}
	brandRef := translation.EntityRef{Type: translation.EntityBrand, ID: product.Brand}

	refs := []translation.EntityRef{productRef, brandRef}
	for _, spec := range specs {
		refs = append(refs, specRef(spec))
	}

	set, err := b.loader.Load(ctx, refs, b.locales)
	if err != nil {
		return Product{}, fmt.Errorf("document: load translations: %w", err)
	}

	return Product{
		UUID:        product.ID,
		SKU:         product.SKU,
		PartNumber:  product.PartNumber,
		Brand:       b.brand(product, set, brandRef),
		ProductName: b.productName(set, productRef),
		Specs:       b.specFields(specs, set),
		Attributes:  attributes(specs),
	}, nil
}

func (b *Builder) brand(product catalog.Product, set *translation.Set, ref translation.EntityRef) Brand {
	return Brand{
		Code:  product.Brand,
		Label: LocaleLabel(set.LocaleMap(ref, translation.FieldLabel, b.locales)),
	}
}

func (b *Builder) productName(set *translation.Set, ref translation.EntityRef) []LocalizedName {
	names := make([]LocalizedName, 0, len(b.locales))
	for _, locale := range b.locales {
		names = append(names, LocalizedName{
			Locale: locale,
			Data:   set.Resolve(ref, translation.FieldProductName, locale),
		})
	}
	return names
}

func (b *Builder) specFields(specs []catalog.Specification, set *translation.Set) []SpecField {
	fields := make([]SpecField, 0, len(specs))
	for _, spec := range specs {
		ref := specRef(spec)
		if !set.Has(ref, translation.FieldValueLabel) {
			continue
		}
		fields = append(fields, SpecField{
			Key: spec.Attribute.Code,
			Value: SpecValue{
				Code:  spec.Value,
				Label: LocaleLabel(set.LocaleMap(ref, translation.FieldValueLabel, b.locales)),
			},
		})
	}
	return fields
}

func attributes(specs []catalog.Specification) map[string]string {
	out := make(map[string]string, len(specs))
	for _, spec := range specs {
		out[spec.Attribute.Code] = spec.Value
	}
	return out
}

func specRef(spec catalog.Specification) translation.EntityRef {
	return translation.EntityRef{Type: translation.EntitySpecification, ID: spec.ID}
}
