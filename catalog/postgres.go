package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type PostgresRepository struct {
	db Querier
}

func NewPostgresRepository(db Querier) *PostgresRepository {
	return &PostgresRepository{db: db}
}

const productQuery = `
SELECT id, sku, part_number, brand, COALESCE(category_id::text, '')
FROM product
WHERE id = $1`

const specificationQuery = `
SELECT s.id, s.product_id, s.value, a.id, a.code, COALESCE(a.metric_unit, '')
FROM product_specification s
JOIN attribute a ON a.id = s.attribute_id
WHERE s.product_id = $1
ORDER BY a.code`

func (r *PostgresRepository) Load(ctx context.Context, productID string) (Product, []Specification, error) {
	var product Product
	err := r.db.QueryRow(ctx, productQuery, productID).Scan(
		&product.ID,
		&product.SKU,
		&product.PartNumber,
		&product.Brand,
		&product.CategoryID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, nil, fmt.Errorf("catalog: product %s not found", productID)
	}
	if err != nil {
		return Product{}, nil, fmt.Errorf("catalog: load product %s: %w", productID, err)
	}

	rows, err := r.db.Query(ctx, specificationQuery, productID)
	if err != nil {
		return Product{}, nil, fmt.Errorf("catalog: load specifications for %s: %w", productID, err)
	}
	defer rows.Close()

	var specs []Specification
	for rows.Next() {
		var spec Specification
		if err := rows.Scan(
			&spec.ID,
			&spec.ProductID,
			&spec.Value,
			&spec.Attribute.ID,
			&spec.Attribute.Code,
			&spec.Attribute.MetricUnit,
		); err != nil {
			return Product{}, nil, fmt.Errorf("catalog: scan specification: %w", err)
		}
		specs = append(specs, spec)
	}
	if err := rows.Err(); err != nil {
		return Product{}, nil, fmt.Errorf("catalog: iterate specifications: %w", err)
	}

	return product, specs, nil
}
