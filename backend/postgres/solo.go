package postgres

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/user/go-expo-sample/backend/models"
)

func newSoloSecret() (string, []byte, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", nil, err
	}
	token := hex.EncodeToString(bytes)
	sum := sha256.Sum256([]byte(token))
	return token, sum[:], nil
}

func verifySoloSecret(storedHash []byte, token string) bool {
	if token == "" {
		return false
	}
	sum := sha256.Sum256([]byte(token))
	return len(storedHash) == len(sum) && subtle.ConstantTimeCompare(storedHash, sum[:]) == 1
}

const soloPlayerColumns = `id::text, display_name, normalized_name, created_at, updated_at`

func scanSoloPlayer(row scanner) (*models.SoloPlayer, error) {
	var p models.SoloPlayer
	if err := row.Scan(&p.ID, &p.DisplayName, &p.NormalizedName, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, translate(err)
	}
	return &p, nil
}

func (s *Store) CreateSoloPlayer(ctx context.Context, displayName string) (*models.SoloPlayer, error) {
	name := strings.TrimSpace(displayName)
	if name == "" {
		return nil, fmt.Errorf("%w: displayName is required", ErrInvalidValue)
	}
	token, hash, err := newSoloSecret()
	if err != nil {
		return nil, err
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	p, err := scanSoloPlayer(s.Pool.QueryRow(ctx,
		`INSERT INTO solo_players (id, display_name, normalized_name, secret_hash, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $5)
		 RETURNING `+soloPlayerColumns,
		id, name, strings.ToLower(name), hash, now))
	if err != nil {
		return nil, err
	}
	p.PlayerToken = token
	return p, nil
}

func (s *Store) AuthenticateSoloPlayer(ctx context.Context, playerID, token string) (*models.SoloPlayer, error) {
	if _, err := uuid.Parse(playerID); err != nil {
		return nil, ErrUnauthorized
	}
	var p models.SoloPlayer
	var storedHash []byte
	err := s.Pool.QueryRow(ctx,
		`SELECT `+soloPlayerColumns+`, secret_hash FROM solo_players WHERE id=$1`,
		playerID).Scan(&p.ID, &p.DisplayName, &p.NormalizedName, &p.CreatedAt, &p.UpdatedAt, &storedHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, translate(err)
	}
	if !verifySoloSecret(storedHash, token) {
		return nil, ErrUnauthorized
	}
	return &p, nil
}

func (s *Store) UpdateSoloPlayerName(ctx context.Context, playerID, token, displayName string) (*models.SoloPlayer, error) {
	if _, err := uuid.Parse(playerID); err != nil {
		return nil, ErrUnauthorized
	}
	name := strings.TrimSpace(displayName)
	if name == "" {
		return nil, fmt.Errorf("%w: displayName is required", ErrInvalidValue)
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var storedHash []byte
	if err := tx.QueryRow(ctx, `SELECT secret_hash FROM solo_players WHERE id=$1 FOR UPDATE`, playerID).Scan(&storedHash); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, translate(err)
	}
	if !verifySoloSecret(storedHash, token) {
		return nil, ErrUnauthorized
	}

	now := time.Now().UTC()
	p, err := scanSoloPlayer(tx.QueryRow(ctx,
		`UPDATE solo_players SET display_name=$2, normalized_name=$3, updated_at=$4 WHERE id=$1 RETURNING `+soloPlayerColumns,
		playerID, name, strings.ToLower(name), now))
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE solo_leaderboard_entries SET display_name=$2 WHERE player_id=$1`,
		playerID, name); err != nil {
		return nil, translate(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, translate(err)
	}
	return p, nil
}

var cyrillicAndDiacriticMap = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "yo",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "shch",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
	'ă': "a", 'â': "a", 'î': "i", 'ș': "s", 'ş': "s", 'ț': "t", 'ţ': "t",
}

func slugifySoloTitle(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if mapped, ok := cyrillicAndDiacriticMap[r]; ok {
			if mapped != "" {
				b.WriteString(mapped)
				lastDash = false
			}
		} else if unicode.IsSpace(r) || r == '-' || r == '_' || r == '.' || r == '/' {
			if b.Len() > 0 && !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "solo-quiz"
	}
	return out
}

func uniqueSoloSlugTx(ctx context.Context, tx pgx.Tx, base, templateID string) (string, error) {
	candidate := slugifySoloTitle(base)
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM solo_games WHERE slug=$1)`, candidate).Scan(&exists); err != nil {
		return "", translate(err)
	}
	if !exists {
		return candidate, nil
	}
	suffix := templateID
	if len(suffix) > 8 {
		suffix = suffix[:8]
	}
	candidate = candidate + "-" + suffix
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM solo_games WHERE slug=$1)`, candidate).Scan(&exists); err != nil {
		return "", translate(err)
	}
	if !exists {
		return candidate, nil
	}
	return candidate + "-" + uuid.NewString()[:6], nil
}

func (s *Store) UpsertBuiltinSoloGame(ctx context.Context, slug, gameType, title, description string, sortOrder int, config map[string]any) error {
	if strings.TrimSpace(slug) == "" || strings.TrimSpace(gameType) == "" {
		return fmt.Errorf("%w: slug and gameType are required", ErrInvalidValue)
	}
	if config == nil {
		config = map[string]any{}
	}
	cfgRaw, err := marshal(config)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	id := uuid.NewString()
	_, err = s.Pool.Exec(ctx, `
		INSERT INTO solo_games (
			id, slug, kind, game_type, template_id, title, description,
			is_published, leaderboard_enabled, ranking_metric, ranking_direction,
			sort_order, config, created_at, updated_at
		) VALUES ($1, $2, 'builtin', $3, NULL, $4, $5, true, true, 'score', 'desc', $6, $7, $8, $8)
		ON CONFLICT (slug) DO UPDATE SET
			game_type = EXCLUDED.game_type,
			config = solo_games.config || EXCLUDED.config,
			updated_at = EXCLUDED.updated_at
		WHERE solo_games.kind = 'builtin'
	`, id, slug, gameType, title, description, sortOrder, cfgRaw, now)
	return translate(err)
}

func upsertTemplateSoloGameTx(ctx context.Context, tx pgx.Tx, v *models.Template) error {
	if v == nil || v.SoloConfig == nil {
		return nil
	}
	if v.ModuleType != models.ModuleTypeQuiz && v.ModuleType != models.ModuleTypeWrongPictures {
		return nil
	}
	cfg := v.SoloConfig
	title := strings.TrimSpace(cfg.Title)
	if title == "" {
		title = strings.TrimSpace(v.Name)
	}
	if title == "" {
		title = "Solo Quiz"
	}
	desc := strings.TrimSpace(cfg.Description)
	if desc == "" {
		desc = v.Description
	}
	slugBase := strings.TrimSpace(cfg.Slug)
	if slugBase == "" {
		slugBase = title
	}

	var existingID string
	err := tx.QueryRow(ctx, `SELECT id::text FROM solo_games WHERE template_id=$1`, v.ID).Scan(&existingID)
	var slug string
	if errors.Is(err, pgx.ErrNoRows) {
		slug, err = uniqueSoloSlugTx(ctx, tx, slugBase, v.ID)
		if err != nil {
			return err
		}
	} else if err != nil {
		return translate(err)
	}

	configMap := map[string]any{
		"useQuestionTimers": cfg.EffectiveUseQuestionTimers(),
		"shuffleQuestions":  cfg.ShuffleQuestions,
		"showCorrectAnswer": cfg.EffectiveShowCorrectAnswer(),
	}
	configRaw, err := marshal(configMap)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	id := uuid.NewString()
	_, err = tx.Exec(ctx, `
		INSERT INTO solo_games (
			id, slug, kind, game_type, template_id, title, description,
			is_published, leaderboard_enabled, ranking_metric, ranking_direction,
			sort_order, config, created_at, updated_at
		) VALUES ($1, $2, 'template', $3, $4, $5, $6, $7, $8, 'score', 'desc', $9, $10, $11, $11)
		ON CONFLICT (template_id) DO UPDATE SET
			game_type = EXCLUDED.game_type,
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			is_published = EXCLUDED.is_published,
			leaderboard_enabled = EXCLUDED.leaderboard_enabled,
			sort_order = EXCLUDED.sort_order,
			config = EXCLUDED.config,
			updated_at = EXCLUDED.updated_at
	`, id, slug, string(v.ModuleType), v.ID, title, desc,
		cfg.Enabled, cfg.EffectiveLeaderboardEnabled(), cfg.EffectiveSortOrder(), configRaw, now)
	return translate(err)
}

const soloGameSelectColumns = `
	sg.id::text, sg.slug, sg.kind, sg.game_type, sg.template_id::text,
	sg.title, sg.description, sg.is_published, sg.leaderboard_enabled,
	sg.ranking_metric, sg.ranking_direction, sg.sort_order, sg.config,
	COALESCE(jsonb_array_length(CASE WHEN jsonb_typeof(t.data->'questions') = 'array' THEN t.data->'questions' ELSE '[]'::jsonb END), 0),
	sg.created_at, sg.updated_at
`

func scanSoloGame(row scanner) (*models.SoloGame, error) {
	var g models.SoloGame
	var configRaw []byte
	if err := row.Scan(
		&g.ID, &g.Slug, &g.Kind, &g.GameType, &g.TemplateID,
		&g.Title, &g.Description, &g.IsPublished, &g.LeaderboardEnabled,
		&g.RankingMetric, &g.RankingDirection, &g.SortOrder, &configRaw,
		&g.QuestionCount, &g.CreatedAt, &g.UpdatedAt,
	); err != nil {
		return nil, translate(err)
	}
	if err := unmarshal(configRaw, &g.Config); err != nil {
		return nil, err
	}
	if g.Config == nil {
		g.Config = map[string]any{}
	}
	return &g, nil
}

func (s *Store) ListPublishedSoloGames(ctx context.Context) ([]models.SoloGame, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT `+soloGameSelectColumns+`
		 FROM solo_games sg
		 LEFT JOIN templates t ON t.id = sg.template_id
		 WHERE sg.is_published = true
		 ORDER BY sg.sort_order ASC, sg.created_at DESC`)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := []models.SoloGame{}
	for rows.Next() {
		g, err := scanSoloGame(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *g)
	}
	return out, rows.Err()
}

func (s *Store) ListAllSoloGamesAdmin(ctx context.Context) ([]models.SoloGame, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT `+soloGameSelectColumns+`
		 FROM solo_games sg
		 LEFT JOIN templates t ON t.id = sg.template_id
		 ORDER BY sg.sort_order ASC, sg.created_at DESC`)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := []models.SoloGame{}
	for rows.Next() {
		g, err := scanSoloGame(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *g)
	}
	return out, rows.Err()
}

func (s *Store) GetSoloGameBySlugOrID(ctx context.Context, slugOrID string) (*models.SoloGame, error) {
	return scanSoloGame(s.Pool.QueryRow(ctx,
		`SELECT `+soloGameSelectColumns+`
		 FROM solo_games sg
		 LEFT JOIN templates t ON t.id = sg.template_id
		 WHERE sg.slug = $1 OR sg.id::text = $1`, slugOrID))
}

func (s *Store) UpdateSoloGameAdmin(ctx context.Context, gameID string, req models.UpdateSoloGameAdminRequest) (*models.SoloGame, error) {
	existing, err := s.GetSoloGameBySlugOrID(ctx, gameID)
	if err != nil {
		return nil, err
	}
	title := existing.Title
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return nil, fmt.Errorf("%w: title cannot be empty", ErrInvalidValue)
		}
		title = trimmed
	}
	desc := existing.Description
	if req.Description != nil {
		desc = *req.Description
	}
	isPublished := existing.IsPublished
	if req.IsPublished != nil {
		isPublished = *req.IsPublished
	}
	lbEnabled := existing.LeaderboardEnabled
	if req.LeaderboardEnabled != nil {
		lbEnabled = *req.LeaderboardEnabled
	}
	sortOrder := existing.SortOrder
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	cfg := existing.Config
	if req.Config != nil {
		if cfg == nil {
			cfg = map[string]any{}
		}
		for k, val := range req.Config {
			cfg[k] = val
		}
	}
	cfgRaw, err := marshal(cfg)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	tag, err := s.Pool.Exec(ctx,
		`UPDATE solo_games
		 SET title=$2, description=$3, is_published=$4, leaderboard_enabled=$5, sort_order=$6, config=$7, updated_at=$8
		 WHERE id=$1`,
		existing.ID, title, desc, isPublished, lbEnabled, sortOrder, cfgRaw, now)
	if err := affected(tag, err); err != nil {
		return nil, err
	}
	return s.GetSoloGameBySlugOrID(ctx, existing.ID)
}

func (s *Store) CreateSoloRun(ctx context.Context, run *models.SoloRun) (string, error) {
	if run.ID == "" {
		run.ID = uuid.NewString()
	}
	token, hash, err := newSoloSecret()
	if err != nil {
		return "", err
	}
	snapRaw, err := marshal(run.Snapshot)
	if err != nil {
		return "", err
	}
	statsRaw, err := marshal(run.Stats)
	if err != nil {
		return "", err
	}
	if run.Stats == nil {
		statsRaw = []byte("{}")
	}
	now := time.Now().UTC()
	if run.StartedAt.IsZero() {
		run.StartedAt = now
	}
	run.UpdatedAt = now
	if run.Status == "" {
		run.Status = models.SoloRunStatusInProgress
	}
	boardKey := strings.TrimSpace(run.BoardKey)
	if boardKey == "" {
		boardKey = "default"
	}
	_, err = s.Pool.Exec(ctx,
		`INSERT INTO solo_runs (
			id, game_id, player_id, board_key, run_secret_hash, status, seed, snapshot,
			primary_value, secondary_value, stats, started_at, finished_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		run.ID, run.GameID, run.PlayerID, boardKey, hash, run.Status, run.Seed, snapRaw,
		run.PrimaryValue, run.SecondaryValue, statsRaw, run.StartedAt, run.FinishedAt, run.UpdatedAt)
	if err != nil {
		return "", translate(err)
	}
	run.RunToken = token
	return token, nil
}

func (s *Store) GetSoloRun(ctx context.Context, runID, runToken string) (*models.SoloRun, error) {
	if _, err := uuid.Parse(runID); err != nil {
		return nil, ErrNotFound
	}
	var r models.SoloRun
	var storedHash, snapRaw, statsRaw []byte
	err := s.Pool.QueryRow(ctx,
		`SELECT id::text, game_id::text, player_id::text, run_secret_hash, status, seed, snapshot,
		        primary_value, secondary_value, stats, started_at, finished_at, updated_at
		 FROM solo_runs WHERE id=$1`, runID).
		Scan(&r.ID, &r.GameID, &r.PlayerID, &storedHash, &r.Status, &r.Seed, &snapRaw,
			&r.PrimaryValue, &r.SecondaryValue, &statsRaw, &r.StartedAt, &r.FinishedAt, &r.UpdatedAt)
	if err != nil {
		return nil, translate(err)
	}
	if !verifySoloSecret(storedHash, runToken) {
		return nil, ErrUnauthorized
	}
	if err := unmarshal(snapRaw, &r.Snapshot); err != nil {
		return nil, err
	}
	if err := unmarshal(statsRaw, &r.Stats); err != nil {
		return nil, err
	}
	if r.Stats == nil {
		r.Stats = map[string]any{}
	}
	return &r, nil
}

func (s *Store) UpdateSoloRunSnapshot(ctx context.Context, runID string, snapshot models.SoloRunSnapshot, primaryValue, secondaryValue int64, stats map[string]any) error {
	snapRaw, err := marshal(snapshot)
	if err != nil {
		return err
	}
	statsRaw, err := marshal(stats)
	if err != nil {
		return err
	}
	if stats == nil {
		statsRaw = []byte("{}")
	}
	tag, err := s.Pool.Exec(ctx,
		`UPDATE solo_runs
		 SET snapshot=$2, primary_value=$3, secondary_value=$4, stats=$5, updated_at=$6
		 WHERE id=$1 AND status='in_progress'`,
		runID, snapRaw, primaryValue, secondaryValue, statsRaw, time.Now().UTC())
	return affected(tag, err)
}

func (s *Store) CompleteSoloRun(ctx context.Context, runID, status string, snapshot models.SoloRunSnapshot, primaryValue, secondaryValue int64, stats map[string]any) (bool, *int64, error) {
	if status != models.SoloRunStatusCompleted && status != models.SoloRunStatusAbandoned {
		return false, nil, fmt.Errorf("%w: invalid run status", ErrInvalidValue)
	}
	snapRaw, err := marshal(snapshot)
	if err != nil {
		return false, nil, err
	}
	statsRaw, err := marshal(stats)
	if err != nil {
		return false, nil, err
	}
	if stats == nil {
		statsRaw = []byte("{}")
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return false, nil, err
	}
	defer tx.Rollback(ctx)

	now := time.Now().UTC()
	var gameID, playerID, boardKey string
	err = tx.QueryRow(ctx,
		`UPDATE solo_runs
		 SET status=$2, snapshot=$3, primary_value=$4, secondary_value=$5, stats=$6, finished_at=$7, updated_at=$7
		 WHERE id=$1 AND status='in_progress'
		 RETURNING game_id::text, player_id::text, board_key`,
		runID, status, snapRaw, primaryValue, secondaryValue, statsRaw, now).Scan(&gameID, &playerID, &boardKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil, ErrConflict
		}
		return false, nil, translate(err)
	}
	if strings.TrimSpace(boardKey) == "" {
		boardKey = "default"
	}

	var isNewBest bool
	var rank *int64
	if status == models.SoloRunStatusCompleted {
		var leaderboardEnabled bool
		if err := tx.QueryRow(ctx, `SELECT leaderboard_enabled FROM solo_games WHERE id=$1`, gameID).Scan(&leaderboardEnabled); err != nil {
			return false, nil, translate(err)
		}
		if leaderboardEnabled {
			isNewBest, rank, err = upsertLeaderboardEntryTx(ctx, tx, gameID, boardKey, playerID, runID, primaryValue, secondaryValue, statsRaw, now)
			if err != nil {
				return false, nil, err
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return false, nil, translate(err)
	}
	return isNewBest, rank, nil
}

func upsertLeaderboardEntryTx(
	ctx context.Context,
	tx pgx.Tx,
	gameID, boardKey, playerID, runID string,
	primaryValue, secondaryValue int64,
	statsRaw []byte,
	now time.Time,
) (bool, *int64, error) {
	var displayName string
	if err := tx.QueryRow(ctx, `SELECT display_name FROM solo_players WHERE id=$1`, playerID).Scan(&displayName); err != nil {
		return false, nil, translate(err)
	}
	var bestRunID string
	upsertErr := tx.QueryRow(ctx,
		`INSERT INTO solo_leaderboard_entries (
			game_id, board_key, player_id, best_run_id, display_name, primary_value, secondary_value, stats, achieved_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (game_id, board_key, player_id) DO UPDATE SET
			best_run_id = EXCLUDED.best_run_id,
			display_name = EXCLUDED.display_name,
			primary_value = EXCLUDED.primary_value,
			secondary_value = EXCLUDED.secondary_value,
			stats = EXCLUDED.stats,
			achieved_at = EXCLUDED.achieved_at
		WHERE EXCLUDED.primary_value > solo_leaderboard_entries.primary_value
		   OR (EXCLUDED.primary_value = solo_leaderboard_entries.primary_value
		       AND EXCLUDED.secondary_value > solo_leaderboard_entries.secondary_value)
		RETURNING best_run_id::text`,
		gameID, boardKey, playerID, runID, displayName, primaryValue, secondaryValue, statsRaw, now).Scan(&bestRunID)
	var isNewBest bool
	if upsertErr == nil {
		isNewBest = bestRunID == runID
	} else if !errors.Is(upsertErr, pgx.ErrNoRows) {
		return false, nil, translate(upsertErr)
	}

	var r int64
	var rank *int64
	rankErr := tx.QueryRow(ctx,
		`SELECT rank FROM (
			SELECT player_id,
			       ROW_NUMBER() OVER (ORDER BY primary_value DESC, secondary_value DESC, achieved_at ASC) AS rank
			FROM solo_leaderboard_entries
			WHERE game_id = $1 AND board_key = $2
		) ranked
		WHERE player_id = $3`,
		gameID, boardKey, playerID).Scan(&r)
	if rankErr == nil {
		rank = &r
	} else if !errors.Is(rankErr, pgx.ErrNoRows) {
		return false, nil, translate(rankErr)
	}
	return isNewBest, rank, nil
}

// RecordBuiltinSoloRun persists a completed built-in solo run and updates the mode-scoped leaderboard.
func (s *Store) RecordBuiltinSoloRun(ctx context.Context, gameID, playerID, boardKey string, seed, primaryValue, secondaryValue int64, stats map[string]any) (bool, *int64, error) {
	if _, err := uuid.Parse(gameID); err != nil {
		return false, nil, ErrNotFound
	}
	if _, err := uuid.Parse(playerID); err != nil {
		return false, nil, ErrUnauthorized
	}
	if strings.TrimSpace(boardKey) == "" {
		boardKey = "default"
	}
	statsRaw, err := marshal(stats)
	if err != nil {
		return false, nil, err
	}
	if stats == nil {
		statsRaw = []byte("{}")
	}
	_, hash, err := newSoloSecret()
	if err != nil {
		return false, nil, err
	}

	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return false, nil, err
	}
	defer tx.Rollback(ctx)

	var leaderboardEnabled bool
	if err := tx.QueryRow(ctx, `SELECT leaderboard_enabled FROM solo_games WHERE id=$1`, gameID).Scan(&leaderboardEnabled); err != nil {
		return false, nil, translate(err)
	}

	now := time.Now().UTC()
	runID := uuid.NewString()
	_, err = tx.Exec(ctx,
		`INSERT INTO solo_runs (
			id, game_id, player_id, board_key, run_secret_hash, status, seed, snapshot,
			primary_value, secondary_value, stats, started_at, finished_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, 'completed', $6, '{}', $7, $8, $9, $10, $10, $10)`,
		runID, gameID, playerID, boardKey, hash, seed, primaryValue, secondaryValue, statsRaw, now)
	if err != nil {
		return false, nil, translate(err)
	}

	var isNewBest bool
	var rank *int64
	if leaderboardEnabled {
		isNewBest, rank, err = upsertLeaderboardEntryTx(ctx, tx, gameID, boardKey, playerID, runID, primaryValue, secondaryValue, statsRaw, now)
		if err != nil {
			return false, nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return false, nil, translate(err)
	}
	return isNewBest, rank, nil
}

func (s *Store) GetSoloLeaderboard(ctx context.Context, gameID, boardKey string, limit, offset int, callerPlayerID string) (*models.SoloLeaderboardResponse, error) {
	if strings.TrimSpace(boardKey) == "" {
		boardKey = "default"
	}
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	var total int64
	if err := s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM solo_leaderboard_entries WHERE game_id=$1 AND board_key=$2`, gameID, boardKey).Scan(&total); err != nil {
		return nil, translate(err)
	}
	rows, err := s.Pool.Query(ctx,
		`SELECT rank, game_id::text, board_key, player_id::text, best_run_id::text, display_name,
		        primary_value, secondary_value, stats, achieved_at
		 FROM (
			SELECT ROW_NUMBER() OVER (ORDER BY primary_value DESC, secondary_value DESC, achieved_at ASC) AS rank,
			       game_id, board_key, player_id, best_run_id, display_name, primary_value, secondary_value, stats, achieved_at
			FROM solo_leaderboard_entries
			WHERE game_id = $1 AND board_key = $2
		 ) ranked
		 ORDER BY rank ASC
		 LIMIT $3 OFFSET $4`,
		gameID, boardKey, limit, offset)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()

	entries := []models.SoloLeaderboardEntry{}
	for rows.Next() {
		var e models.SoloLeaderboardEntry
		var statsRaw []byte
		if err := rows.Scan(&e.Rank, &e.GameID, &e.BoardKey, &e.PlayerID, &e.BestRunID, &e.DisplayName,
			&e.PrimaryValue, &e.SecondaryValue, &statsRaw, &e.AchievedAt); err != nil {
			return nil, translate(err)
		}
		if err := unmarshal(statsRaw, &e.Stats); err != nil {
			return nil, err
		}
		if e.Stats == nil {
			e.Stats = map[string]any{}
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	resp := &models.SoloLeaderboardResponse{
		BoardKey: boardKey,
		Entries:  entries,
		Total:    total,
		Limit:    limit,
		Offset:   offset,
	}

	if callerPlayerID != "" {
		if _, parseErr := uuid.Parse(callerPlayerID); parseErr == nil {
			var e models.SoloLeaderboardEntry
			var statsRaw []byte
			err := s.Pool.QueryRow(ctx,
				`SELECT rank, game_id::text, board_key, player_id::text, best_run_id::text, display_name,
				        primary_value, secondary_value, stats, achieved_at
				 FROM (
					SELECT ROW_NUMBER() OVER (ORDER BY primary_value DESC, secondary_value DESC, achieved_at ASC) AS rank,
					       game_id, board_key, player_id, best_run_id, display_name, primary_value, secondary_value, stats, achieved_at
					FROM solo_leaderboard_entries
					WHERE game_id = $1 AND board_key = $2
				 ) ranked
				 WHERE player_id = $3`,
				gameID, boardKey, callerPlayerID).
				Scan(&e.Rank, &e.GameID, &e.BoardKey, &e.PlayerID, &e.BestRunID, &e.DisplayName,
					&e.PrimaryValue, &e.SecondaryValue, &statsRaw, &e.AchievedAt)
			if err == nil {
				if unmarshalErr := unmarshal(statsRaw, &e.Stats); unmarshalErr != nil {
					return nil, unmarshalErr
				}
				if e.Stats == nil {
					e.Stats = map[string]any{}
				}
				resp.CallerEntry = &e
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return nil, translate(err)
			}
		}
	}

	return resp, nil
}

func (s *Store) ResetSoloLeaderboard(ctx context.Context, gameID, boardKey string) error {
	if _, err := s.GetSoloGameBySlugOrID(ctx, gameID); err != nil {
		return err
	}
	var err error
	if strings.TrimSpace(boardKey) == "" {
		_, err = s.Pool.Exec(ctx, `DELETE FROM solo_leaderboard_entries WHERE game_id=$1`, gameID)
	} else {
		_, err = s.Pool.Exec(ctx, `DELETE FROM solo_leaderboard_entries WHERE game_id=$1 AND board_key=$2`, gameID, boardKey)
	}
	return translate(err)
}

func (s *Store) DeleteSoloLeaderboardEntry(ctx context.Context, gameID, boardKey, playerID string) error {
	if _, err := uuid.Parse(playerID); err != nil {
		return ErrNotFound
	}
	if strings.TrimSpace(boardKey) == "" {
		tag, err := s.Pool.Exec(ctx, `DELETE FROM solo_leaderboard_entries WHERE game_id=$1 AND player_id=$2`, gameID, playerID)
		return affected(tag, err)
	}
	tag, err := s.Pool.Exec(ctx, `DELETE FROM solo_leaderboard_entries WHERE game_id=$1 AND board_key=$2 AND player_id=$3`, gameID, boardKey, playerID)
	return affected(tag, err)
}

// PruneAbandonedSoloRuns removes in-progress solo runs whose updated_at is older than olderThan.
func (s *Store) PruneAbandonedSoloRuns(ctx context.Context, olderThan time.Duration) error {
	if olderThan <= 0 {
		olderThan = 24 * time.Hour
	}
	cutoff := time.Now().UTC().Add(-olderThan)
	_, err := s.Pool.Exec(ctx, `DELETE FROM solo_runs WHERE status=$1 AND updated_at < $2`, models.SoloRunStatusInProgress, cutoff)
	return translate(err)
}
