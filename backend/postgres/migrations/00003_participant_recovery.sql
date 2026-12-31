CREATE TABLE participant_recovery_tokens (
    id uuid PRIMARY KEY,
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    participant_id text NOT NULL,
    code_hash bytea NOT NULL,
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (event_id, participant_id) REFERENCES participants(event_id, id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX participant_recovery_tokens_active_code_idx
    ON participant_recovery_tokens (code_hash)
    WHERE used_at IS NULL;

CREATE INDEX participant_recovery_tokens_participant_idx
    ON participant_recovery_tokens (event_id, participant_id)
    WHERE used_at IS NULL;

CREATE INDEX participant_recovery_tokens_expires_idx
    ON participant_recovery_tokens (expires_at)
    WHERE used_at IS NULL;

CREATE TABLE participant_relinks (
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    from_participant_id text NOT NULL,
    to_participant_id text NOT NULL,
    relink_id uuid NOT NULL,
    expires_at timestamptz NOT NULL,
    consumed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, from_participant_id),
    CHECK (from_participant_id <> to_participant_id),
    FOREIGN KEY (event_id, from_participant_id) REFERENCES participants(event_id, id) ON DELETE CASCADE,
    FOREIGN KEY (event_id, to_participant_id) REFERENCES participants(event_id, id) ON DELETE CASCADE
);

CREATE INDEX participant_relinks_target_idx
    ON participant_relinks (event_id, to_participant_id)
    WHERE consumed_at IS NULL;

CREATE INDEX participant_relinks_expires_idx
    ON participant_relinks (event_id, expires_at)
    WHERE consumed_at IS NULL;
