-- +goose Up
-- Pre-existing events and templates retain NULL owner_user_id (admin-managed
-- legacy/shared items; templates default to 'public'). Admins may reassign
-- owner_user_id via PUT /events/{id} or PUT /templates/{id}.
ALTER TABLE events
    ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'event' CHECK (kind IN ('event', 'quick_game')),
    ADD COLUMN IF NOT EXISTS owner_user_id text REFERENCES auth_users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS source_template_id uuid REFERENCES templates(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS events_kind_owner_created_idx
    ON events (kind, owner_user_id, created_at DESC);

ALTER TABLE templates
    ADD COLUMN IF NOT EXISTS owner_user_id text REFERENCES auth_users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS visibility text NOT NULL DEFAULT 'public' CHECK (visibility IN ('public', 'private'));

CREATE INDEX IF NOT EXISTS templates_visibility_owner_idx
    ON templates (visibility, owner_user_id, created_at DESC);

-- +goose Down
-- Forward-only migrations: restore a matching backup instead of downgrading.
SELECT 1 / 0;
