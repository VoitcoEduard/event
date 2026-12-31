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
