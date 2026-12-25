package scriptureslip

import (
	"math/rand"
	"testing"
)

func TestLoadDefaultBankAndDifficultyFiltering(t *testing.T) {
	bank, err := LoadDefaultBank()
	if err != nil {
		t.Fatalf("LoadDefaultBank: %v", err)
	}

	for _, lang := range []string{"en", "ru", "ro"} {
		meta, err := bank.Meta(lang)
		if err != nil {
			t.Fatalf("Meta(%s): %v", lang, err)
		}
		if meta.TotalPuzzles < 1850 {
			t.Fatalf("lang %s total puzzles = %d, want >= 1850", lang, meta.TotalPuzzles)
		}
		if meta.Counts["flawed"] == 0 || meta.Counts["clean"] == 0 {
			t.Fatalf("lang %s counts = %+v", lang, meta.Counts)
		}
	}

	rng := rand.New(rand.NewSource(42))
	deck, err := bank.PickClassicDeck("ru", "medium", 10, rng)
	if err != nil {
		t.Fatal(err)
	}
	if len(deck) != 10 {
		t.Fatalf("classic deck len = %d, want 10", len(deck))
	}
	flawedCount := 0
	cleanCount := 0
	for _, p := range deck {
		if p.IsModified {
			flawedCount++
			if p.Difficulty != "medium" {
				t.Fatalf("expected medium difficulty on modified puzzle, got %q", p.Difficulty)
			}
		} else {
			cleanCount++
		}
	}
	if flawedCount == 0 || cleanCount == 0 {
		t.Fatalf("expected balanced flawed/clean mix, got flawed=%d clean=%d", flawedCount, cleanCount)
	}
}
