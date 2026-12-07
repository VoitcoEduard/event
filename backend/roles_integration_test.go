//go:build integration

package main

import (
	"context"
	"encoding/json"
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

// TestHTTPRoleMatrix drives the real route table with live sessions for
// regular self-serve users (host), disabled/pending accounts, admins, and
// owners, verifying ownership isolation and quick-game lifecycle end to end.
func TestHTTPRoleMatrix(t *testing.T) {
	db := testutils.SetupPostgres(t)
	ctx := context.Background()
	authStore := auth.Store{DB: db}
	service := &auth.Service{
		Config: auth.Config{Mode: "dev", Environment: "development", BaseURL: "http://localhost:8081"},
		Store:  authStore,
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

	type login struct {
		id, token, csrf string
	}
	empty := login{}
	accounts := map[string]login{}
	for _, name := range []string{"owner", "admin", "host", "other-host", "disabled-host"} {
		role, status := name, "active"
		if name == "other-host" {
			role = "host"
		}
		if name == "disabled-host" {
			role = "host"
			status = "disabled"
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
		accounts[name] = login{id: user.ID, token: token, csrf: session.CSRF}
	}

	// Shared org event (owner_user_id empty) + host-owned event.
	orgEventID := uuid.NewString()
	orgModuleID := uuid.NewString()
	if err := db.CreateEvent(ctx, &models.Event{
		ID:        orgEventID,
		Pin:       "777888",
		Kind:      models.EventKindEvent,
		CreatedAt: time.Now(),
		Modules:   []models.Module{{ID: orgModuleID, Type: models.ModuleTypeQuiz, Name: "Org Trivia"}},
	}); err != nil {
		t.Fatal(err)
	}

	hostEventID := uuid.NewString()
	hostModuleID := uuid.NewString()
	if err := db.CreateEvent(ctx, &models.Event{
		ID:          hostEventID,
		Pin:         "111222",
		Kind:        models.EventKindEvent,
		OwnerUserID: accounts["host"].id,
		CreatedAt:   time.Now(),
		Modules:     []models.Module{{ID: hostModuleID, Type: models.ModuleTypeQuiz, Name: "Host Trivia"}},
	}); err != nil {
		t.Fatal(err)
	}

	// Curated public template.
	publicTplID := uuid.NewString()
	if err := db.CreateTemplate(ctx, &models.Template{
		ID:         publicTplID,
		Name:       "Public Quiz",
		ModuleType: models.ModuleTypeQuiz,
		Visibility: models.TemplateVisibilityPublic,
		Data:       map[string]any{"questions": []any{map[string]any{"text": "Q1"}}},
		CreatedAt:  time.Now(),
	}); err != nil {
		t.Fatal(err)
	}

	requestRec := func(method, path string, who login, body string) *httptest.ResponseRecorder {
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
		return w
	}
	request := func(method, path string, who login, body string) int {
		return requestRec(method, path, who, body).Code
	}

	// Anonymous and disabled users never reach gated handlers.
	for _, route := range []struct{ method, path, body string }{
		{"GET", "/events", ""},
		{"GET", "/templates", ""},
		{"GET", "/quick-games/active", ""},
		{"POST", "/quick-games/" + publicTplID + "/launch", "{}"},
		{"GET", "/solo/admin/games", ""},
	} {
		if code := request(route.method, route.path, empty, route.body); code != http.StatusUnauthorized {
			t.Fatalf("anonymous %s %s: %d, want 401", route.method, route.path, code)
		}
		if code := request(route.method, route.path, accounts["disabled-host"], route.body); code != http.StatusForbidden {
			t.Fatalf("disabled %s %s: %d, want 403", route.method, route.path, code)
		}
	}

	// Host owns hostEventID and can manage it, but cannot touch orgEventID or another host's event.
	for _, route := range []struct{ method, path, body string }{
		{"GET", "/events/" + hostEventID + "/participants", ""},
		{"PUT", "/events/" + hostEventID + "/screen-state", `{"currentView":"slide"}`},
		{"PUT", "/events/" + hostEventID + "/slides", `[]`},
		{"POST", "/events", `{"name":"My New Event"}`},
		{"GET", "/templates", ""},
	} {
		if code := request(route.method, route.path, accounts["host"], route.body); code >= 300 {
			t.Fatalf("host %s %s: %d, want 2xx", route.method, route.path, code)
		}
	}
	for _, route := range []struct{ method, path, body string }{
		{"GET", "/events/" + orgEventID + "/participants", ""},
		{"PUT", "/events/" + orgEventID + "/slides", `[]`},
		{"DELETE", "/events/" + orgEventID, ""},
		{"PUT", "/templates/" + publicTplID, `{"name":"Hacked","moduleType":"quiz","data":{}}`},
		{"DELETE", "/templates/" + publicTplID, ""},
		{"GET", "/solo/admin/games", ""},
	} {
		if code := request(route.method, route.path, accounts["host"], route.body); code != http.StatusForbidden {
			t.Fatalf("host %s %s: %d, want 403", route.method, route.path, code)
		}
	}
	if code := request("GET", "/events/"+hostEventID+"/participants", accounts["other-host"], ""); code != http.StatusForbidden {
		t.Fatalf("other-host accessing host event: %d, want 403", code)
	}

	// Host can duplicate public template and launch a quick game from it.
	dupRec := requestRec("POST", "/templates/"+publicTplID+"/duplicate", accounts["host"], `{}`)
	if dupRec.Code != http.StatusCreated {
		t.Fatalf("duplicate template: %d %s", dupRec.Code, dupRec.Body.String())
	}
	var dupTpl models.Template
	if err := json.Unmarshal(dupRec.Body.Bytes(), &dupTpl); err != nil || dupTpl.Visibility != models.TemplateVisibilityPrivate || dupTpl.OwnerUserID != accounts["host"].id {
		t.Fatalf("unexpected duplicated template: %+v %v", dupTpl, err)
	}
	if code := request("PUT", "/templates/"+dupTpl.ID, accounts["other-host"], `{"name":"Steal","moduleType":"quiz","data":{}}`); code != http.StatusForbidden {
		t.Fatalf("other-host modifying private template: %d, want 403", code)
	}

	launchRec := requestRec("POST", "/quick-games/"+publicTplID+"/launch", accounts["host"], `{}`)
	if launchRec.Code != http.StatusCreated {
		t.Fatalf("launch quick game: %d %s", launchRec.Code, launchRec.Body.String())
	}
	var launched handlers.QuickGameSummary
	if err := json.Unmarshal(launchRec.Body.Bytes(), &launched); err != nil || launched.EventID == "" || launched.ModuleID == "" || len(launched.Pin) != 6 {
		t.Fatalf("unexpected launch response: %+v %v", launched, err)
	}
	// Admins see others' active quick games; scope=mine filters to caller's own.
	adminActive := requestRec("GET", "/quick-games/active", accounts["admin"], "")
	if adminActive.Code != http.StatusOK || !strings.Contains(adminActive.Body.String(), launched.EventID) {
		t.Fatalf("admin GET /quick-games/active did not include host game: %d %s", adminActive.Code, adminActive.Body.String())
	}
	adminMine := requestRec("GET", "/quick-games/active?scope=mine", accounts["admin"], "")
	if adminMine.Code != http.StatusOK || strings.Contains(adminMine.Body.String(), launched.EventID) {
		t.Fatalf("admin GET /quick-games/active?scope=mine leaked host game: %d %s", adminMine.Code, adminMine.Body.String())
	}
	if code := request("POST", "/quick-games/"+launched.EventID+"/end", accounts["other-host"], `{}`); code != http.StatusForbidden {
		t.Fatalf("other-host ending quick game: %d, want 403", code)
	}
	if code := request("POST", "/quick-games/"+launched.EventID+"/end", accounts["host"], `{}`); code != http.StatusOK {
		t.Fatalf("owner ending quick game: %d, want 200", code)
	}

	// Empty templates cannot be launched as quick games.
	emptyTplID := uuid.NewString()
	if err := db.CreateTemplate(ctx, &models.Template{
		ID:          emptyTplID,
		Name:        "Empty Quiz",
		ModuleType:  models.ModuleTypeQuiz,
		Visibility:  models.TemplateVisibilityPrivate,
		OwnerUserID: accounts["host"].id,
		Data:        map[string]any{"questions": []any{}},
		CreatedAt:   time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	if code := request("POST", "/quick-games/"+emptyTplID+"/launch", accounts["host"], `{}`); code != http.StatusBadRequest {
		t.Fatalf("launch empty quick game: %d, want 400", code)
	}

	// Cross-tenant ResetQuiz rejects a module belonging to another event.
	if code := request("POST", "/events/"+hostEventID+"/modules/"+orgModuleID+"/quiz/reset", accounts["host"], `{}`); code != http.StatusNotFound {
		t.Fatalf("cross-tenant ResetQuiz: %d, want 404", code)
	}

	// Owner can still update their own template even after an admin promotes it to public.
	if code := request("PUT", "/templates/"+dupTpl.ID, accounts["admin"], `{"name":"Promoted Quiz","moduleType":"quiz","visibility":"public","data":{"questions":[{"text":"Q1"}]}}`); code != http.StatusOK {
		t.Fatalf("admin promote template: %d, want 200", code)
	}
	if code := request("PUT", "/templates/"+dupTpl.ID, accounts["host"], `{"name":"Owner Edited","moduleType":"quiz","data":{"questions":[{"text":"Q1"}]}}`); code != http.StatusOK {
		t.Fatalf("owner edit promoted template: %d, want 200", code)
	}
	// Non-admin cannot change visibility back to private via PUT.
	promoted, err := db.TemplateByID(ctx, dupTpl.ID)
	if err != nil || promoted.Visibility != models.TemplateVisibilityPublic {
		t.Fatalf("promoted visibility unexpectedly changed: %+v %v", promoted, err)
	}

	// Admin can assign an owner to an unowned legacy org event; non-admin cannot.
	if code := request("PUT", "/events/"+hostEventID, accounts["host"], `{"name":"Host Trivia","ownerUserId":"`+accounts["other-host"].id+`"}`); code != http.StatusOK {
		t.Fatalf("host PUT own event: %d, want 200", code)
	}
	unchangedHostEv, err := db.GetEvent(ctx, hostEventID)
	if err != nil || unchangedHostEv.OwnerUserID != accounts["host"].id {
		t.Fatalf("non-admin changed event owner: %+v %v", unchangedHostEv, err)
	}
	if code := request("PUT", "/events/"+orgEventID, accounts["admin"], `{"name":"Org Trivia","ownerUserId":"`+accounts["other-host"].id+`"}`); code != http.StatusOK {
		t.Fatalf("admin assign event owner: %d, want 200", code)
	}
	reassignedOrgEv, err := db.GetEvent(ctx, orgEventID)
	if err != nil || reassignedOrgEv.OwnerUserID != accounts["other-host"].id {
		t.Fatalf("admin owner assignment did not persist: %+v %v", reassignedOrgEv, err)
	}

	// Admins and owners reach org events and admin routes.
	for _, who := range []string{"admin", "owner"} {
		for _, route := range []struct{ method, path, body string }{
			{"GET", "/events/" + orgEventID + "/participants", ""},
			{"PUT", "/events/" + orgEventID + "/slides", `[]`},
			{"GET", "/solo/admin/games", ""},
		} {
			if code := request(route.method, route.path, accounts[who], route.body); code >= 300 {
				t.Fatalf("%s %s %s: %d, want 2xx", who, route.method, route.path, code)
			}
		}
	}

	// Unsafe methods still require the CSRF token even for an owner.
	if code := request("PUT", "/events/"+orgEventID+"/screen-state", login{token: accounts["owner"].token}, `{"currentView":"slide"}`); code != http.StatusForbidden {
		t.Fatalf("owner PUT screen-state without CSRF: %d, want 403", code)
	}

	// Public player routes stay reachable without any session.
	for _, path := range []string{
		"/events/" + orgEventID,
		"/events/" + orgEventID + "/screen-state",
		"/events/" + orgEventID + "/slides",
		"/events/" + orgEventID + "/modules/" + orgModuleID,
		"/solo/games",
	} {
		if code := request(http.MethodGet, path, empty, ""); code >= 300 {
			t.Fatalf("anonymous GET %s: %d, want 2xx", path, code)
		}
	}
}
