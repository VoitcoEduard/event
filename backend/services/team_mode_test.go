package services

import (
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

func teamModeFixture() *models.TeamsActivity {
	a := NewTeamsActivity("event", "relay", "Relay", models.TeamsConfig{Method: "manual", Presets: []int{1}})
	a.Config.Roles = []models.TeamRole{{ID: "responder", Name: "Ответчик"}}
	a.Teams = []models.ActivityTeam{{ID: "blue", Name: "Blue", Color: "#3B82F6"}, {ID: "red", Name: "Red", Color: "#EF4444"}}
	a.Entrants = []models.TeamsEntrant{
		{ParticipantID: "anna", Name: "Anna", TeamID: "blue"},
		{ParticipantID: "bob", Name: "Bob", TeamID: "blue"},
		{ParticipantID: "cara", Name: "Cara", TeamID: "red"},
		{ParticipantID: "dan", Name: "Dan", TeamID: ""},
	}
	a.RoleAssignments = []models.TeamRoleAssignment{{TeamID: "blue", RoleID: "responder", ParticipantID: "anna", AssignedAt: time.Now()}}
	return a
}

func TestParseTeamMode(t *testing.T) {
	cfg, ok := ParseTeamMode(map[string]any{"teamMode": map[string]any{"sourceModuleId": "relay", "roleId": "responder"}})
	if !ok || cfg.SourceModuleID != "relay" || cfg.RoleID != "responder" {
		t.Fatalf("parsed = %+v ok=%v", cfg, ok)
	}
	if _, ok := ParseTeamMode(map[string]any{}); ok {
		t.Fatal("missing teamMode reported enabled")
	}
	if _, ok := ParseTeamMode(map[string]any{"teamMode": map[string]any{"sourceModuleId": ""}}); ok {
		t.Fatal("empty source reported enabled")
	}
	if _, ok := ParseTeamMode(nil); ok {
		t.Fatal("nil data reported enabled")
	}
}

func TestValidateTeamMode(t *testing.T) {
	roles := []any{map[string]any{"id": "responder", "name": "Ответчик"}}
	event := &models.Event{Modules: []models.Module{
		{ID: "relay", Type: models.ModuleTypeTeams, Data: map[string]any{"teamsConfig": map[string]any{"roles": roles}}},
		{ID: "relayNoRoles", Type: models.ModuleTypeTeams, Data: map[string]any{}},
		{ID: "quiz", Type: models.ModuleTypeQuiz},
	}}
	if err := ValidateTeamMode(event, "quiz", TeamModeConfig{SourceModuleID: "relay", RoleID: "responder"}); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	// Per-module responder mode (empty RoleID) works even when source Teams has no roles.
	if err := ValidateTeamMode(event, "quiz", TeamModeConfig{SourceModuleID: "relayNoRoles", RoleID: ""}); err != nil {
		t.Fatalf("module-responder config without Teams roles rejected: %v", err)
	}
	// Live-saved roles passed via extraRoles are accepted.
	if err := ValidateTeamModeWithRoles(event, "quiz", TeamModeConfig{SourceModuleID: "relayNoRoles", RoleID: "live-role"}, []models.TeamRole{{ID: "live-role", Name: "Live"}}); err != nil {
		t.Fatalf("live-saved role rejected: %v", err)
	}
	cases := []TeamModeConfig{
		{SourceModuleID: "quiz", RoleID: "responder"},    // self/later, not teams
		{SourceModuleID: "missing", RoleID: "responder"}, // unknown
		{SourceModuleID: "relay", RoleID: "nope"},        // undefined role
	}
	for _, cfg := range cases {
		if err := ValidateTeamMode(event, "quiz", cfg); err == nil {
			t.Fatalf("invalid config %+v accepted", cfg)
		}
	}
	// Source after the game module must be rejected.
	reversed := &models.Event{Modules: []models.Module{event.Modules[2], event.Modules[0]}}
	if err := ValidateTeamMode(reversed, "quiz", TeamModeConfig{SourceModuleID: "relay", RoleID: "responder"}); err == nil {
		t.Fatal("later source accepted")
	}
	if err := ValidateTeamMode(event, "quiz", TeamModeConfig{}); err != nil {
		t.Fatalf("disabled config must validate clean: %v", err)
	}
}

func TestModuleScopedResponderLifecycle(t *testing.T) {
	a := NewTeamsActivity("event", "relay", "Relay", models.TeamsConfig{Method: "manual", Presets: []int{1}})
	a.Status = "completed" // Must still allow per-module responder claims for downstream games.
	a.Teams = []models.ActivityTeam{{ID: "blue", Name: "Blue", Color: "#3B82F6"}, {ID: "red", Name: "Red", Color: "#EF4444"}}
	a.Entrants = []models.TeamsEntrant{
		{ParticipantID: "anna", Name: "Anna", TeamID: "blue"},
		{ParticipantID: "bob", Name: "Bob", TeamID: "blue"},
		{ParticipantID: "cara", Name: "Cara", TeamID: "red"},
	}

	if err := ClaimModuleResponder(a, "supply-1", "anna"); err != nil {
		t.Fatalf("claim failed: %v", err)
	}
	rights, ok := ResolveTeamAnswerRightsForModule(a, "supply-1", "anna", "")
	if !ok || !rights.IsResponder || rights.ResponderName != "Anna" || rights.ParticipantName != "Anna" {
		t.Fatalf("anna rights = %+v ok=%v", rights, ok)
	}
	rights, ok = ResolveTeamAnswerRightsForModule(a, "supply-1", "bob", "")
	if !ok || rights.IsResponder || rights.ResponderName != "Anna" || rights.ParticipantName != "Bob" {
		t.Fatalf("bob rights = %+v ok=%v", rights, ok)
	}
	// Another game module is independent.
	rights, ok = ResolveTeamAnswerRightsForModule(a, "quiz-2", "anna", "")
	if !ok || rights.IsResponder || rights.ResponderID != "" {
		t.Fatalf("independent module rights = %+v ok=%v", rights, ok)
	}
	// Instant takeover by bob.
	if err := ClaimModuleResponder(a, "supply-1", "bob"); err != nil {
		t.Fatalf("takeover failed: %v", err)
	}
	rights, _ = ResolveTeamAnswerRightsForModule(a, "supply-1", "bob", "")
	if !rights.IsResponder {
		t.Fatalf("bob should be responder after takeover: %+v", rights)
	}
	// Release frees the slot.
	if err := ReleaseModuleResponder(a, "supply-1", "bob"); err != nil {
		t.Fatalf("release failed: %v", err)
	}
	rights, _ = ResolveTeamAnswerRightsForModule(a, "supply-1", "bob", "")
	if rights.IsResponder || rights.ResponderID != "" {
		t.Fatalf("slot should be free after release: %+v", rights)
	}
}

func TestResolveTeamAnswerRights(t *testing.T) {
	a := teamModeFixture()

	rights, ok := ResolveTeamAnswerRights(a, "anna", "responder")
	if !ok || !rights.IsResponder || rights.TeamID != "blue" || len(rights.MemberIDs) != 2 {
		t.Fatalf("responder rights = %+v ok=%v", rights, ok)
	}
	rights, ok = ResolveTeamAnswerRights(a, "bob", "responder")
	if !ok || rights.IsResponder || rights.ResponderID != "anna" || rights.ResponderName != "Anna" {
		t.Fatalf("member rights = %+v ok=%v", rights, ok)
	}
	rights, ok = ResolveTeamAnswerRights(a, "cara", "responder")
	if !ok || rights.IsResponder || rights.ResponderID != "" {
		t.Fatalf("other team rights = %+v ok=%v", rights, ok)
	}
	if _, ok := ResolveTeamAnswerRights(a, "dan", "responder"); ok {
		t.Fatal("unassigned entrant resolved to a team")
	}
	if _, ok := ResolveTeamAnswerRights(a, "ghost", "responder"); ok {
		t.Fatal("unknown participant resolved to a team")
	}
}

func TestTeamAnswerEntries(t *testing.T) {
	entries := TeamAnswerEntries("e", "m", "sqteam:a1", "blue", 10, []string{"anna", "bob", "anna"}, "reason", time.Unix(1, 0))
	if len(entries) != 3 {
		t.Fatalf("entries = %d, want team + 2 members (deduped)", len(entries))
	}
	if entries[0].TeamID != "blue" || entries[0].ParticipantID != "" || entries[0].Points != 10 {
		t.Fatalf("team entry = %+v", entries[0])
	}
	if entries[1].ParticipantID != "anna" || entries[2].ParticipantID != "bob" {
		t.Fatalf("member entries = %+v", entries[1:])
	}
	neg := TeamAnswerEntries("e", "m", "x", "blue", -5, nil, "", time.Unix(1, 0))
	if neg[0].Category != models.ScoreCategoryPenalty {
		t.Fatalf("negative category = %q", neg[0].Category)
	}
}
