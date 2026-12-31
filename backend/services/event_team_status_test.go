package services

import (
	"slices"
	"testing"

	"github.com/user/go-expo-sample/backend/models"
)

func TestEventHasTeamsModule(t *testing.T) {
	if EventHasTeamsModule(nil) {
		t.Fatal("expected nil event to report no teams module")
	}
	if EventHasTeamsModule(&models.Event{Modules: []models.Module{{ID: "q1", Type: models.ModuleTypeQuiz}}}) {
		t.Fatal("expected quiz-only event to report no teams module")
	}
	if !EventHasTeamsModule(&models.Event{Modules: []models.Module{{ID: "t1", Type: models.ModuleTypeTeams}}}) {
		t.Fatal("expected event with teams module to return true")
	}
}

func TestBuildEventTeamSnapshotPriorityAndScoring(t *testing.T) {
	event := &models.Event{
		ID: "ev1",
		Modules: []models.Module{
			{ID: "m-relay", Type: models.ModuleTypeTeams, Name: "Relay (renamed)", IsActive: false},
			{ID: "m-mid", Type: models.ModuleTypeTeams, Name: "Mid Round", IsActive: false},
			{ID: "m-final", Type: models.ModuleTypeTeams, Name: "Final Round", IsActive: true},
			{ID: "m-hidden", Type: models.ModuleTypeTeams, Name: "Hidden Live", IsActive: false},
			{ID: "m-quiz", Type: models.ModuleTypeQuiz, Name: "Quiz", IsActive: true},
		},
	}

	activities := []models.TeamsActivity{
		{
			ID: "a-relay", EventID: "ev1", ModuleID: "m-relay", Name: "Old Relay", Status: "completed",
			Teams: []models.ActivityTeam{
				{ID: "blue", Name: "Blue", Color: "#3B82F6"},
				{ID: "red", Name: "Red", Color: "#EF4444"},
			},
			Entrants: []models.TeamsEntrant{
				{ParticipantID: "p-anna-1", Name: "Anna", TeamID: "blue"},
				{ParticipantID: "p-anna-2", Name: "Anna", TeamID: "blue"},
				{ParticipantID: "p-bob", Name: "Bob", TeamID: "red"},
			},
			Awards: []models.TeamAward{
				{ID: "aw1", TeamID: "blue", Points: 100},
				{ID: "aw2", TeamID: "red", Points: 50},
			},
		},
		{
			// Completed later module overrides earlier completed module for Bob (same red team ID).
			ID: "a-mid", EventID: "ev1", ModuleID: "m-mid", Name: "Mid Round", Status: "completed",
			Teams: []models.ActivityTeam{
				{ID: "red", Name: "Red", Color: "#EF4444"},
			},
			Entrants: []models.TeamsEntrant{
				{ParticipantID: "p-bob", Name: "Bob", TeamID: "red"},
			},
			Awards: []models.TeamAward{
				{ID: "aw3", TeamID: "red", Points: 25},
			},
		},
		{
			// Active final module: p-anna-1 moved to blue (same ID -> cumulative score),
			// p-anna-2 joined with empty TeamID -> must fall back to m-relay,
			// p-ghost references deleted team ID -> ignored.
			ID: "a-final", EventID: "ev1", ModuleID: "m-final", Name: "Final Round", Status: "live",
			Teams: []models.ActivityTeam{
				{ID: "blue", Name: "Blue", Color: "#3B82F6"},
			},
			Entrants: []models.TeamsEntrant{
				{ParticipantID: "p-anna-1", Name: "Anna", TeamID: "blue"},
				{ParticipantID: "p-anna-2", Name: "Anna", TeamID: ""},
				{ParticipantID: "p-ghost", Name: "Ghost", TeamID: "deleted-team"},
			},
			Awards: []models.TeamAward{
				{ID: "aw4", TeamID: "blue", Points: 40},
			},
		},
		{
			// Admin toggled IsActive=false even though activity status is live -> not active priority.
			ID: "a-hidden", EventID: "ev1", ModuleID: "m-hidden", Name: "Hidden Live", Status: "live",
			Teams:    []models.ActivityTeam{{ID: "green", Name: "Green", Color: "#22C55E"}},
			Entrants: []models.TeamsEntrant{{ParticipantID: "p-cara", Name: "Cara", TeamID: "green"}},
		},
		{
			// Deleted activity must be ignored completely (both membership and score).
			ID: "a-del", EventID: "ev1", ModuleID: "m-final", Deleted: true, Status: "live",
			Teams:  []models.ActivityTeam{{ID: "blue", Name: "Blue", Color: "#3B82F6"}},
			Awards: []models.TeamAward{{ID: "aw-del", TeamID: "blue", Points: 999}},
		},
		{
			// Activity for removed module must be ignored completely.
			ID: "a-removed", EventID: "ev1", ModuleID: "m-removed", Status: "completed",
			Teams:  []models.ActivityTeam{{ID: "blue", Name: "Blue", Color: "#3B82F6"}},
			Awards: []models.TeamAward{{ID: "aw-rem", TeamID: "blue", Points: 555}},
		},
	}

	entries := []models.ScoreEntry{
		{ID: "manual1", EventID: "ev1", ModuleID: "m-quiz", TeamID: "blue", Points: 10},
		{ID: "manual2", EventID: "ev1", ModuleID: "m-final", TeamID: "blue", Points: -5},
		{ID: "manual-removed", EventID: "ev1", ModuleID: "m-removed", TeamID: "blue", Points: 777},
		{ID: "manual-red", EventID: "ev1", ModuleID: "m-mid", TeamID: "red", Points: 15},
	}

	snap := BuildEventTeamSnapshot(event, activities, entries)

	// p-anna-1: active final module, cumulative score = 100 + 40 + 10 - 5 = 145
	anna1 := snap.Resolve("p-anna-1")
	if anna1 == nil {
		t.Fatal("expected p-anna-1 team status")
	}
	if anna1.ModuleID != "m-final" || !anna1.ModuleActive || anna1.ModuleName != "Final Round" {
		t.Fatalf("unexpected anna1 module: %+v", anna1)
	}
	if anna1.Score != 145 {
		t.Fatalf("anna1 score = %v, want 145", anna1.Score)
	}
	if anna1.MyMemberIndex == nil || *anna1.MyMemberIndex != 0 {
		t.Fatalf("anna1 myMemberIndex = %v, want 0", anna1.MyMemberIndex)
	}

	// p-anna-2: unassigned in active module -> falls back to m-relay with renamed module name
	anna2 := snap.Resolve("p-anna-2")
	if anna2 == nil {
		t.Fatal("expected p-anna-2 fallback team status")
	}
	if anna2.ModuleID != "m-relay" || anna2.ModuleActive || anna2.ModuleName != "Relay (renamed)" {
		t.Fatalf("unexpected anna2 module: %+v", anna2)
	}
	if anna2.Score != 145 {
		t.Fatalf("anna2 score = %v, want 145", anna2.Score)
	}
	// Duplicate display name "Anna" still resolves exact index 1 for p-anna-2.
	if anna2.MyMemberIndex == nil || *anna2.MyMemberIndex != 1 {
		t.Fatalf("anna2 myMemberIndex = %v, want 1", anna2.MyMemberIndex)
	}
	if !slices.Equal(anna2.Members, []string{"Anna", "Anna"}) {
		t.Fatalf("unexpected anna2 members: %v", anna2.Members)
	}

	// p-bob: later completed module m-mid wins; cumulative red score = 50 + 25 + 15 = 90
	bob := snap.Resolve("p-bob")
	if bob == nil || bob.ModuleID != "m-mid" || bob.ModuleActive || bob.Score != 90 {
		t.Fatalf("unexpected bob status: %+v", bob)
	}

	// p-cara: IsActive=false so ModuleActive must be false.
	cara := snap.Resolve("p-cara")
	if cara == nil || cara.ModuleID != "m-hidden" || cara.ModuleActive {
		t.Fatalf("unexpected cara status: %+v", cara)
	}

	if snap.Resolve("p-ghost") != nil {
		t.Fatal("expected deleted team reference to resolve to nil")
	}
	if snap.Resolve("unknown") != nil {
		t.Fatal("expected unknown participant to resolve to nil")
	}
}

func TestBuildEventTeamSnapshotDoesNotMutateSharedEntry(t *testing.T) {
	event := &models.Event{
		ID:      "ev1",
		Modules: []models.Module{{ID: "m1", Type: models.ModuleTypeTeams, Name: "Teams", IsActive: true}},
	}
	activities := []models.TeamsActivity{{
		ID: "a1", EventID: "ev1", ModuleID: "m1", Status: "setup",
		Teams:    []models.ActivityTeam{{ID: "t1", Name: "Blue", Color: "#3B82F6"}},
		Entrants: []models.TeamsEntrant{{ParticipantID: "p1", Name: "Anna", TeamID: "t1"}, {ParticipantID: "p2", Name: "Max", TeamID: "t1"}},
	}}
	snap := BuildEventTeamSnapshot(event, activities, nil)
	first := snap.Resolve("p1")
	second := snap.Resolve("p2")
	if first.MyMemberIndex == nil || *first.MyMemberIndex != 0 || second.MyMemberIndex == nil || *second.MyMemberIndex != 1 {
		t.Fatalf("expected distinct member indices, got %v and %v", first.MyMemberIndex, second.MyMemberIndex)
	}
}

func TestBuildEventTeamSnapshotActivePrecedenceReversalAndOutOfRangeIndex(t *testing.T) {
	event := &models.Event{
		ID: "ev2",
		Modules: []models.Module{
			{ID: "m-active-1", Type: models.ModuleTypeTeams, Name: "Active 1", IsActive: true},
			{ID: "m-active-2", Type: models.ModuleTypeTeams, Name: "Active 2", IsActive: true},
			{ID: "m-done-later", Type: models.ModuleTypeTeams, Name: "Completed Later", IsActive: false},
		},
	}
	activities := []models.TeamsActivity{
		{
			ID: "a1", EventID: "ev2", ModuleID: "m-active-1", Status: "live",
			Teams:    []models.ActivityTeam{{ID: "blue", Name: "Blue", Color: "#3B82F6"}},
			Entrants: []models.TeamsEntrant{{ParticipantID: "p1", Name: "Anna", TeamID: "blue"}, {ParticipantID: "p2", Name: "Bob", TeamID: "blue"}},
			Awards: []models.TeamAward{
				{ID: "aw1", TeamID: "blue", Points: 30},
				{ID: "aw2", TeamID: "blue", Points: -30, ReversesID: "aw1"},
				{ID: "aw3", TeamID: "blue", Points: 12},
			},
		},
		{
			ID: "a2", EventID: "ev2", ModuleID: "m-active-2", Status: "setup",
			Teams: []models.ActivityTeam{{ID: "green", Name: "Green", Color: "#22C55E"}},
			Entrants: []models.TeamsEntrant{
				{ParticipantID: "p1", Name: "Anna", TeamID: "green"},
				{ParticipantID: "p2", Name: "Bob", TeamID: ""},
			},
			Awards: []models.TeamAward{{ID: "aw4", TeamID: "green", Points: 5}},
		},
		{
			// Completed module later in module order must NOT override an earlier active module.
			ID: "a3", EventID: "ev2", ModuleID: "m-done-later", Status: "completed",
			Teams:    []models.ActivityTeam{{ID: "red", Name: "Red", Color: "#EF4444"}},
			Entrants: []models.TeamsEntrant{{ParticipantID: "p1", Name: "Anna", TeamID: "red"}, {ParticipantID: "p2", Name: "Bob", TeamID: "red"}},
		},
	}

	snap := BuildEventTeamSnapshot(event, activities, nil)

	// p1: second active module wins over both first active and later completed.
	if p1 := snap.Resolve("p1"); p1 == nil || p1.ModuleID != "m-active-2" || p1.ID != "green" || p1.Score != 5 {
		t.Fatalf("unexpected p1: %+v", p1)
	}
	// p2: unassigned in m-active-2 -> falls back to m-active-1 (beats later completed), undone award nets to 12.
	if p2 := snap.Resolve("p2"); p2 == nil || p2.ModuleID != "m-active-1" || p2.ID != "blue" || p2.Score != 12 {
		t.Fatalf("unexpected p2: %+v", p2)
	}

	// Out-of-range MemberIndex omits MyMemberIndex safely.
	synthetic := &EventTeamSnapshot{
		ByParticipant: map[string]EventTeamEntry{
			"p-oob": {Status: ParticipantTeamStatus{ID: "x", Members: []string{"Only"}}, MemberIndex: 5},
		},
	}
	if res := synthetic.Resolve("p-oob"); res == nil || res.MyMemberIndex != nil {
		t.Fatalf("expected nil MyMemberIndex for out-of-range index, got %+v", res)
	}
}

func TestBuildEventTeamSnapshotIncludesMemberRoles(t *testing.T) {
	event := &models.Event{
		ID:      "ev-roles",
		Modules: []models.Module{{ID: "m1", Type: models.ModuleTypeTeams, Name: "Teams", IsActive: true}},
	}
	activities := []models.TeamsActivity{{
		ID: "a1", EventID: "ev-roles", ModuleID: "m1", Status: "live",
		Config: models.TeamsConfig{
			Roles: []models.TeamRole{
				{ID: "r1", Name: "Responder"},
				{ID: "r2", Name: "Checker"},
			},
		},
		Teams: []models.ActivityTeam{{ID: "t1", Name: "Blue", Color: "#3B82F6"}},
		Entrants: []models.TeamsEntrant{
			{ParticipantID: "p1", Name: "Anna", TeamID: "t1"},
			{ParticipantID: "p2", Name: "Bob", TeamID: "t1"},
			{ParticipantID: "p3", Name: "Cara", TeamID: "t1"},
		},
		RoleAssignments: []models.TeamRoleAssignment{
			{TeamID: "t1", RoleID: "r1", ParticipantID: "p1"},
			{TeamID: "t1", RoleID: "r2", ParticipantID: "p3"},
		},
	}}
	snap := BuildEventTeamSnapshot(event, activities, nil)
	status := snap.Resolve("p2")
	if status == nil {
		t.Fatal("expected team status")
	}
	if !slices.Equal(status.MemberRoles, []string{"Responder", "", "Checker"}) {
		t.Fatalf("unexpected memberRoles: %v", status.MemberRoles)
	}
}
