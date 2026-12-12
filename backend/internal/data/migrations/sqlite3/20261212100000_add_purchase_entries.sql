-- +goose Up
CREATE TABLE IF NOT EXISTS purchase_entries
(
    id            uuid             not null
        primary key,
    created_at    datetime         not null,
    updated_at    datetime         not null,
    entity_id     uuid             not null
        constraint purchase_entries_entities_purchase_entries
            references entities
            on delete cascade,
    quantity      real             not null,
    unit_price    real default 0   not null,
    purchase_date datetime,
    purchase_from text,
    notes         text
);

CREATE INDEX IF NOT EXISTS purchaseentry_entity_id ON purchase_entries(entity_id);
CREATE INDEX IF NOT EXISTS purchaseentry_purchase_date ON purchase_entries(purchase_date);

-- +goose Down
DROP INDEX IF EXISTS purchaseentry_purchase_date;
DROP INDEX IF EXISTS purchaseentry_entity_id;
DROP TABLE IF EXISTS purchase_entries;
