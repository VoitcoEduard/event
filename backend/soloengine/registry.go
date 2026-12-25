package soloengine

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
)

// BuiltinMeta describes a built-in solo game for database seeding and hub hydration.
type BuiltinMeta struct {
	Slug               string
	GameType           string
	DefaultTitle       string
	DefaultDescription string
	SortOrder          int
	DefaultBoards      []string
	ItemCount          int
}

// ClaimPayload holds server-verified final run metrics for leaderboard recording.
type ClaimPayload struct {
	BoardKey       string
	PrimaryValue   int64
	SecondaryValue int64
	Stats          map[string]any
	Seed           int64
}

// BuiltinGame is the unified contract implemented by every built-in solo game.
type BuiltinGame interface {
	Definition() BuiltinMeta
	Meta(lang string, extra map[string]string) (any, error)
	CreateSession(ctx context.Context, rawReq json.RawMessage) (sessionID, token string, resp any, err error)
	UseHint(ctx context.Context, sessionID, token string, rawReq json.RawMessage) (resp any, err error)
	SubmitAnswer(ctx context.Context, sessionID, token string, rawReq json.RawMessage) (resp any, claim *ClaimPayload, err error)
	FinishSession(ctx context.Context, sessionID, token string) (resp any, claim *ClaimPayload, err error)
	ExtractClaim(sessionID, token string) (*ClaimPayload, error)
	MarkClaimed(sessionID, token string) bool
	UnmarkClaimed(sessionID, token string)
}

// Registry holds all registered built-in solo games keyed by slug.
type Registry struct {
	mu    sync.RWMutex
	games map[string]BuiltinGame
}

// NewRegistry constructs an empty Registry.
func NewRegistry() *Registry {
	return &Registry{
		games: make(map[string]BuiltinGame),
	}
}

// Register adds a BuiltinGame to the registry under its Definition().Slug.
func (r *Registry) Register(game BuiltinGame) {
	if r == nil || game == nil {
		return
	}
	def := game.Definition()
	r.mu.Lock()
	r.games[def.Slug] = game
	r.mu.Unlock()
}

// Get returns the registered BuiltinGame for slug.
func (r *Registry) Get(slug string) (BuiltinGame, bool) {
	if r == nil {
		return nil, false
	}
	r.mu.RLock()
	g, ok := r.games[slug]
	r.mu.RUnlock()
	return g, ok
}

// List returns all registered BuiltinGames sorted by SortOrder ascending.
func (r *Registry) List() []BuiltinGame {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	out := make([]BuiltinGame, 0, len(r.games))
	for _, g := range r.games {
		out = append(out, g)
	}
	r.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		di, dj := out[i].Definition(), out[j].Definition()
		if di.SortOrder != dj.SortOrder {
			return di.SortOrder < dj.SortOrder
		}
		return di.Slug < dj.Slug
	})
	return out
}
