//go:build integration

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/handlers"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/services"
	"github.com/user/go-expo-sample/backend/testutils"
)

func TestTeamsActivityHTTPAndPersistence(t *testing.T) {
	db := testutils.SetupPostgres(t)
	ctx := context.Background()
	store := auth.Store{DB: db}
	eventID, otherID := uuid.NewString(), uuid.NewString()
	ids := map[string]string{"relay": uuid.NewString(), "build": uuid.NewString(), "reuse": uuid.NewString(), "legacy": uuid.NewString(), "quiz": uuid.NewString()}
	actor, err := store.UpsertGoogleUser(ctx, "test", "admin", "admin@example.test", "Admin")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Pool.Exec(ctx, `UPDATE auth_users SET status='active',role='admin' WHERE id=$1`, actor.ID)
	if err != nil {
		t.Fatal(err)
	}
	token, session, err := store.NewSession(ctx, actor.ID)
	if err != nil {
		t.Fatal(err)
	}
	authService := &auth.Service{Config: auth.Config{Mode: "dev", Environment: "development", BaseURL: "http://localhost:3000"}, Store: store}
	handlerModules := services.NewModuleService(db)
	handler := handlers.New(handlers.Dependencies{DB: db, Auth: authService, Events: services.NewEventService(db), Modules: handlerModules, Teams: database.NewTeamRepository(db), Participants: services.NewParticipantService(db)})
	mux := http.NewServeMux()
	registerRoutes(mux, handler)
	modules := []models.Module{{ID: ids["relay"], Type: models.ModuleTypeTeams, Name: "Relay"}, {ID: ids["build"], Type: models.ModuleTypeTeams, Name: "Building"}, {ID: ids["reuse"], Type: models.ModuleTypeTeams, Name: "Reuse"}, {ID: ids["legacy"], Type: models.ModuleTypeTeams, Name: "Legacy"}, {ID: ids["quiz"], Type: models.ModuleTypeQuiz, Name: "Quiz"}}
	err = db.CreateEvent(ctx, &models.Event{ID: eventID, Pin: "123456", CreatedAt: time.Now().UTC(), Modules: modules})
	if err != nil {
		t.Fatal(err)
	}
	err = db.SaveQuizResult(ctx, uuid.NewString(), &models.QuizResult{EventID: eventID, ModuleID: ids["quiz"], FinishedAt: time.Now().UTC(), Players: []models.PlayerResult{{ID: "anna", Nickname: "Anna", Score: 7}}})
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body, userID string, admin bool) *httptest.ResponseRecorder {
		path = strings.ReplaceAll(path, "/events/event/", "/events/"+eventID+"/")
		path = strings.ReplaceAll(path, "/events/other/", "/events/"+otherID+"/")
		for name, id := range ids {
			path = strings.ReplaceAll(path, "/modules/"+name, "/modules/"+id)
		}
		body = strings.ReplaceAll(body, `"sourceModuleId":"relay"`, `"sourceModuleId":"`+ids["relay"]+`"`)
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", authService.Config.BaseURL)
		if userID != "" {
			r.Header.Set("X-Teams-Player", userID)
		}
		if admin {
			r.AddCookie(&http.Cookie{Name: "admin_session_dev", Value: token})
			r.Header.Set("X-CSRF-Token", session.CSRF)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	must := func(w *httptest.ResponseRecorder) *httptest.ResponseRecorder {
		t.Helper()
		if w.Code != 200 && w.Code != 204 {
			t.Fatalf("HTTP %d: %s", w.Code, w.Body.String())
		}
		return w
	}
	base := func(m string) string { return "/events/" + eventID + "/modules/" + ids[m] + "/teams" }
	action := func(m, body string) *httptest.ResponseRecorder {
		return must(request("POST", base(m)+"/actions", body, "", true))
	}
	assertModuleActive := func(moduleID string, want bool) {
		t.Helper()
		module, err := handlerModules.Get(ctx, eventID, ids[moduleID])
		if err != nil {
			t.Fatal(err)
		}
		if module.IsActive != want {
			t.Fatalf("module %s active = %v, want %v", moduleID, module.IsActive, want)
		}
	}
	initial := must(request("GET", base("relay")+"/admin", "", "", true))
	var initialState struct {
		Activity     json.RawMessage `json:"activity"`
		Module       json.RawMessage `json:"module"`
		Participants json.RawMessage `json:"participants"`
	}
	if err := json.Unmarshal(initial.Body.Bytes(), &initialState); err != nil || string(initialState.Activity) != "null" || len(initialState.Module) == 0 || len(initialState.Participants) == 0 {
		t.Fatalf("uninitialized admin state: %s (%v)", initial.Body.String(), err)
	}
	for _, path := range []string{base("relay") + "/admin", base("relay") + "/actions"} {
		method := "GET"
		if strings.HasSuffix(path, "actions") {
			method = "POST"
		}
		if w := request(method, path, `{"action":"initialize"}`, "anna", false); w.Code != 401 {
			t.Fatalf("player gained admin access: %d", w.Code)
		}
	}
	action("relay", `{"action":"initialize","config":{"method":"choice","presets":[1,5,20]}}`)
	assertModuleActive("relay", true)
	action("relay", `{"action":"save_team","team":{"id":"blue","name":"Blue","color":"#3B82F6"}}`)
	action("relay", `{"action":"save_team","team":{"id":"red","name":"Red","color":"#EF4444"}}`)
	for _, id := range []string{"anna", "bob"} {
		must(request("POST", base("relay")+"/join", fmt.Sprintf(`{"name":%q}`, strings.Title(id)), id, false))
		must(request("POST", base("relay")+"/choose", `{"teamId":"blue"}`, id, false))
	}
	w := request("POST", base("relay")+"/choose", `{"teamId":"red","participantId":"bob"}`, "unknown", false)
	if w.Code == 200 {
		t.Fatal("changed another person's assignment")
	}
	action("relay", `{"action":"start"}`)
	award := `{"action":"award","teamId":"blue","points":20,"reason":"Relay win","requestId":"relay-win"}`
	action("relay", award)
	action("relay", award)
	repo := database.NewTeamsActivityRepository(db)
	a, err := repo.Get(ctx, eventID, ids["relay"])
	if err != nil || len(a.Awards) != 1 {
		t.Fatalf("persisted retry %+v %v", a, err)
	}
	if len(a.Awards[0].Recipients) != 2 || a.Awards[0].ActorID != actor.ID {
		t.Fatal("recipient or actor snapshot missing")
	}
	if w := request("POST", base("relay")+"/actions", `{"action":"award","teamId":"blue","points":21,"requestId":"relay-win"}`, "", true); w.Code != 409 {
		t.Fatal("conflicting retry accepted")
	}
	if w := request("POST", base("relay")+"/choose", `{"teamId":"red"}`, "anna", false); w.Code != 409 {
		t.Fatal("player changed teams while live")
	}
	if w := request("DELETE", "/events/event/modules/relay", "", "", true); w.Code != 409 {
		t.Fatal("deleted module with scores")
	}
	action("relay", `{"action":"complete"}`)
	action("relay", `{"action":"complete"}`)
	assertModuleActive("relay", false)
	action("reuse", `{"action":"initialize","config":{"sourceModuleId":"relay","method":"manual"}}`)
	must(request("POST", base("reuse")+"/join", `{"name":"Anna"}`, "anna", false))
	reused, err := repo.Get(ctx, eventID, ids["reuse"])
	if err != nil {
		t.Fatal(err)
	}
	if len(reused.Entrants) != 1 || reused.Entrants[0].TeamID != "blue" || len(reused.Awards) != 0 {
		t.Fatal("reuse copied entrants/awards")
	}
	action("reuse", `{"action":"assign","participantId":"anna","teamId":"red"}`)
	old, _ := repo.Get(ctx, eventID, ids["relay"])
	if old.Entrants[0].TeamID != "blue" {
		t.Fatal("modified source roster")
	}
	action("build", `{"action":"initialize","config":{"method":"manual"}}`)
	action("build", `{"action":"save_team","team":{"id":"red","name":"Red","color":"#EF4444"}}`)
	action("build", `{"action":"add_participant","participantId":"anna"}`)
	action("build", `{"action":"assign","participantId":"anna","teamId":"red"}`)
	action("build", `{"action":"start"}`)
	action("build", `{"action":"award","teamId":"red","points":15,"reason":"Building win","requestId":"build-win"}`)
	action("build", `{"action":"complete"}`)
	scores, err := database.LoadEventScores(ctx, db, eventID)
	if err != nil || scores.PlayerTotal("anna") != 42 || scores.PlayerTotal("bob") != 20 {
		t.Fatalf("expected Anna 35+7: %+v %v", scores, err)
	}
	var view map[string]any
	w = must(request("GET", base("build")+"/state", "", "anna", false))
	if err = json.Unmarshal(w.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if view["myPoints"] != float64(15) || view["totalPoints"] != float64(42) {
		t.Fatalf("wrong player view %v", view)
	}
	eventBody := must(request("GET", "/events/"+eventID+"?userId=anna", "", "", false)).Body.String()
	for _, secret := range []string{`"participantId"`, `"actorId"`, `"recipients"`, `"requestId"`, `"joinSecret"`} {
		if strings.Contains(eventBody, secret) {
			t.Fatalf("event participantStatus leaked %s: %s", secret, eventBody)
		}
	}
	var eventResp struct {
		ParticipantStatus struct {
			TotalPoints float64                         `json:"totalPoints"`
			Team        *services.ParticipantTeamStatus `json:"team"`
		} `json:"participantStatus"`
	}
	if err := json.Unmarshal([]byte(eventBody), &eventResp); err != nil {
		t.Fatal(err)
	}
	if eventResp.ParticipantStatus.Team == nil {
		t.Fatalf("expected team status in GET /events/{id}, got %s", eventBody)
	}
	// Anna is in active "reuse" module (status setup, IsActive=true) on team "red".
	if eventResp.ParticipantStatus.Team.ID != "red" || eventResp.ParticipantStatus.Team.ModuleID != ids["reuse"] || !eventResp.ParticipantStatus.Team.ModuleActive {
		t.Fatalf("unexpected resolved team status: %+v", eventResp.ParticipantStatus.Team)
	}
	// Cumulative red team score across modules = 15 (from "build").
	if eventResp.ParticipantStatus.Team.Score != 15 {
		t.Fatalf("expected cumulative red score 15, got %v", eventResp.ParticipantStatus.Team.Score)
	}
	if eventResp.ParticipantStatus.Team.MyMemberIndex == nil || *eventResp.ParticipantStatus.Team.MyMemberIndex != 0 {
		t.Fatalf("expected Anna member index 0, got %+v", eventResp.ParticipantStatus.Team)
	}
	public := must(request("GET", base("relay")+"/projector", "", "", false)).Body.String()
	for _, secret := range []string{`"participantId"`, `"actorId"`, `"recipients"`, `"requestId"`} {
		if strings.Contains(public, secret) {
			t.Fatalf("public state leaked %s", secret)
		}
	}
	results := must(request("GET", "/events/event/modules/build/responses", "", "", true)).Body.String()
	if !strings.Contains(results, `"points":15`) || !strings.Contains(results, `"score":15`) {
		t.Fatalf("results missing scores: %s", results)
	}
	action("relay", `{"action":"reopen"}`)
	assertModuleActive("relay", true)
	action("relay", `{"action":"assign","participantId":"anna","teamId":"red"}`)
	action("relay", fmt.Sprintf(`{"action":"undo","awardId":%q,"requestId":"undo-relay"}`, a.Awards[0].ID))
	action("relay", `{"action":"complete"}`)
	scores, err = database.LoadEventScores(ctx, db, eventID)
	if err != nil || scores.PlayerTotal("anna") != 22 || scores.PlayerTotal("bob") != 0 {
		t.Fatal("reversal used current membership")
	}
	reloaded, err := (&services.TeamsActivityService{Store: database.NewTeamsActivityRepository(db)}).Store.Get(ctx, eventID, ids["build"])
	if err != nil || len(reloaded.Awards) != 1 || reloaded.Status != "completed" {
		t.Fatal("runtime did not survive reload")
	}
	if w := request("POST", "/events/other/modules/build/teams/actions", `{"action":"award","teamId":"red","points":9,"requestId":"cross-event"}`, "", true); w.Code != 404 {
		t.Fatal("cross-event module access")
	}
	if w := request("POST", "/events/event/modules/quiz/teams/actions", `{"action":"initialize"}`, "", true); w.Code != 404 {
		t.Fatal("non-teams module accepted")
	}
}
