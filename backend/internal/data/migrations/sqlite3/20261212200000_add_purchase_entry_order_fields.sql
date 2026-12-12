-- +goose Up
ALTER TABLE purchase_entries ADD COLUMN sku text;
ALTER TABLE purchase_entries ADD COLUMN order_number text;
ALTER TABLE purchase_entries ADD COLUMN purchase_url text;

CREATE INDEX IF NOT EXISTS purchaseentry_entity_id_order_number ON purchase_entries(entity_id, order_number);

-- +goose Down
DROP INDEX IF EXISTS purchaseentry_entity_id_order_number;
ALTER TABLE purchase_entries DROP COLUMN purchase_url;
ALTER TABLE purchase_entries DROP COLUMN order_number;
ALTER TABLE purchase_entries DROP COLUMN sku;
