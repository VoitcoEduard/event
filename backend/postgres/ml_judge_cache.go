package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/user/go-expo-sample/backend/mljudge"
)

// GetMLJudgeCache fetches a cached ML judge entry and bumps its hit counter on hit.
func (s *Store) GetMLJudgeCache(ctx context.Context, cacheKey string) (*mljudge.CacheEntry, bool, error) {
	if s == nil || s.Pool == nil || cacheKey == "" {
		return nil, false, nil
	}
	var entry mljudge.CacheEntry
	var refsRaw []byte
	err := s.Pool.QueryRow(ctx,
		`UPDATE ml_judge_cache
		 SET hit_count = hit_count + 1, last_hit_at = $2
		 WHERE cache_key = $1
		 RETURNING cache_key, game_slug, item_id, lang, norm_input, provider, judge_tier,
		           verdict, matched_index, is_novel, is_injection, feedback, refs`,
		cacheKey, time.Now().UTC(),
	).Scan(
		&entry.CacheKey, &entry.GameSlug, &entry.ItemID, &entry.Lang, &entry.NormInput,
		&entry.Provider, &entry.JudgeTier, &entry.Verdict, &entry.MatchedIndex,
		&entry.IsNovel, &entry.IsInjection, &entry.Feedback, &refsRaw,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, translate(err)
	}
	if len(refsRaw) > 0 {
		_ = json.Unmarshal(refsRaw, &entry.Refs)
	}
	return &entry, true, nil
}

// UpsertMLJudgeCache inserts or refreshes a cached ML judge result.
func (s *Store) UpsertMLJudgeCache(ctx context.Context, entry mljudge.CacheEntry) error {
	if s == nil || s.Pool == nil || entry.CacheKey == "" {
		return nil
	}
	refsRaw, err := json.Marshal(entry.Refs)
	if err != nil {
		refsRaw = []byte("[]")
	}
	if entry.Refs == nil {
		refsRaw = []byte("[]")
	}
	now := time.Now().UTC()
	_, err = s.Pool.Exec(ctx,
		`INSERT INTO ml_judge_cache (
			cache_key, game_slug, item_id, lang, norm_input, provider, judge_tier,
			verdict, matched_index, is_novel, is_injection, feedback, refs, hit_count, created_at, last_hit_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, 1, $14, $14)
		ON CONFLICT (cache_key) DO UPDATE SET
			provider = EXCLUDED.provider,
			judge_tier = EXCLUDED.judge_tier,
			verdict = EXCLUDED.verdict,
			matched_index = EXCLUDED.matched_index,
			is_novel = EXCLUDED.is_novel,
			is_injection = EXCLUDED.is_injection,
			feedback = EXCLUDED.feedback,
			refs = EXCLUDED.refs,
			hit_count = ml_judge_cache.hit_count + 1,
			last_hit_at = EXCLUDED.last_hit_at`,
		entry.CacheKey, entry.GameSlug, entry.ItemID, entry.Lang, entry.NormInput,
		entry.Provider, entry.JudgeTier, entry.Verdict, entry.MatchedIndex,
		entry.IsNovel, entry.IsInjection, entry.Feedback, refsRaw, now,
	)
	return translate(err)
}
