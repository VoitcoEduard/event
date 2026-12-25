-- +goose Up
ALTER TABLE events
    ADD COLUMN IF NOT EXISTS timer_presets jsonb NOT NULL DEFAULT '[]'::jsonb;

-- +goose Down
ALTER TABLE events
    DROP COLUMN IF EXISTS timer_presets;
