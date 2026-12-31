package handlers

import (
	"testing"

	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/supplyhunt"
)

func TestPublicModuleStripsSupplyHuntSecretsAndScans(t *testing.T) {
	data, err := supplyhunt.DefaultModuleData()
	if err != nil {
		t.Fatalf("DefaultModuleData failed: %v", err)
	}
	st := supplyhunt.DefaultState()
	st.Scans = []models.SupplyHuntScan{{ID: "s1", TeamID: "t1", Code: "23K", Category: "true", IsValid: true}}
	data["supplyHunt"] = st
	data["judgeToken"] = "secret-token"

	pub := publicModule(models.Module{
		ID:   "m1",
		Type: models.ModuleTypeSupplyHunt,
		Name: "Supply Hunt",
		Data: data,
	})
	if _, hasQ := pub.Data["questions"]; hasQ {
		t.Fatalf("expected questions to be stripped from public supply_hunt module")
	}
	if _, hasToken := pub.Data["judgeToken"]; hasToken {
		t.Fatalf("expected judgeToken to be stripped from public supply_hunt module")
	}
	rawSH, ok := pub.Data["supplyHunt"].(map[string]any)
	if !ok {
		t.Fatalf("expected supplyHunt metadata to remain in public module")
	}
	if _, hasScans := rawSH["scans"]; hasScans {
		t.Fatalf("expected scans to be stripped from public supply_hunt module")
	}
}

func TestSupplyHuntSummariesAndScoring(t *testing.T) {
	st := supplyhunt.DefaultState()
	st.Scoring = models.SupplyHuntScoring{
		ValidPoints:      5,
		DistortedPenalty: 2,
		QuotePenalty:     3,
		AllowNegative:    false,
	}
	st.Scans = []models.SupplyHuntScan{
		{ID: "1", TeamID: "t1", Code: "23K", Category: "true", IsValid: true},
		{ID: "2", TeamID: "t1", Code: "24M", Category: "true", IsValid: true},
		{ID: "3", TeamID: "t1", Code: "24P", Category: "distorted", IsValid: false},
		{ID: "4", TeamID: "t2", Code: "24Y", Category: "quote", IsValid: false},
	}
	teams := []models.SupplyHuntTeam{
		{ID: "t1", Name: "Крепость 1"},
		{ID: "t2", Name: "Крепость 2"},
	}
	sums := st.ComputeSummaries(teams)
	if len(sums) != 2 {
		t.Fatalf("expected 2 summaries, got %d", len(sums))
	}
	if sums[0].TeamID != "t1" || sums[0].Score != 8 || sums[0].ValidCount != 2 || sums[0].DistortedCount != 1 {
		t.Fatalf("unexpected team 1 summary: %+v", sums[0])
	}
	if sums[1].TeamID != "t2" || sums[1].Score != 0 || sums[1].QuoteCount != 1 {
		t.Fatalf("expected team 2 clamped at 0, got %+v", sums[1])
	}

	st.Scoring.AllowNegative = true
	sumsNeg := st.ComputeSummaries(teams)
	if sumsNeg[1].Score != -3 {
		t.Fatalf("expected team 2 score -3 with allowNegative, got %d", sumsNeg[1].Score)
	}
}

func TestSupplyHuntDefaultScoring(t *testing.T) {
	st := supplyhunt.DefaultState()
	if st.Scoring.ValidPoints != 20 || st.Scoring.DistortedPenalty != 1 || st.Scoring.QuotePenalty != 0 {
		t.Fatalf("unexpected default scoring: %+v", st.Scoring)
	}
	st.Scans = []models.SupplyHuntScan{
		{ID: "1", TeamID: "t1", Code: "23K", Category: "true", IsValid: true},
		{ID: "2", TeamID: "t1", Code: "24P", Category: "distorted", IsValid: false},
		{ID: "3", TeamID: "t1", Code: "24Y", Category: "quote", IsValid: false},
	}
	sums := st.ComputeSummaries([]models.SupplyHuntTeam{{ID: "t1", Name: "Крепость 1"}})
	if len(sums) != 1 || sums[0].Score != 19 || sums[0].ValidCount != 1 || sums[0].DistortedCount != 1 || sums[0].QuoteCount != 1 {
		t.Fatalf("expected score 19 (20 − 1 − 0) with one of each category, got %+v", sums)
	}
}

func TestSupplyHuntDistortedHardCountsAsDistorted(t *testing.T) {
	st := supplyhunt.DefaultState()
	st.Scoring = models.SupplyHuntScoring{ValidPoints: 5, DistortedPenalty: 2, QuotePenalty: 7, AllowNegative: true}
	st.Scans = []models.SupplyHuntScan{
		{ID: "1", TeamID: "t1", Code: "24P", Category: "distorted_hard", IsValid: false},
	}
	sums := st.ComputeSummaries([]models.SupplyHuntTeam{{ID: "t1", Name: "Крепость 1"}})
	if len(sums) != 1 || sums[0].DistortedCount != 1 || sums[0].QuoteCount != 0 || sums[0].Score != -2 {
		t.Fatalf("expected distorted_hard counted as distorted with -2, got %+v", sums)
	}
}

func TestDecodeSupplyHuntStateStripsRemovedRoles(t *testing.T) {
	legacy := models.SupplyHuntState{
		RoleSchedule: []models.SupplyHuntRoleRule{
			{ID: "r2", FromQuestion: 7, ToQuestion: 12, Roles: []string{"Страж", "Повар"}},
			{ID: "r10", FromQuestion: 55, ToQuestion: 60, Roles: []string{"Писчий", "Кормчий"}},
		},
		RoleOverride: &models.SupplyHuntRoleOverride{Active: true, Roles: []string{"Страж"}, Label: "Страж"},
	}
	mod := &models.Module{Data: map[string]any{"supplyHunt": legacy}}
	st := decodeSupplyHuntState(mod)
	if st.RoleOverride != nil {
		t.Fatalf("expected Страж-only override cleared on decode, got %+v", st.RoleOverride)
	}
	for _, rule := range st.RoleSchedule {
		for _, role := range rule.Roles {
			if role == "Страж" || role == "Кормчий" {
				t.Fatalf("removed role %q survived decode in %+v", role, rule)
			}
		}
	}
	active := st.ResolveActiveRole(6)
	if active == nil || active.Label != "Повар" {
		t.Fatalf("expected active role Повар at Q7, got %+v", active)
	}
}

func TestTeamPublicSupplyHuntScansIsolatesTeamAndStripsRecipients(t *testing.T) {
	scans := []models.SupplyHuntScan{
		{ID: "s1", TeamID: "t1", Code: "23K", Category: "true", IsValid: true, ScannedBy: "Anna", Recipients: []string{"p1", "p2"}},
		{ID: "s2", TeamID: "t2", Code: "24M", Category: "quote", IsValid: false, ScannedBy: "Bob", Recipients: []string{"p3"}},
	}
	got := teamPublicSupplyHuntScans(scans, "t1")
	if len(got) != 1 || got[0].ID != "s1" || got[0].ScannedBy != "Anna" {
		t.Fatalf("unexpected team scans: %+v", got)
	}
	if len(got[0].Recipients) != 0 {
		t.Fatalf("expected recipients stripped from player scan payload, got %+v", got[0].Recipients)
	}
}
