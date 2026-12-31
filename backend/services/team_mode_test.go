package services

import (
	"context"
	"encoding/json"
	"sync"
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
	// Built-in standard default responder role works even when source Teams has no custom roles.
	if err := ValidateTeamMode(event, "quiz", TeamModeConfig{SourceModuleID: "relayNoRoles", RoleID: models.DefaultResponderRoleID}); err != nil {
		t.Fatalf("default responder role rejected: %v", err)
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
	// Disabled team blocks both ClaimModuleResponder and ClaimTeamRole.
	a.Status = "live"
	a.Config.Roles = []models.TeamRole{{ID: "r1", Name: "Role 1"}}
	a.Teams[0].Disabled = true
	if err := ClaimModuleResponder(a, "supply-1", "anna"); err == nil {
		t.Fatal("disabled team member should not claim module responder")
	}
	if err := ClaimTeamRole(a, "anna", "r1"); err == nil {
		t.Fatal("disabled team member should not claim team role")
	}
}

type casMemoryTeamsStore struct {
	mu  sync.Mutex
	act *models.TeamsActivity
}

func (s *casMemoryTeamsStore) cloneLocked() *models.TeamsActivity {
	b, _ := json.Marshal(s.act)
	var cp models.TeamsActivity
	_ = json.Unmarshal(b, &cp)
	return &cp
}

func (s *casMemoryTeamsStore) Get(_ context.Context, _, _ string) (*models.TeamsActivity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cloneLocked(), nil
}

func (s *casMemoryTeamsStore) Create(_ context.Context, a *models.TeamsActivity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.act = a
	return nil
}

func (s *casMemoryTeamsStore) CompareAndSwap(_ context.Context, next *models.TeamsActivity, rev int64) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.act.Revision != rev {
		return false, nil
	}
	b, _ := json.Marshal(next)
	var cp models.TeamsActivity
	_ = json.Unmarshal(b, &cp)
	s.act = &cp
	return true, nil
}

func TestConcurrentModuleResponderClaimAndNonHolderRelease(t *testing.T) {
	a := NewTeamsActivity("event", "relay", "Relay", models.TeamsConfig{Method: "manual", Presets: []int{1}})
	a.Teams = []models.ActivityTeam{{ID: "blue", Name: "Blue", Color: "#3B82F6"}}
	a.Entrants = []models.TeamsEntrant{
		{ParticipantID: "anna", Name: "Anna", TeamID: "blue"},
		{ParticipantID: "bob", Name: "Bob", TeamID: "blue"},
	}
	store := &casMemoryTeamsStore{act: a}
	svc := &TeamsActivityService{Store: store}

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, pid := range []string{"anna", "bob"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, err := svc.Mutate(context.Background(), "event", "relay", func(act *models.TeamsActivity) error {
				return ClaimModuleResponder(act, "supply-1", id)
			})
			errs <- err
		}(pid)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent claim failed: %v", err)
		}
	}

	latest, _ := store.Get(context.Background(), "event", "relay")
	winner := latest.ModuleResponders["supply-1"]["blue"]
	if winner != "anna" && winner != "bob" {
		t.Fatalf("unexpected responder winner: %q", winner)
	}
	loser := "anna"
	if winner == "anna" {
		loser = "bob"
	}
	// Non-holder release must NOT evict the current holder.
	if _, err := svc.Mutate(context.Background(), "event", "relay", func(act *models.TeamsActivity) error {
		return ReleaseModuleResponder(act, "supply-1", loser)
	}); err != nil {
		t.Fatalf("non-holder release errored: %v", err)
	}
	after, _ := store.Get(context.Background(), "event", "relay")
	if got := after.ModuleResponders["supply-1"]["blue"]; got != winner {
		t.Fatalf("non-holder release evicted winner %q -> %q", winner, got)
	}
}

func TestDefaultResponderRoleSharedAcrossGames(t *testing.T) {
	a := NewTeamsActivity("event", "relay", "Relay", models.TeamsConfig{Method: "manual", Presets: []int{1}})
	a.Status = "completed"
	a.Teams = []models.ActivityTeam{{ID: "blue", Name: "Blue", Color: "#3B82F6"}}
	a.Entrants = []models.TeamsEntrant{
		{ParticipantID: "anna", Name: "Anna", TeamID: "blue"},
		{ParticipantID: "bob", Name: "Bob", TeamID: "blue"},
	}

	if err := ClaimDefaultResponder(a, "anna"); err != nil {
		t.Fatalf("claim default responder failed: %v", err)
	}
	for _, gameID := range []string{"quiz-1", "simple-2", "supply-3"} {
		rights, ok := ResolveTeamAnswerRightsForModule(a, gameID, "anna", models.DefaultResponderRoleID)
		if !ok || !rights.IsResponder || rights.ResponderName != "Anna" {
			t.Fatalf("game %s anna rights = %+v ok=%v", gameID, rights, ok)
		}
		bobRights, ok := ResolveTeamAnswerRightsForModule(a, gameID, "bob", models.DefaultResponderRoleID)
		if !ok || bobRights.IsResponder || bobRights.ResponderName != "Anna" {
			t.Fatalf("game %s bob rights = %+v ok=%v", gameID, bobRights, ok)
		}
	}
	// Non-holder release does not clear Anna.
	if err := ReleaseDefaultResponder(a, "bob"); err != nil {
		t.Fatalf("non-holder release failed: %v", err)
	}
	if a.DefaultResponders["blue"] != "anna" {
		t.Fatalf("non-holder release cleared anna: %+v", a.DefaultResponders)
	}
	// Holder release clears the slot.
	if err := ReleaseDefaultResponder(a, "anna"); err != nil {
		t.Fatalf("holder release failed: %v", err)
	}
	if a.DefaultResponders["blue"] != "" {
		t.Fatalf("expected empty default responder, got %+v", a.DefaultResponders)
	}
	// Admin assignment and reset work without custom roles.
	a.Status = "live"
	if err := AdminAssignTeamRole(a, "blue", models.DefaultResponderRoleID, "bob"); err != nil {
		t.Fatalf("admin assign default responder failed: %v", err)
	}
	if a.DefaultResponders["blue"] != "bob" {
		t.Fatalf("expected bob assigned, got %+v", a.DefaultResponders)
	}
	if err := ResetTeamRoles(a, "blue"); err != nil {
		t.Fatalf("reset roles failed: %v", err)
	}
	if a.DefaultResponders["blue"] != "" {
		t.Fatalf("expected reset to clear default responder, got %+v", a.DefaultResponders)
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
