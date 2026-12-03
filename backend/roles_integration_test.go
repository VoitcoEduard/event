//go:build integration

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/handlers"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/services"
	"github.com/user/go-expo-sample/backend/testutils"
)

// TestHTTPRoleMatrix drives the real route table with live sessions for the
// pending host, active host, active admin, and owner roles, verifying the
// HTTP status codes the three-tier role hierarchy produces.
func TestHTTPRoleMatrix(t *testing.T) {
	db := testutils.SetupPostgres(t)
	ctx := context.Background()
	authStore := auth.Store{DB: db}
	service := &auth.Service{
		Config: auth.Config{Mode: "dev", Environment: "development", BaseURL: "http://localhost:8081"},
		Store:  authStore,
	}

	eventID := uuid.NewString()
	moduleID := uuid.NewString()
	event := &models.Event{
		ID:        eventID,
		Pin:       "777888",
		CreatedAt: time.Now(),
		Modules:   []models.Module{{ID: moduleID, Type: models.ModuleTypeQuiz, Name: "Trivia"}},
	}
	if err := db.CreateEvent(ctx, event); err != nil {
		t.Fatal(err)
	}

	qh := hub.NewQuizHub(hub.Dependencies{DB: db, AuthService: service})
	defer qh.Shutdown()

	h := handlers.New(handlers.Dependencies{
		DB:           db,
		Auth:         service,
		Events:       services.NewEventService(db),
		Modules:      services.NewModuleService(db),
		Participants: services.NewParticipantService(db),
		Teams:        database.NewTeamRepository(db),
		Solo:         services.NewSoloService(db),
		Templates:    services.NewTemplateService(db),
		QuizHub:      qh,
	})
	mux := http.NewServeMux()
	registerRoutes(mux, h)

	type login struct{ token, csrf string }
	empty := login{}
	accounts := map[string]login{}
	for _, name := range []string{"owner", "admin", "host", "pending-host"} {
		role, status := name, "active"
		if name == "pending-host" {
			role = "host"
			status = "pending"
		}
		user, err := authStore.UpsertGoogleUser(ctx, "matrix-issuer", "matrix-"+name, name+"@matrix.test", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Pool.Exec(ctx, `UPDATE auth_users SET role=$2,status=$3 WHERE id=$1`, user.ID, role, status); err != nil {
			t.Fatal(err)
		}
		token, session, err := authStore.NewSession(ctx, user.ID)
		if err != nil {
			t.Fatal(err)
		}
		accounts[name] = login{token: token, csrf: session.CSRF}
	}

	request := func(method, path string, who login, body string) int {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Origin", service.Config.BaseURL)
		if who.token != "" {
			r.AddCookie(&http.Cookie{Name: "admin_session_dev", Value: who.token})
		}
		if who.csrf != "" {
			r.Header.Set("X-CSRF-Token", who.csrf)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Code
	}

	hostRoutes := []struct{ method, path, body string }{
		{"GET", "/events", ""},
		{"GET", "/events/" + eventID + "/participants", ""},
		{"GET", "/events/" + eventID + "/scores", ""},
		{"GET", "/events/" + eventID + "/teams", ""},
		{"PUT", "/events/" + eventID + "/screen-state", `{"currentView":"slide"}`},
		{"PUT", "/events/" + eventID + "/modules/" + moduleID + "/status", `{"isActive":false}`},
	}
	adminRoutes := []struct{ method, path, body string }{
		{"POST", "/events", `{"name":"Matrix event"}`},
		{"PUT", "/events/" + eventID + "/slides", `[]`},
		{"GET", "/solo/admin/games", ""},
		{"POST", "/events/" + eventID + "/modules/" + moduleID + "/quiz/reset", "{}"},
	}

	// Anonymous and pending users never reach gated handlers.
	for _, group := range [][]struct{ method, path, body string }{hostRoutes, adminRoutes} {
		for _, route := range group {
			if code := request(route.method, route.path, empty, route.body); code != http.StatusUnauthorized {
				t.Fatalf("anonymous %s %s: %d, want 401", route.method, route.path, code)
			}
			if code := request(route.method, route.path, accounts["pending-host"], route.body); code != http.StatusForbidden {
				t.Fatalf("pending host %s %s: %d, want 403", route.method, route.path, code)
			}
		}
	}

	// Hosts run live-event routes but are locked out of admin routes.
	for _, route := range hostRoutes {
		if code := request(route.method, route.path, accounts["host"], route.body); code >= 300 {
			t.Fatalf("host %s %s: %d, want 2xx", route.method, route.path, code)
		}
	}
	for _, route := range adminRoutes {
		if code := request(route.method, route.path, accounts["host"], route.body); code != http.StatusForbidden {
			t.Fatalf("host %s %s: %d, want 403", route.method, route.path, code)
		}
	}

	// Admins and owners reach both tiers.
	for _, who := range []string{"admin", "owner"} {
		for _, route := range hostRoutes {
			if code := request(route.method, route.path, accounts[who], route.body); code >= 300 {
				t.Fatalf("%s %s %s: %d, want 2xx", who, route.method, route.path, code)
			}
		}
		for _, route := range adminRoutes {
			if code := request(route.method, route.path, accounts[who], route.body); code >= 300 {
				t.Fatalf("%s %s %s: %d, want 2xx", who, route.method, route.path, code)
			}
		}
	}

	// Unsafe methods still require the CSRF token even for an owner.
	if code := request("PUT", "/events/"+eventID+"/screen-state", login{token: accounts["owner"].token}, `{"currentView":"slide"}`); code != http.StatusForbidden {
		t.Fatalf("owner PUT screen-state without CSRF: %d, want 403", code)
	}

	// Public routes stay reachable without any session.
	for _, path := range []string{
		"/events/" + eventID,
		"/events/" + eventID + "/screen-state",
		"/events/" + eventID + "/slides",
		"/events/" + eventID + "/modules/" + moduleID,
		"/templates",
		"/solo/games",
	} {
		if code := request(http.MethodGet, path, empty, ""); code >= 300 {
			t.Fatalf("anonymous GET %s: %d, want 2xx", path, code)
		}
	}
}
