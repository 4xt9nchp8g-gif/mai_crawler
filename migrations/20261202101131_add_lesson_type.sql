-- +goose Up
ALTER TABLE lessons ADD COLUMN type_lesson TEXT;
-- +goose Down
ALTER TABLE lessons DROP COLUMN IF EXISTS type_lesson;

