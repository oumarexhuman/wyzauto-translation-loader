package catalog

import "context"

type Product struct {
	ID         string
	SKU        string
	PartNumber string
	Brand      string
	CategoryID string
}

type Attribute struct {
	ID         string
	Code       string
	MetricUnit string
}

type Specification struct {
	ID        string
	ProductID string
	Value     string
	Attribute Attribute
}

type Repository interface {
	Load(ctx context.Context, productID string) (Product, []Specification, error)
}
