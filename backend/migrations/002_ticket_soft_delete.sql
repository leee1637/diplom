-- +goose Up
ALTER TABLE tickets ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE tickets DROP COLUMN IF EXISTS deleted_at;
