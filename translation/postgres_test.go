package translation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"
)

func TestPostgresLoaderBulkLoadsInSingleQuery(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("new mock pool: %v", err)
	}
	defer mock.Close()

	columns := []string{"entity_type", "entity_id", "locale", "field_name", "field_value", "updated_at"}
	rows := pgxmock.NewRows(columns).
		AddRow("product", "p1", "en", "productname", "Engine Oil", time.Now()).
		AddRow("product", "p1", "th", "productname", "น้ำมันเครื่อง", time.Now()).
		AddRow("attribute", "a1", "en", "label", "Oil Grade", time.Now())

	mock.ExpectQuery("SELECT entity_type, entity_id, locale, field_name, field_value, updated_at").
		WithArgs(pgxmock.AnyArg(), pgxmock.AnyArg(), pgxmock.AnyArg(), pgxmock.AnyArg(), pgxmock.AnyArg()).
		WillReturnRows(rows)

	loader := NewPostgresLoader(mock)
	refs := []EntityRef{
		{Type: EntityProduct, ID: "p1"},
		{Type: EntityAttribute, ID: "a1"},
	}

	set, err := loader.Load(context.Background(), refs, []Locale{LocaleEN, LocaleTH})
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if got := set.Resolve(refs[0], FieldProductName, LocaleTH); got != "น้ำมันเครื่อง" {
		t.Errorf("thai product name = %q, want %q", got, "น้ำมันเครื่อง")
	}
	if got := set.Resolve(refs[1], FieldLabel, LocaleEN); got != "Oil Grade" {
		t.Errorf("attribute label = %q, want %q", got, "Oil Grade")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("query expectations not met (indicates N+1 or missing query): %v", err)
	}
}

func TestBuildQueryGroupsByTypeAndFiltersLocales(t *testing.T) {
	refs := []EntityRef{
		{Type: EntityProduct, ID: "p1"},
		{Type: EntityProduct, ID: "p2"},
		{Type: EntityAttribute, ID: "a1"},
	}

	query, args := buildQuery(refs, []Locale{LocaleEN, LocaleTH})

	if strings.Count(query, "SELECT") != 1 {
		t.Fatalf("expected a single SELECT, got query:\n%s", query)
	}
	if !strings.Contains(query, "locale = ANY($1)") {
		t.Errorf("expected locale filter on $1, got:\n%s", query)
	}
	if strings.Count(query, "entity_id = ANY") != 2 {
		t.Errorf("expected one ANY clause per entity type (2), got:\n%s", query)
	}
	if len(args) != 5 {
		t.Errorf("expected 5 args (locales + 2 types + 2 id arrays), got %d", len(args))
	}
}
