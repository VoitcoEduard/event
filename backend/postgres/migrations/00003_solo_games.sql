-- +goose Up
CREATE TABLE IF NOT EXISTS solo_players (
    id uuid PRIMARY KEY,
    display_name text NOT NULL,
    normalized_name text NOT NULL,
    secret_hash bytea NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS solo_players_normalized_name_idx
    ON solo_players (normalized_name);

CREATE TABLE IF NOT EXISTS solo_games (
    id uuid PRIMARY KEY,
    slug text NOT NULL UNIQUE,
    kind text NOT NULL CHECK (kind IN ('template', 'builtin')),
    game_type text NOT NULL,
    template_id uuid UNIQUE REFERENCES templates(id) ON DELETE CASCADE,
    CHECK ((kind = 'template') = (template_id IS NOT NULL)),
    title text NOT NULL,
    description text NOT NULL DEFAULT '',
    is_published boolean NOT NULL DEFAULT false,
    leaderboard_enabled boolean NOT NULL DEFAULT true,
    ranking_metric text NOT NULL DEFAULT 'score',
    ranking_direction text NOT NULL DEFAULT 'desc' CHECK (ranking_direction IN ('desc', 'asc')),
    sort_order integer NOT NULL DEFAULT 100,
    config jsonb NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS solo_games_published_sort_idx
    ON solo_games (is_published, sort_order, created_at DESC);

CREATE TABLE IF NOT EXISTS solo_runs (
    id uuid PRIMARY KEY,
    game_id uuid NOT NULL REFERENCES solo_games(id) ON DELETE CASCADE,
    player_id uuid NOT NULL REFERENCES solo_players(id) ON DELETE CASCADE,
    run_secret_hash bytea NOT NULL,
    status text NOT NULL CHECK (status IN ('in_progress', 'completed', 'abandoned')),
    board_key text NOT NULL DEFAULT 'default',
    seed bigint NOT NULL DEFAULT 0,
    snapshot jsonb NOT NULL DEFAULT '{}',
    primary_value bigint NOT NULL DEFAULT 0,
    secondary_value bigint NOT NULL DEFAULT 0,
    stats jsonb NOT NULL DEFAULT '{}',
    started_at timestamptz NOT NULL,
    finished_at timestamptz,
    updated_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS solo_runs_game_status_started_idx
    ON solo_runs (game_id, status, started_at DESC);

CREATE INDEX IF NOT EXISTS solo_runs_player_game_started_idx
    ON solo_runs (player_id, game_id, started_at DESC);

CREATE TABLE IF NOT EXISTS solo_leaderboard_entries (
    game_id uuid NOT NULL REFERENCES solo_games(id) ON DELETE CASCADE,
    board_key text NOT NULL DEFAULT 'default',
    player_id uuid NOT NULL REFERENCES solo_players(id) ON DELETE CASCADE,
    best_run_id uuid NOT NULL REFERENCES solo_runs(id) ON DELETE CASCADE,
    display_name text NOT NULL,
    primary_value bigint NOT NULL,
    secondary_value bigint NOT NULL DEFAULT 0,
    stats jsonb NOT NULL DEFAULT '{}',
    achieved_at timestamptz NOT NULL,
    PRIMARY KEY (game_id, board_key, player_id)
);

CREATE INDEX IF NOT EXISTS solo_leaderboard_board_rank_idx
    ON solo_leaderboard_entries (game_id, board_key, primary_value DESC, secondary_value DESC, achieved_at ASC);

CREATE TABLE IF NOT EXISTS ml_judge_cache (
    cache_key text PRIMARY KEY,
    game_slug text NOT NULL,
    item_id text NOT NULL,
    lang text NOT NULL,
    norm_input text NOT NULL,
    provider text NOT NULL,
    judge_tier text NOT NULL,
    verdict text NOT NULL,
    matched_index integer NOT NULL DEFAULT -1,
    is_novel boolean NOT NULL DEFAULT false,
    is_injection boolean NOT NULL DEFAULT false,
    feedback text NOT NULL DEFAULT '',
    refs jsonb NOT NULL DEFAULT '[]',
    hit_count bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL,
    last_hit_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS ml_judge_cache_game_novel_idx
    ON ml_judge_cache (game_slug, is_novel, hit_count DESC);

-- +goose Down
SELECT 1 / 0;
