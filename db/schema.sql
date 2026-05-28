CREATE TABLE product (
    id          UUID PRIMARY KEY,
    sku         VARCHAR NOT NULL,
    part_number VARCHAR NOT NULL,
    brand       VARCHAR NOT NULL,
    category_id UUID
);

CREATE TABLE attribute (
    id          UUID PRIMARY KEY,
    code        VARCHAR NOT NULL,
    metric_unit VARCHAR
);

CREATE TABLE product_specification (
    id           UUID PRIMARY KEY,
    product_id   UUID NOT NULL REFERENCES product (id),
    attribute_id UUID NOT NULL REFERENCES attribute (id),
    value        VARCHAR NOT NULL
);

CREATE TABLE translation (
    id          UUID PRIMARY KEY,
    entity_type VARCHAR NOT NULL,
    entity_id   VARCHAR NOT NULL,
    locale      VARCHAR NOT NULL,
    field_name  VARCHAR NOT NULL,
    field_value TEXT NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_translation_lookup ON translation (entity_type, entity_id, locale);
