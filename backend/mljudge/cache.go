package mljudge

import (
	"context"
	"sync"
)

const defaultMemoryCacheCapacity = 2048

// CacheEntry represents a persisted or in-memory ML judgment result.
type CacheEntry struct {
	CacheKey     string   `json:"cacheKey"`
	GameSlug     string   `json:"gameSlug"`
	ItemID       string   `json:"itemId"`
	Lang         string   `json:"lang"`
	NormInput    string   `json:"normInput"`
	Provider     string   `json:"provider"`
	JudgeTier    string   `json:"judgeTier"`
	Verdict      string   `json:"verdict"`
	MatchedIndex int      `json:"matchedIndex"`
	IsNovel      bool     `json:"isNovel"`
	IsInjection  bool     `json:"isInjection"`
	Feedback     string   `json:"feedback"`
	Refs         []string `json:"refs"`
}

// CacheStore persists ML judge results across server restarts (implemented by postgres.Store).
type CacheStore interface {
	GetMLJudgeCache(ctx context.Context, cacheKey string) (*CacheEntry, bool, error)
	UpsertMLJudgeCache(ctx context.Context, entry CacheEntry) error
}

// TieredCache combines a bounded in-memory FIFO cache with an optional persistent CacheStore.
type TieredCache struct {
	mu         sync.Mutex
	mem        map[string]CacheEntry
	order      []string
	maxEntries int
	store      CacheStore
}

// NewTieredCache constructs a TieredCache backed by an optional CacheStore (nil for memory-only).
func NewTieredCache(store CacheStore) *TieredCache {
	return &TieredCache{
		mem:        make(map[string]CacheEntry),
		maxEntries: defaultMemoryCacheCapacity,
		store:      store,
	}
}

// Get checks in-memory cache first, then the persistent store if configured.
func (c *TieredCache) Get(ctx context.Context, key string) (CacheEntry, bool) {
	if c == nil || key == "" {
		return CacheEntry{}, false
	}
	c.mu.Lock()
	entry, ok := c.mem[key]
	c.mu.Unlock()
	if ok {
		return entry, true
	}

	if c.store != nil {
		if dbEntry, found, err := c.store.GetMLJudgeCache(ctx, key); err == nil && found && dbEntry != nil {
			c.putMem(key, *dbEntry)
			return *dbEntry, true
		}
	}
	return CacheEntry{}, false
}

// Put writes entry to both the in-memory cache and persistent store (best-effort on DB errors).
func (c *TieredCache) Put(ctx context.Context, entry CacheEntry) {
	if c == nil || entry.CacheKey == "" {
		return
	}
	c.putMem(entry.CacheKey, entry)
	if c.store != nil {
		_ = c.store.UpsertMLJudgeCache(ctx, entry)
	}
}

func (c *TieredCache) putMem(key string, entry CacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.mem[key]; exists {
		c.mem[key] = entry
		return
	}
	if len(c.order) >= c.maxEntries && len(c.order) > 0 {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.mem, oldest)
	}
	c.mem[key] = entry
	c.order = append(c.order, key)
}
