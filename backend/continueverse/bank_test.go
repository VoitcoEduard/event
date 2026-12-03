package continueverse

import (
	"math/rand"
	"testing"
)

func TestLoadDefaultBank(t *testing.T) {
	bank, err := LoadDefaultBank()
	if err != nil {
		t.Fatalf("LoadDefaultBank() failed: %v", err)
	}

	for _, tt := range []struct {
		lang        string
		translation string
	}{
		{"en", "KJV"},
		{"ru", "Синодальный"},
		{"ro", "Cornilescu"},
	} {
		meta, err := bank.Meta(tt.lang, false)
		if err != nil {
			t.Fatalf("Meta(%q) failed: %v", tt.lang, err)
		}
		if meta.Translation != tt.translation {
			t.Errorf("Meta(%q).Translation = %q, want %q", tt.lang, meta.Translation, tt.translation)
		}
		if meta.TotalItems < 60 {
			t.Errorf("Meta(%q).TotalItems = %d, want >= 60", tt.lang, meta.TotalItems)
		}
		for _, diff := range []string{"easy", "medium", "hard"} {
			if meta.Counts[diff] < 20 {
				t.Errorf("Meta(%q).Counts[%q] = %d, want >= 20", tt.lang, diff, meta.Counts[diff])
			}
		}
		if len(meta.Modes) != 4 {
			t.Errorf("Meta(%q).Modes = %v, want 4 modes", tt.lang, meta.Modes)
		}
	}
}

func TestPickDeckLadderAndSingleModes(t *testing.T) {
	bank, err := LoadDefaultBank()
	if err != nil {
		t.Fatalf("LoadDefaultBank() failed: %v", err)
	}
	rng := rand.New(rand.NewSource(42))

	deck, trans, err := bank.PickDeck("en", "ladder", 0, rng)
	if err != nil {
		t.Fatalf("PickDeck ladder failed: %v", err)
	}
	if trans != "KJV" {
		t.Errorf("translation = %q, want KJV", trans)
	}
	if len(deck) != 10 {
		t.Fatalf("ladder len = %d, want 10", len(deck))
	}
	wantDiffs := []string{
		"easy", "easy", "easy",
		"medium", "medium", "medium", "medium",
		"hard", "hard", "hard",
	}
	for i, item := range deck {
		if item.Difficulty != wantDiffs[i] {
			t.Errorf("ladder[%d].Difficulty = %q, want %q", i, item.Difficulty, wantDiffs[i])
		}
	}

	easyDeck, _, err := bank.PickDeck("ro", "easy", 5, rng)
	if err != nil {
		t.Fatalf("PickDeck easy failed: %v", err)
	}
	if len(easyDeck) != 5 {
		t.Fatalf("easy len = %d, want 5", len(easyDeck))
	}
	for i, item := range easyDeck {
		if item.Difficulty != "easy" {
			t.Errorf("easyDeck[%d].Difficulty = %q, want easy", i, item.Difficulty)
		}
	}

	defaultDeck, _, err := bank.PickDeck("ru", "hard", 0, rng)
	if err != nil {
		t.Fatalf("PickDeck hard default failed: %v", err)
	}
	if len(defaultDeck) != 10 {
		t.Fatalf("hard default len = %d, want 10", len(defaultDeck))
	}
}

func TestValidatePackErrors(t *testing.T) {
	if err := ValidatePack(nil, nil); err == nil {
		t.Fatal("expected error for nil pack")
	}
	if err := ValidatePack(&VersePack{Lang: "fr", Translation: "LSG"}, nil); err == nil {
		t.Fatal("expected error for unsupported lang")
	}
	if err := ValidatePack(&VersePack{Lang: "en", Translation: "NIV"}, nil); err == nil {
		t.Fatal("expected error for wrong translation")
	}
}
