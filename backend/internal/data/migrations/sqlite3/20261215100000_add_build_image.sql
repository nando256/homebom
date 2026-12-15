-- +goose Up
ALTER TABLE builds ADD COLUMN image_path text;
ALTER TABLE builds ADD COLUMN image_mime text;

-- +goose Down
ALTER TABLE builds DROP COLUMN image_mime;
ALTER TABLE builds DROP COLUMN image_path;
