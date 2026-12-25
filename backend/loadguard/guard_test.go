package loadguard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuardThresholds(t *testing.T) {
	t.Run("allows when under all thresholds", func(t *testing.T) {
		g := New(DefaultConfig(),
			func() HubStats { return HubStats{WSClients: 10, ActiveQuizSessions: 1, ActiveSimpleQuizSessions: 1} },
			func() DBPoolStats { return DBPoolStats{AcquiredConns: 2, MaxConns: 20} },
		)
		g.goroutineFunc = func() int { return 50 }

		ok, reason, retry := g.AllowGameStart()
		if !ok || reason != "" || retry != 0 {
			t.Fatalf("got (%v, %q, %d), want (true, \"\", 0)", ok, reason, retry)
		}
	})

	t.Run("rejects on active sessions cap", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.MaxActiveSessions = 5
		g := New(cfg,
			func() HubStats { return HubStats{ActiveQuizSessions: 3, ActiveSimpleQuizSessions: 2} },
			nil,
		)
		g.goroutineFunc = func() int { return 50 }

		ok, reason, retry := g.AllowGameStart()
		if ok || reason != "active_sessions" || retry != DefaultRetryAfterSeconds {
			t.Fatalf("got (%v, %q, %d), want (false, active_sessions, %d)", ok, reason, retry, DefaultRetryAfterSeconds)
		}
	})

	t.Run("rejects on ws clients cap", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.MaxWSClients = 100
		g := New(cfg,
			func() HubStats { return HubStats{WSClients: 100} },
			nil,
		)
		g.goroutineFunc = func() int { return 50 }

		ok, reason, _ := g.AllowGameStart()
		if ok || reason != "ws_clients" {
			t.Fatalf("got (%v, %q), want (false, ws_clients)", ok, reason)
		}
	})

	t.Run("rejects on db pool utilization cap", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.MaxDBPoolUtilPct = 80
		g := New(cfg, nil, func() DBPoolStats { return DBPoolStats{AcquiredConns: 16, MaxConns: 20} })
		g.goroutineFunc = func() int { return 50 }

		ok, reason, _ := g.AllowGameStart()
		if ok || reason != "db_pool" {
			t.Fatalf("got (%v, %q), want (false, db_pool)", ok, reason)
		}
	})

	t.Run("rejects on goroutines cap", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.MaxGoroutines = 500
		g := New(cfg, nil, nil)
		g.goroutineFunc = func() int { return 500 }

		ok, reason, _ := g.AllowGameStart()
		if ok || reason != "goroutines" {
			t.Fatalf("got (%v, %q), want (false, goroutines)", ok, reason)
		}
	})

	t.Run("disabled guard always allows", func(t *testing.T) {
		cfg := DefaultConfig()
		cfg.Enabled = false
		cfg.MaxActiveSessions = 1
		g := New(cfg, func() HubStats { return HubStats{ActiveQuizSessions: 99} }, nil)

		ok, reason, _ := g.AllowGameStart()
		if !ok || reason != "" {
			t.Fatalf("disabled guard rejected: (%v, %q)", ok, reason)
		}
	})
}

func TestGuardMiddlewareTracksShortRequestsOnly(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxInFlightRequests = 1
	g := New(cfg, nil, nil)
	g.goroutineFunc = func() int { return 10 }

	var seenInFlightDuringAPI int64
	var seenInFlightDuringWS int64
	handler := g.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws" {
			seenInFlightDuringWS = g.Snapshot().InFlightRequests
		} else {
			seenInFlightDuringAPI = g.Snapshot().InFlightRequests
			if ok, reason, _ := g.AllowGameStart(); ok || reason != "http_inflight" {
				t.Errorf("expected http_inflight rejection inside handler, got (%v, %q)", ok, reason)
			}
		}
		w.WriteHeader(http.StatusOK)
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/quick-games/t1/launch", nil))
	if seenInFlightDuringAPI != 1 {
		t.Fatalf("expected 1 in-flight during API call, got %d", seenInFlightDuringAPI)
	}
	if g.Snapshot().InFlightRequests != 0 {
		t.Fatalf("expected 0 in-flight after API call, got %d", g.Snapshot().InFlightRequests)
	}

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/ws", nil))
	if seenInFlightDuringWS != 0 {
		t.Fatalf("expected /ws to be excluded from HTTP in-flight count, got %d", seenInFlightDuringWS)
	}
}

func TestWriteBusyResponse(t *testing.T) {
	w := httptest.NewRecorder()
	WriteBusyResponse(w, 20)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
	if got := w.Header().Get("Retry-After"); got != "20" {
		t.Fatalf("Retry-After = %q, want 20", got)
	}
	var payload map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if payload["error"] != BusyCode {
		t.Fatalf("error = %v, want %q", payload["error"], BusyCode)
	}
	if payload["message"] != BusyMessage {
		t.Fatalf("message = %v, want %q", payload["message"], BusyMessage)
	}
}
