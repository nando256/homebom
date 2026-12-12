-- +goose Up
ALTER TABLE "purchase_entries" ADD COLUMN IF NOT EXISTS "sku" character varying NULL;
ALTER TABLE "purchase_entries" ADD COLUMN IF NOT EXISTS "order_number" character varying NULL;
ALTER TABLE "purchase_entries" ADD COLUMN IF NOT EXISTS "purchase_url" character varying NULL;

CREATE INDEX IF NOT EXISTS "purchaseentry_entity_id_order_number" ON "purchase_entries" ("entity_id", "order_number");

-- +goose Down
DROP INDEX IF EXISTS "purchaseentry_entity_id_order_number";
ALTER TABLE "purchase_entries" DROP COLUMN IF EXISTS "purchase_url";
ALTER TABLE "purchase_entries" DROP COLUMN IF EXISTS "order_number";
ALTER TABLE "purchase_entries" DROP COLUMN IF EXISTS "sku";
