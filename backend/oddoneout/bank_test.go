package oddoneout

import "testing"

func TestLoadDefaultBank(t *testing.T) {
	bank, err := LoadDefaultBank()
	if err != nil {
		t.Fatalf("LoadDefaultBank() failed: %v", err)
	}

	for _, lang := range []string{"en", "ru", "ro"} {
		meta, err := bank.Meta(lang, false)
		if err != nil {
			t.Fatalf("Meta(%q) failed: %v", lang, err)
		}
		if meta.Counts["easy"] < 10 || meta.Counts["medium"] < 10 || meta.Counts["hard"] < 10 || meta.Counts["very_subtle"] < 10 || meta.Counts["expert"] < 8 {
			t.Fatalf("lang %q insufficient counts: %+v", lang, meta.Counts)
		}

		deck, err := bank.PickDeck(lang, "ladder", nil)
		if err != nil || len(deck) != 10 {
			t.Fatalf("PickDeck(%q, ladder) = (%d, %v), want 10", lang, len(deck), err)
		}
		expertDeck, err := bank.PickDeck(lang, "expert", nil)
		if err != nil || len(expertDeck) != 6 {
			t.Fatalf("PickDeck(%q, expert) = (%d, %v), want 6", lang, len(expertDeck), err)
		}
	}
}
