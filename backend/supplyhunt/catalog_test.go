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
