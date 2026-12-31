package supplyhunt

import (
	"testing"

	"github.com/user/go-expo-sample/backend/models"
)

func TestCatalogIntegrity(t *testing.T) {
	meta, err := Meta()
	if err != nil {
		t.Fatalf("Meta() failed: %v", err)
	}
	if meta.TotalCards != 400 {
		t.Fatalf("expected 400 cards, got %d", meta.TotalCards)
	}
	if meta.FileSHA256 != ExpectedFileSHA256 {
		t.Fatalf("unexpected file sha256: %s", meta.FileSHA256)
	}
	if meta.SHA256ByCode != ExpectedByCodeSHA256 {
		t.Fatalf("unexpected sha256ByCode: %s", meta.SHA256ByCode)
	}

	c1, ok, err := Lookup("23k")
	if err != nil || !ok {
		t.Fatalf("expected 23K to be found, ok=%v err=%v", ok, err)
	}
	if !c1.IsValid || c1.Category != "true" {
		t.Fatalf("expected 23K to be valid true verse, got %+v", c1)
	}

	c2, ok, err := Lookup(" 24P ")
	if err != nil || !ok {
		t.Fatalf("expected 24P to be found, ok=%v err=%v", ok, err)
	}
	if c2.IsValid || c2.Category != "distorted" || c2.FlawedWord != "людям" || c2.OriginalWord != "отцам" {
		t.Fatalf("unexpected distorted card 24P: %+v", c2)
	}

	c3, ok, err := Lookup("24Y")
	if err != nil || !ok {
		t.Fatalf("expected 24Y to be found, ok=%v err=%v", ok, err)
	}
	if c3.IsValid || c3.Category != "quote" {
		t.Fatalf("unexpected quote card 24Y: %+v", c3)
	}

	if _, ok, err := Lookup("ZZZ"); err != nil || ok {
		t.Fatalf("expected ZZZ to be missing, ok=%v err=%v", ok, err)
	}
}

func TestDefaultQuestionsAndSchedule(t *testing.T) {
	all, err := DefaultQuestions(0)
	if err != nil {
		t.Fatalf("DefaultQuestions(0) failed: %v", err)
	}
	if len(all) != 80 {
		t.Fatalf("expected 80 questions, got %d", len(all))
	}
	for i, q := range all {
		if len(q.Answers) != 4 || q.CorrectIndex < 0 || q.CorrectIndex > 3 || q.TimeLimit != 15 {
			t.Fatalf("question %d invalid: %+v", i+1, q)
		}
	}

	st := DefaultState()
	r1 := st.ResolveActiveRole(0)
	if r1 == nil || len(r1.Roles) != 2 || r1.Roles[0] != "Плотник" || r1.NextAt != 7 {
		t.Fatalf("unexpected active role for Q1: %+v", r1)
	}
	st.RoleOverride = &models.SupplyHuntRoleOverride{Active: true, Roles: []string{"Врачеватель", "Повар"}}
	ro := st.ResolveActiveRole(0)
	if ro == nil || !ro.IsOverride || ro.Label != "Врачеватель и Повар" {
		t.Fatalf("unexpected override role: %+v", ro)
	}
}

func TestRemovedRolesAbsentFromDefaultsAndLegacyState(t *testing.T) {
	for _, role := range GarrisonRoles {
		if role == "Страж" || role == "Кормчий" {
			t.Fatalf("removed role %q still in GarrisonRoles: %v", role, GarrisonRoles)
		}
	}
	for _, rule := range DefaultRoleSchedule() {
		for _, role := range rule.Roles {
			if role == "Страж" || role == "Кормчий" {
				t.Fatalf("removed role %q still in schedule rule %+v", role, rule)
			}
		}
	}

	// A module saved before the removal still carries the old roles in its
	// schedule and in a manual override; stripping must clean both.
	legacy := models.SupplyHuntState{
		RoleSchedule: []models.SupplyHuntRoleRule{
			{ID: "r2", FromQuestion: 7, ToQuestion: 12, Roles: []string{"Страж", "Повар"}},
			{ID: "r5", FromQuestion: 25, ToQuestion: 30, Roles: []string{"Пастырь", "Кормчий"}, Label: "Пастырь и Кормчий"},
		},
		RoleOverride: &models.SupplyHuntRoleOverride{Active: true, Roles: []string{"Страж"}, Label: "Страж"},
	}
	StripRemovedRoles(&legacy)
	if len(legacy.RoleSchedule) != 2 {
		t.Fatalf("expected both schedule rules kept, got %+v", legacy.RoleSchedule)
	}
	if got := legacy.RoleSchedule[0].Roles; len(got) != 1 || got[0] != "Повар" {
		t.Fatalf("expected r2 cleaned to [Повар], got %v", got)
	}
	if got := legacy.RoleSchedule[1].Roles; len(got) != 1 || got[0] != "Пастырь" {
		t.Fatalf("expected r5 cleaned to [Пастырь], got %v", got)
	}
	if legacy.RoleSchedule[1].Label != "Пастырь" {
		t.Fatalf("expected r5 label cleaned to Пастырь, got %q", legacy.RoleSchedule[1].Label)
	}
	if legacy.RoleOverride != nil {
		t.Fatalf("expected Страж-only override cleared, got %+v", legacy.RoleOverride)
	}
	active := legacy.ResolveActiveRole(6)
	if active == nil || len(active.Roles) != 1 || active.Roles[0] != "Повар" {
		t.Fatalf("expected active role Повар at Q7 after cleaning, got %+v", active)
	}
}
