package translation

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type PostgresLoader struct {
	db Querier
}

func NewPostgresLoader(db Querier) *PostgresLoader {
	return &PostgresLoader{db: db}
}

func (l *PostgresLoader) Load(ctx context.Context, refs []EntityRef, locales []Locale) (*Set, error) {
	set := NewSet()
	if len(refs) == 0 || len(locales) == 0 {
		return set, nil
	}

	query, args := buildQuery(refs, locales)

	rows, err := l.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("translation: query: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			entityType string
			entityID   string
			locale     string
			field      string
			value      string
			updatedAt  time.Time
		)
		if err := rows.Scan(&entityType, &entityID, &locale, &field, &value, &updatedAt); err != nil {
			return nil, fmt.Errorf("translation: scan row: %w", err)
		}
		set.Add(Translation{
			Ref:       EntityRef{Type: EntityType(entityType), ID: entityID},
			Locale:    Locale(locale),
			Field:     field,
			Value:     value,
			UpdatedAt: updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("translation: iterate rows: %w", err)
	}

	return set, nil
}

func buildQuery(refs []EntityRef, locales []Locale) (string, []any) {
	idsByType := make(map[EntityType][]string)
	for _, ref := range refs {
		idsByType[ref.Type] = append(idsByType[ref.Type], ref.ID)
	}

	types := make([]EntityType, 0, len(idsByType))
	for entityType := range idsByType {
		types = append(types, entityType)
	}
	sort.Slice(types, func(i, j int) bool { return types[i] < types[j] })

	localeValues := make([]string, len(locales))
	for i, locale := range locales {
		localeValues[i] = string(locale)
	}

	args := []any{localeValues}
	conditions := make([]string, 0, len(types))
	for _, entityType := range types {
		args = append(args, string(entityType))
		typePlaceholder := len(args)
		args = append(args, idsByType[entityType])
		idsPlaceholder := len(args)
		conditions = append(conditions, fmt.Sprintf(
			"(entity_type = $%d AND entity_id = ANY($%d))",
			typePlaceholder, idsPlaceholder,
		))
	}

	query := fmt.Sprintf(`
SELECT entity_type, entity_id, locale, field_name, field_value, updated_at
FROM translation
WHERE locale = ANY($1) AND (%s)`, strings.Join(conditions, " OR "))

	return query, args
}
