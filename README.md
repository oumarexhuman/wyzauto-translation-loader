# Translation loader

A translation loading layer for the product sync pipeline. It pulls multi-locale
text out of the generic `translation` table in bulk and assembles the Elasticsearch
document for a product.

The goals were the three problems called out in the brief: kill the N+1 against the
translation table, add an in-process cache that can be invalidated per entity, and
build the target document without ever blowing up on a missing translation.

## Running it

Requirements: Go 1.25+ and Docker (with the daemon running, for `make test`).
The integration test needs Docker; the unit tests do not.

Unit tests only (no database needed):

```
make unit
```

Everything, including the integration test against a real Postgres:

```
make test
```

`make test` starts Postgres in Docker, loads `db/schema.sql` and `db/seed.sql`,
runs the suite, and tears the container down afterwards. Nothing else to set up.

The module path is `github.com/itxumarrajpoot/wyzauto-translation-loader`. If you fork
it under a different name, update the `module` line in `go.mod` and the imports.

## Layout

```
catalog/        product structural data (sku, brand, specs) and its Postgres repo
translation/    the loader, the cache, and the cache decorator
document/        the Elasticsearch document shape and the builder
db/             schema and seed SQL
test/           the integration test
```

`catalog` and `translation` don't know about each other. The builder in `document`
is the only thing that pulls both together.

## How the loading works

`translation.Loader` is the contract:

```go
Load(ctx context.Context, refs []EntityRef, locales []Locale) (*Set, error)
```

This is the TranslationLoader from the brief. I kept the package-qualified name
`translation.Loader` because `translation.TranslationLoader` would stutter, and
exposed `TranslationLoader` as an alias of it so both names resolve to the same type.

It takes a batch of entity references (a type plus an id) and the locales you care
about, and hands back a `Set` you can look values up in. Because the caller passes
the whole batch at once, the sync pipeline asks for a page of products in one go
instead of one query per product.

The Postgres implementation groups the requested ids by entity type and builds a
single statement:

```sql
SELECT entity_type, entity_id, locale, field_name, field_value, updated_at
FROM translation
WHERE locale = ANY($1) AND (
  (entity_type = $2 AND entity_id = ANY($3)) OR
  (entity_type = $4 AND entity_id = ANY($5)) OR
  ...
)
```

So one round trip covers product names, attribute labels, spec value labels and
brand labels together, filtered to the locales asked for. Entity types are sorted
before the clause is built so the generated SQL is stable, which keeps it readable
in logs and assertable in tests. There's a composite index on
`(entity_type, entity_id, locale)` to back the lookup.

`Set` is a three-level map (`entity -> field -> locale -> value`) with the fallback
rule in one place: ask for a locale, get that locale, or English, or an empty string.
Nothing above it has to think about missing data.

## Caching

`CachedLoader` wraps any `Loader` and is itself a `Loader`, so you compose it:

```go
loader := translation.NewCachedLoader(
    translation.NewPostgresLoader(pool),
    translation.NewCache(5 * time.Minute),
)
```

The Postgres loader has no idea the cache exists, and the builder has no idea where
its data comes from. On a `Load` the decorator serves whatever it has cached, collects
the misses, fetches all of them in one underlying call, and caches each one. Even a
cold cache stays at a single query for the misses.

Cache entries are keyed per entity. `Invalidate(ref)` drops exactly one entity and
leaves the rest warm, which is the entity-scoped requirement. Each entry records which
locales it covers, so asking for `ko` after only `en,th` was cached counts as a miss
rather than silently returning nothing. Reads take a read lock and writes take a write
lock, so it's safe under the concurrent access a sync pipeline will throw at it (there's
a `-race` test for that).

### Updates during a sync

This is the case the brief asks about. Once an entity is cached, a later edit to its
translation won't be seen until either the TTL expires or something calls
`Invalidate` for that entity. Within a single `Load` each entity is read from the cache
once, so a document never mixes an old name with a new description for the same entity.

What I'm trading off: there's a window between a cache miss and the following write
where a concurrent update-plus-invalidate can land just before the value is stored,
leaving a stale entry until the next TTL or invalidation. Bounded staleness in exchange
for not hitting the database on every product. If that window matters, the entry already
carries `updated_at`, so the next step would be to only overwrite when the new row is
newer, or to order invalidation after the database commit. I left that out to keep the
core simple.

## The document

The target shape has dynamic top-level keys: each spec with a label becomes its own
key (`oil_grade`) alongside the fixed `uuid`, `sku`, `brand` and so on. A plain struct
can't express that, so `document.Product` has a custom `MarshalJSON` that writes the
fixed fields, then one key per labelled spec, then the flat `attributes` map.

`productname` is emitted as the `[{locale, data}]` array from the brief, while brand
and spec labels use the `{locale: value}` map from the brief. The two shapes differ in
the spec, so the code mirrors that rather than normalising it.

A spec only becomes a top-level key when it actually has a `value_label`. In the brief's
example `oil_grade` has a label and is expanded, `engine_type` has none and shows up only
in the flat `attributes`. The flat map always carries the raw value for keyword search;
the expanded object is for display labels.

The builder takes a product id, loads the structure and the translations, and never
returns an error for missing text. The only errors it returns are real failures from the
repository or the loader, wrapped with context.

## Assumptions

- Brand labels live in the translation table with `entity_type = 'brand'` and
  `entity_id` set to the brand code. The schema excerpt is partial and the label
  ("บอช") can't be derived from the code ("bosch"), so the text has to come from
  somewhere. Modelling it as another entity type keeps the loader generic.
- A spec is expanded into its own key only if it has a `value_label`. This is what
  reproduces the example exactly.
- All three locales (`en`, `th`, `ko`) are supported; the builder takes whatever
  set you pass. The PDF's example document shows `en` and `th` because that's the
  Thai venture, so the integration test asserts that shape, but there's also a test
  building with `ko` and one checking that an unrequested locale is filtered out.
- Attribute codes don't collide with the reserved top-level keys (`uuid`, `sku`,
  `part_number`, `brand`, `productname`, `attributes`).
- `product.category_id` is kept as a nullable UUID with no foreign key. The excerpt
  marks it `FK` but gives no `category` table, so there's nothing to reference. It
  isn't used when building the document.

## Dependencies

- `github.com/jackc/pgx/v5` for Postgres, as required.
- `github.com/pashagolub/pgxmock/v4`, test only. It lets the loader test assert that
  exactly one query runs without a live database, which is the cleanest way to prove
  there's no N+1 in a unit test.

Everything else is the standard library.

## Delta sync

The question: reload only the translations that changed since a cursor timestamp.

The `translation` table already has `updated_at`, so the cheap version is a cursor. On
each run, read everything changed since the last cursor and find which entities moved:

```sql
SELECT DISTINCT entity_type, entity_id
FROM translation
WHERE updated_at > $1
```

with an index on `updated_at` (or `(updated_at, entity_type)`). That gives the entities
to refresh. The product layer then has to fan out: a `product` row maps straight to one
product; a `product_specification` maps to its product; a changed `attribute` or `brand`
label maps to every product using that attribute or brand, which is a join back to
`product_specification` or `product`. The set of affected products gets its cache entries
invalidated and re-indexed, and the cursor advances to the max `updated_at` seen.

The trade-off is correctness around concurrency. A row written inside a long transaction
can become visible after a later run has already moved the cursor past its `updated_at`,
so a strict `updated_at > cursor` can miss it. The practical fix is a small lookback
(cursor minus a few seconds) plus dedup on the entity id, which makes the sync
at-least-once and idempotent. If exactness is required, the right tool is a change feed
from logical replication or an outbox table with a monotonic sequence rather than a
wall-clock timestamp. I'd ship the cursor-with-lookback first because it reuses a column
that already exists and is index friendly, and move to CDC only if missed updates show up.

## With more time

- The compare-on-`updated_at` write path described above, to close the cache race.
- A background sweep to drop expired cache entries; right now they're only replaced on
  the next load of the same entity, so memory tracks distinct entities seen.
- `singleflight` so a burst of concurrent misses for the same entity collapses into one
  query instead of several.
- Benchmarks on the bulk query at realistic batch sizes to pick a sane page size.
