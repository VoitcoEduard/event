package loadguard

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	DefaultMaxInFlightRequests = 80
	DefaultMaxWSClients        = 600
	DefaultMaxActiveSessions   = 25
	DefaultMaxDBPoolUtilPct    = 85
	DefaultMaxGoroutines       = 2000
	DefaultRetryAfterSeconds   = 15

	BusyCode    = "service_busy"
	BusyMessage = "Sorry, the service is currently busy. Please try again in a moment."
)

// Config controls when new game starts are shed with 503 Service Unavailable.
// Any individual numeric threshold <= 0 disables that specific check.
type Config struct {
	Enabled             bool
	MaxInFlightRequests int
	MaxWSClients        int
	MaxActiveSessions   int
	MaxDBPoolUtilPct    int
	MaxGoroutines       int
	RetryAfterSeconds   int
}

// DefaultConfig returns conservative single-node defaults suitable for a NAS
// or small VM so active games stay responsive under load bursts.
func DefaultConfig() Config {
	return Config{
		Enabled:             true,
		MaxInFlightRequests: DefaultMaxInFlightRequests,
		MaxWSClients:        DefaultMaxWSClients,
		MaxActiveSessions:   DefaultMaxActiveSessions,
		MaxDBPoolUtilPct:    DefaultMaxDBPoolUtilPct,
		MaxGoroutines:       DefaultMaxGoroutines,
		RetryAfterSeconds:   DefaultRetryAfterSeconds,
	}
}

// ConfigFromEnv loads thresholds from environment variables, falling back to
// DefaultConfig() for any unset or invalid value.
func ConfigFromEnv() Config {
	cfg := DefaultConfig()
	if raw := strings.TrimSpace(os.Getenv("LOAD_GUARD_ENABLED")); raw != "" {
		switch strings.ToLower(raw) {
		case "0", "false", "no", "off":
			cfg.Enabled = false
		case "1", "true", "yes", "on":
			cfg.Enabled = true
		}
	}
	cfg.MaxInFlightRequests = envInt("LOAD_MAX_INFLIGHT_REQUESTS", cfg.MaxInFlightRequests)
	cfg.MaxWSClients = envInt("LOAD_MAX_WS_CLIENTS", cfg.MaxWSClients)
	cfg.MaxActiveSessions = envInt("LOAD_MAX_ACTIVE_SESSIONS", cfg.MaxActiveSessions)
	cfg.MaxDBPoolUtilPct = envInt("LOAD_MAX_DB_POOL_UTIL_PCT", cfg.MaxDBPoolUtilPct)
	cfg.MaxGoroutines = envInt("LOAD_MAX_GOROUTINES", cfg.MaxGoroutines)
	cfg.RetryAfterSeconds = envInt("LOAD_RETRY_AFTER_SECONDS", cfg.RetryAfterSeconds)
	if cfg.RetryAfterSeconds <= 0 {
		cfg.RetryAfterSeconds = DefaultRetryAfterSeconds
	}
	return cfg
}

func envInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

// HubStats summarizes real-time WebSocket and active game load.
type HubStats struct {
	WSClients                int `json:"wsClients"`
	ActiveQuizSessions       int `json:"activeQuizSessions"`
	ActiveSimpleQuizSessions int `json:"activeSimpleQuizSessions"`
}

// DBPoolStats summarizes PostgreSQL pool utilization.
type DBPoolStats struct {
	AcquiredConns int32 `json:"acquiredConns"`
	MaxConns      int32 `json:"maxConns"`
}

// Snapshot is a point-in-time view of service load and admission state.
type Snapshot struct {
	Enabled                  bool   `json:"enabled"`
	Busy                     bool   `json:"busy"`
	Reason                   string `json:"reason,omitempty"`
	RetryAfterSeconds        int    `json:"retryAfterSeconds"`
	InFlightRequests         int64  `json:"inFlightRequests"`
	WSClients                int    `json:"wsClients"`
	ActiveQuizSessions       int    `json:"activeQuizSessions"`
	ActiveSimpleQuizSessions int    `json:"activeSimpleQuizSessions"`
	ActiveSessions           int    `json:"activeSessions"`
	DBAcquiredConns          int32  `json:"dbAcquiredConns"`
	DBMaxConns               int32  `json:"dbMaxConns"`
	DBPoolUtilPct            int    `json:"dbPoolUtilPct"`
	Goroutines               int    `json:"goroutines"`
}

// Guard tracks lightweight runtime load signals and decides whether new games
// may start.
type Guard struct {
	cfg           Config
	inFlight      atomic.Int64
	hubStats      func() HubStats
	dbPoolStats   func() DBPoolStats
	goroutineFunc func() int
	nowFunc       func() time.Time

	warnMu   sync.Mutex
	lastWarn time.Time
}

// New constructs a Guard with optional hub and database stat providers.
func New(cfg Config, hubStats func() HubStats, dbPoolStats func() DBPoolStats) *Guard {
	if cfg.RetryAfterSeconds <= 0 {
		cfg.RetryAfterSeconds = DefaultRetryAfterSeconds
	}
	return &Guard{
		cfg:           cfg,
		hubStats:      hubStats,
		dbPoolStats:   dbPoolStats,
		goroutineFunc: runtime.NumGoroutine,
		nowFunc:       time.Now,
	}
}

// Middleware tracks short-lived in-flight HTTP requests while ignoring
// long-lived WebSocket and SSE streams (which are accounted for separately).
func (g *Guard) Middleware(next http.Handler) http.Handler {
	if g == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isLongLivedStream(r) {
			next.ServeHTTP(w, r)
			return
		}
		g.inFlight.Add(1)
		defer g.inFlight.Add(-1)
		next.ServeHTTP(w, r)
	})
}

func isLongLivedStream(r *http.Request) bool {
	if r == nil || r.URL == nil {
		return false
	}
	path := r.URL.Path
	if path == "/ws" || strings.HasSuffix(path, "/screen-stream") || strings.HasSuffix(path, "/teams/stream") {
		return true
	}
	if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return true
	}
	return false
}

// Snapshot collects current load signals and evaluates whether the service is busy.
func (g *Guard) Snapshot() Snapshot {
	if g == nil {
		return Snapshot{Enabled: false, RetryAfterSeconds: DefaultRetryAfterSeconds}
	}
	snap := Snapshot{
		Enabled:           g.cfg.Enabled,
		RetryAfterSeconds: g.cfg.RetryAfterSeconds,
		InFlightRequests:  g.inFlight.Load(),
	}
	if g.goroutineFunc != nil {
		snap.Goroutines = g.goroutineFunc()
	}
	if g.hubStats != nil {
		hs := g.hubStats()
		snap.WSClients = hs.WSClients
		snap.ActiveQuizSessions = hs.ActiveQuizSessions
		snap.ActiveSimpleQuizSessions = hs.ActiveSimpleQuizSessions
		snap.ActiveSessions = hs.ActiveQuizSessions + hs.ActiveSimpleQuizSessions
	}
	if g.dbPoolStats != nil {
		ds := g.dbPoolStats()
		snap.DBAcquiredConns = ds.AcquiredConns
		snap.DBMaxConns = ds.MaxConns
		if ds.MaxConns > 0 {
			snap.DBPoolUtilPct = int((int64(ds.AcquiredConns) * 100) / int64(ds.MaxConns))
		}
	}

	if !g.cfg.Enabled {
		return snap
	}
	if g.cfg.MaxInFlightRequests > 0 && snap.InFlightRequests >= int64(g.cfg.MaxInFlightRequests) {
		snap.Busy = true
		snap.Reason = "http_inflight"
		return snap
	}
	if g.cfg.MaxWSClients > 0 && snap.WSClients >= g.cfg.MaxWSClients {
		snap.Busy = true
		snap.Reason = "ws_clients"
		return snap
	}
	if g.cfg.MaxActiveSessions > 0 && snap.ActiveSessions >= g.cfg.MaxActiveSessions {
		snap.Busy = true
		snap.Reason = "active_sessions"
		return snap
	}
	if g.cfg.MaxDBPoolUtilPct > 0 && snap.DBMaxConns > 0 && snap.DBPoolUtilPct >= g.cfg.MaxDBPoolUtilPct {
		snap.Busy = true
		snap.Reason = "db_pool"
		return snap
	}
	if g.cfg.MaxGoroutines > 0 && snap.Goroutines >= g.cfg.MaxGoroutines {
		snap.Busy = true
		snap.Reason = "goroutines"
		return snap
	}
	return snap
}

// AllowGameStart returns true if a new game can be started right now.
// When false, it returns the limiting reason and a Retry-After hint in seconds.
func (g *Guard) AllowGameStart() (bool, string, int) {
	if g == nil {
		return true, "", 0
	}
	snap := g.Snapshot()
	if !snap.Busy {
		return true, "", 0
	}
	g.logRejectionThrottled(snap)
	return false, snap.Reason, snap.RetryAfterSeconds
}

func (g *Guard) logRejectionThrottled(snap Snapshot) {
	now := g.nowFunc()
	g.warnMu.Lock()
	shouldLog := now.Sub(g.lastWarn) >= 10*time.Second
	if shouldLog {
		g.lastWarn = now
	}
	g.warnMu.Unlock()
	if shouldLog {
		slog.Warn(
			"service busy: rejecting new game start",
			"reason", snap.Reason,
			"inFlightRequests", snap.InFlightRequests,
			"wsClients", snap.WSClients,
			"activeSessions", snap.ActiveSessions,
			"dbPoolUtilPct", snap.DBPoolUtilPct,
			"goroutines", snap.Goroutines,
		)
	}
}

// WriteBusyResponse sends a standard 503 JSON payload with Retry-After header.
func WriteBusyResponse(w http.ResponseWriter, retryAfter int) {
	if retryAfter <= 0 {
		retryAfter = DefaultRetryAfterSeconds
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":      BusyCode,
		"message":    BusyMessage,
		"retryAfter": retryAfter,
	})
}
