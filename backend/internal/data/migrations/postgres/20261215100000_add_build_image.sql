-- +goose Up
ALTER TABLE "builds" ADD COLUMN IF NOT EXISTS "image_path" character varying NULL;
ALTER TABLE "builds" ADD COLUMN IF NOT EXISTS "image_mime" character varying NULL;

-- +goose Down
ALTER TABLE "builds" DROP COLUMN IF EXISTS "image_mime";
ALTER TABLE "builds" DROP COLUMN IF EXISTS "image_path";
