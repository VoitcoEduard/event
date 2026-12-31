package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/handlers"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/models"
)

func TestRoutePatterns(t *testing.T) {
	mux := http.NewServeMux()
	registerRoutes(mux, handlers.New(handlers.Dependencies{}))

	tests := []struct {
		method, path, pattern string
	}{
		{"GET", "/ws", "GET /ws"},
		{"POST", "/events/connect", "POST /events/connect"},
		{"GET", "/events/e1", "GET /events/{eventID}"},
		{"POST", "/events/e1/participants/p1/recovery", "POST /events/{eventID}/participants/{participantID}/recovery"},
		{"POST", "/events/e1/participants/relink", "POST /events/{eventID}/participants/relink"},
		{"POST", "/events/e1/participants/relink/claim", "POST /events/{eventID}/participants/relink/claim"},
		{"POST", "/events/recovery/redeem", "POST /events/recovery/redeem"},
		{"PUT", "/events/e1/modules/m1/responses/r1", "PUT /events/{eventID}/modules/{moduleID}/responses/{responseID}"},
		{"POST", "/events/e1/modules/m1/quiz/start", "POST /events/{eventID}/modules/{moduleID}/quiz/start"},
		{"GET", "/media/m1/file", "GET /media/{mediaID}/file"},
		{"DELETE", "/templates/t1", "DELETE /templates/{templateID}"},
		{"POST", "/templates/t1/duplicate", "POST /templates/{templateID}/duplicate"},
		{"GET", "/quick-games/active", "GET /quick-games/active"},
		{"POST", "/quick-games/t1/launch", "POST /quick-games/{templateID}/launch"},
		{"POST", "/quick-games/e1/end", "POST /quick-games/{eventID}/end"},
		{"GET", "/solo/builtin/odd-one-out/meta", "GET /solo/builtin/{slug}/meta"},
		{"POST", "/solo/builtin/odd-one-out/sessions", "POST /solo/builtin/{slug}/sessions"},
		{"POST", "/solo/builtin/odd-one-out/sessions/s1/hint", "POST /solo/builtin/{slug}/sessions/{sessionID}/hint"},
		{"POST", "/solo/builtin/odd-one-out/sessions/s1/answer", "POST /solo/builtin/{slug}/sessions/{sessionID}/answer"},
		{"POST", "/solo/builtin/scripture-slip/sessions/s1/finish", "POST /solo/builtin/{slug}/sessions/{sessionID}/finish"},
		{"POST", "/solo/builtin/scripture-slip/sessions/s1/claim", "POST /solo/builtin/{slug}/sessions/{sessionID}/claim"},
		{"GET", "/benchmark/metrics", "GET /benchmark/metrics"},
		{"GET", "/benchmark/sandbox", "GET /benchmark/sandbox"},
		{"POST", "/benchmark/sandbox", "POST /benchmark/sandbox"},
		{"POST", "/benchmark/sandbox/e1/action", "POST /benchmark/sandbox/{eventID}/action"},
		{"DELETE", "/benchmark/sandbox/e1", "DELETE /benchmark/sandbox/{eventID}"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			_, pattern := mux.Handler(httptest.NewRequest(tt.method, tt.path, nil))
			if pattern != tt.pattern {
				t.Fatalf("matched %q, want %q", pattern, tt.pattern)
			}
		})
	}

	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("PATCH", "/events/e1/modules/m1", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("unsupported method status = %d, want 405", w.Code)
	}
}

func TestRoutesUseTheirInjectedQuizHub(t *testing.T) {
	firstHub := hub.NewQuizHub(hub.Dependencies{})
	firstHub.CreateSession("quiz-1", "event-1")
	secondHub := hub.NewQuizHub(hub.Dependencies{})

	for _, tt := range []struct {
		name string
		hub  *hub.QuizHub
		want string
	}{
		{name: "first", hub: firstHub, want: "lobby"},
		{name: "second", hub: secondHub, want: "inactive"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			registerRoutes(mux, handlers.New(handlers.Dependencies{QuizHub: tt.hub}))
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/events/event-1/modules/quiz-1/quiz/state", nil))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", w.Code)
			}
			var session models.QuizSession
			if err := json.Unmarshal(w.Body.Bytes(), &session); err != nil {
				t.Fatal(err)
			}
			if session.State != tt.want {
				t.Fatalf("state = %q, want %q", session.State, tt.want)
			}
		})
	}
}

func TestAppHandlerKeepsAPIErrorsOutOfSPA(t *testing.T) {
	api := http.NewServeMux()
	api.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	spa := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	app := appHandler(api, spa)
	for _, tt := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/events", http.StatusNoContent},
		{http.MethodPost, "/events", http.StatusMethodNotAllowed},
		{"GET", "/events/missing", http.StatusNotFound},
		{"GET", "/benchmark/metrics", http.StatusNotFound},
		{"GET", "/admin", http.StatusOK},
		{"GET", "/admin/benchmark", http.StatusOK},
	} {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
		if w.Code != tt.want {
			t.Errorf("%s %s: status = %d, want %d", tt.method, tt.path, w.Code, tt.want)
		}
	}
}

func TestRouteRoleMatrix(t *testing.T) {
	table := routeTable(handlers.New(handlers.Dependencies{}))
	got := make(map[string]string, len(table))
	for _, route := range table {
		if _, duplicate := got[route.pattern]; duplicate {
			t.Fatalf("duplicate route pattern %q", route.pattern)
		}
		got[route.pattern] = route.minRole
	}

	hostRoutes := []string{
		"PUT /events/{eventID}/screen-state",
		"GET /events/{eventID}/participants",
		"POST /events/{eventID}/participants/{participantID}/recovery",
		"POST /events/{eventID}/participants/relink",
		"PUT /events/{eventID}/modules/{moduleID}/status",
		"GET /events/{eventID}/modules/{moduleID}/responses",
		"PUT /events/{eventID}/modules/{moduleID}/responses/{responseID}",
		"PUT /events/{eventID}/modules/{moduleID}/quiz-scores/{userID}",
		"POST /events/{eventID}/modules/{moduleID}/quiz/start",
		"POST /events/{eventID}/modules/{moduleID}/quiz/next",
		"POST /events/{eventID}/modules/{moduleID}/quiz/reset",
		"GET /quick-games/active",
		"POST /quick-games/{templateID}/launch",
		"POST /quick-games/{eventID}/end",
		"GET /templates",
		"POST /templates",
		"POST /templates/{templateID}/duplicate",
		"PUT /templates/{templateID}",
		"DELETE /templates/{templateID}",
		"POST /media/upload",
		"GET /media/{mediaID}",
	}
	for _, pattern := range hostRoutes {
		if got[pattern] != auth.RoleHost {
			t.Errorf("%s: minRole = %q, want %q", pattern, got[pattern], auth.RoleHost)
		}
	}

	adminRoutes := []string{
		"GET /events",
		"POST /events",
		"PUT /events/{eventID}",
		"DELETE /events/{eventID}",
		"PUT /events/{eventID}/status",
		"PUT /events/{eventID}/screensaver",
		"PUT /events/{eventID}/slides",
		"GET /events/{eventID}/timers",
		"PUT /events/{eventID}/timers",
		"POST /events/{eventID}/timer/action",
		"GET /events/{eventID}/teams",
		"GET /events/{eventID}/modules/{moduleID}/teams/admin",
		"POST /events/{eventID}/modules/{moduleID}/teams/actions",
		"GET /events/{eventID}/scores",
		"PUT /events/{eventID}/modules/{moduleID}/manual-score-target",
		"PUT /events/{eventID}/modules/{moduleID}/manual-scores/{target}/{targetID}",
		"POST /events/{eventID}/modules",
		"PUT /events/{eventID}/modules/{moduleID}",
		"DELETE /events/{eventID}/modules/{moduleID}",
		"PUT /events/{eventID}/modules/{moduleID}/publish",
		"PUT /events/{eventID}/modules/{moduleID}/quiz/questions",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/launch",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/open",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/lock",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/next",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/end-answering",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/resume",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/reveal",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/publish",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/update-published",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/complete",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/reset",
		"PUT /events/{eventID}/modules/{moduleID}/simple-quiz/players/{playerID}/participant",
		"POST /events/{eventID}/modules/{moduleID}/simple-quiz/judge-token/rotate",
		"POST /screensavers",
		"DELETE /screensavers/{screensaverID}",
		"POST /tracks",
		"DELETE /tracks/{trackID}",
		"DELETE /media/{mediaID}",
		"GET /solo/admin/games",
		"PUT /solo/admin/games/{gameID}",
		"GET /solo/admin/games/{gameID}/leaderboard",
		"DELETE /solo/admin/games/{gameID}/leaderboard",
		"DELETE /solo/admin/games/{gameID}/leaderboard/{playerID}",
		"GET /benchmark/metrics",
		"GET /benchmark/sandbox",
		"POST /benchmark/sandbox",
		"POST /benchmark/sandbox/{eventID}/action",
		"DELETE /benchmark/sandbox/{eventID}",
	}
	for _, pattern := range adminRoutes {
		if got[pattern] != auth.RoleAdmin {
			t.Errorf("%s: minRole = %q, want %q", pattern, got[pattern], auth.RoleAdmin)
		}
	}

	publicRoutes := []string{
		"GET /events/{eventID}",
		"POST /events/{eventID}/participants/relink/claim",
		"POST /events/recovery/redeem",
		"GET /events/{eventID}/screen-state",
		"GET /events/{eventID}/slides",
		"GET /events/{eventID}/modules/{moduleID}",
		"GET /events/{eventID}/modules/{moduleID}/quiz/state",
		"GET /events/{eventID}/modules/{moduleID}/quiz/results",
		"GET /events/{eventID}/modules/{moduleID}/simple-quiz/state",
		"POST /events/{eventID}/modules/{moduleID}/teams/role",
		"GET /events/{eventID}/modules/{moduleID}/supply-hunt/player-scans",
		"POST /events/{eventID}/modules/{moduleID}/supply-hunt/player-scan",
		"GET /screensavers",
		"GET /tracks",
		"GET /media/{mediaID}/file",
		"GET /solo/games",
		"POST /solo/players",
	}
	for _, pattern := range publicRoutes {
		if got[pattern] != "" {
			t.Errorf("%s: minRole = %q, want public", pattern, got[pattern])
		}
	}

	// Every gated route must reference a known role constant.
	for pattern, minRole := range got {
		if minRole != "" && minRole != auth.RoleHost && minRole != auth.RoleAdmin {
			t.Errorf("%s: unknown minRole %q", pattern, minRole)
		}
	}
}
