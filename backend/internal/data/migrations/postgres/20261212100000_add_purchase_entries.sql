-- +goose Up
CREATE TABLE IF NOT EXISTS "purchase_entries" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "entity_id" uuid NOT NULL,
    "quantity" double precision NOT NULL,
    "unit_price" double precision NOT NULL DEFAULT 0,
    "purchase_date" timestamptz NULL,
    "purchase_from" character varying NULL,
    "notes" character varying NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "purchase_entries_entities_purchase_entries" FOREIGN KEY ("entity_id") REFERENCES "entities" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "purchaseentry_entity_id" ON "purchase_entries" ("entity_id");
CREATE INDEX IF NOT EXISTS "purchaseentry_purchase_date" ON "purchase_entries" ("purchase_date");

-- +goose Down
DROP INDEX IF EXISTS "purchaseentry_purchase_date";
DROP INDEX IF EXISTS "purchaseentry_entity_id";
DROP TABLE IF EXISTS "purchase_entries";
