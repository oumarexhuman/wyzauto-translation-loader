//go:build integration

package test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/oumarexhuman/wyzauto-translation-loader/catalog"
	"github.com/oumarexhuman/wyzauto-translation-loader/document"
	"github.com/oumarexhuman/wyzauto-translation-loader/translation"
)

const seededProductID = "11111111-1111-1111-1111-111111111111"

func newBuilder(t *testing.T, pool *pgxpool.Pool, locales ...translation.Locale) *document.Builder {
	t.Helper()
	loader := translation.NewCachedLoader(
		translation.NewPostgresLoader(pool),
		translation.NewCache(time.Minute),
	)
	return document.NewBuilder(catalog.NewPostgresRepository(pool), loader, locales)
}

func connect(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://wyz:wyz@localhost:5433/wyz?sslmode=disable"
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect to postgres: %v", err)
	}
	return pool
}

func TestIntegrationBuildProductDocument(t *testing.T) {
	pool := connect(t)
	defer pool.Close()

	builder := newBuilder(t, pool, translation.LocaleEN, translation.LocaleTH)

	doc, err := builder.Build(context.Background(), seededProductID)
	if err != nil {
		t.Fatalf("build document: %v", err)
	}

	if doc.UUID != seededProductID {
		t.Errorf("uuid = %q, want %q", doc.UUID, seededProductID)
	}
	if doc.SKU != "BP-OIL-5W30-1L" {
		t.Errorf("sku = %q, want %q", doc.SKU, "BP-OIL-5W30-1L")
	}
	if doc.Brand.Label[translation.LocaleTH] != "บอช" {
		t.Errorf("thai brand label = %q, want %q", doc.Brand.Label[translation.LocaleTH], "บอช")
	}
	if doc.ProductName[1].Data != "น้ำมันเครื่อง 5W-30 1 ลิตร" {
		t.Errorf("thai product name = %q", doc.ProductName[1].Data)
	}

	if len(doc.Specs) != 1 {
		t.Fatalf("expected only the labelled spec to be expanded, got %d", len(doc.Specs))
	}
	if doc.Specs[0].Key != "oil_grade" || doc.Specs[0].Value.Code != "5w30" {
		t.Errorf("expanded spec = %+v", doc.Specs[0])
	}

	if doc.Attributes["oil_grade"] != "5w30" || doc.Attributes["engine_type"] != "petrol" {
		t.Errorf("flat attributes = %v", doc.Attributes)
	}
}

func TestIntegrationKoreanLocale(t *testing.T) {
	pool := connect(t)
	defer pool.Close()

	builder := newBuilder(t, pool, translation.LocaleEN, translation.LocaleTH, translation.LocaleKO)

	doc, err := builder.Build(context.Background(), seededProductID)
	if err != nil {
		t.Fatalf("build document: %v", err)
	}

	if doc.Brand.Label[translation.LocaleKO] != "보쉬" {
		t.Errorf("korean brand label = %q, want %q", doc.Brand.Label[translation.LocaleKO], "보쉬")
	}
	if len(doc.ProductName) != 3 || doc.ProductName[2].Data != "5W-30 엔진 오일 1L" {
		t.Errorf("korean product name not loaded: %+v", doc.ProductName)
	}
}
