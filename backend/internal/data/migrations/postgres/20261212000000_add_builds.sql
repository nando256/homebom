-- +goose Up
CREATE TABLE IF NOT EXISTS "builds" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "name" character varying NOT NULL,
    "description" character varying NULL,
    "status" character varying NOT NULL DEFAULT 'draft',
    "stock_consumed" boolean NOT NULL DEFAULT false,
    "consumed_at" timestamptz NULL,
    "group_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "builds_groups_builds" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "build_name" ON "builds" ("name");
CREATE INDEX IF NOT EXISTS "build_status" ON "builds" ("status");
CREATE INDEX IF NOT EXISTS "build_group_id" ON "builds" ("group_id");

CREATE TABLE IF NOT EXISTS "build_items" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "build_id" uuid NOT NULL,
    "entity_id" uuid NOT NULL,
    "quantity" bigint NOT NULL,
    "notes" character varying NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "build_items_builds_build_items" FOREIGN KEY ("build_id") REFERENCES "builds" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT "build_items_entities_build_items" FOREIGN KEY ("entity_id") REFERENCES "entities" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS "builditem_build_id_entity_id" ON "build_items" ("build_id", "entity_id");
CREATE INDEX IF NOT EXISTS "builditem_entity_id" ON "build_items" ("entity_id");

-- +goose Down
DROP INDEX IF EXISTS "builditem_entity_id";
DROP INDEX IF EXISTS "builditem_build_id_entity_id";
DROP TABLE IF EXISTS "build_items";

DROP INDEX IF EXISTS "build_group_id";
DROP INDEX IF EXISTS "build_status";
DROP INDEX IF EXISTS "build_name";
DROP TABLE IF EXISTS "builds";
