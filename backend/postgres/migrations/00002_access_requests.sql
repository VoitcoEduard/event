CREATE TABLE access_requests (
    id uuid PRIMARY KEY,
    user_id text NOT NULL REFERENCES auth_users(id) ON DELETE CASCADE,
    requested_role text NOT NULL DEFAULT 'admin' CHECK (requested_role IN ('admin')),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'denied')),
    organization text NOT NULL DEFAULT '',
    message text NOT NULL DEFAULT '',
    review_note text NOT NULL DEFAULT '',
    reviewed_by text REFERENCES auth_users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL,
    reviewed_at timestamptz
);

CREATE UNIQUE INDEX access_requests_one_pending_per_user_idx
    ON access_requests (user_id)
    WHERE status = 'pending';

CREATE INDEX access_requests_status_created_idx
    ON access_requests (status, created_at DESC);

CREATE INDEX access_requests_user_created_idx
    ON access_requests (user_id, created_at DESC);
