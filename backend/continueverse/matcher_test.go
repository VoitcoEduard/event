package continueverse

import "testing"

func TestNormalizeText(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"  I shall not want!  ", "i shall not want"},
		{"«Всякий, кто...» — Ёжик", "всякий кто ежик"},
		{"Împărăția, viața și adevărul; șăîțţş", "imparatia viata si adevarul saitts"},
	}
	for _, tt := range tests {
		if got := NormalizeText(tt.in); got != tt.want {
			t.Errorf("NormalizeText(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestEvaluateTypedAnswer(t *testing.T) {
	item := VerseItem{
		Missing:         "that whosoever believeth in him should not perish, but have everlasting life.",
		AcceptedAnswers: []string{"that whoever believes in him should not perish but have everlasting life"},
		Keywords:        []string{"believeth", "perish", "everlasting", "life"},
	}

	// Exact normalized match
	exact := EvaluateTypedAnswer(item, "That whoever believes in him should not perish, but have everlasting life!")
	if exact.Verdict != "correct" || exact.JudgeTier != "exact" || exact.Similarity != 1.0 {
		t.Fatalf("exact got %+v", exact)
	}

	// Fuzzy match (>= 0.85)
	fuzzy := EvaluateTypedAnswer(item, "that whoever believes in him shoud not perish but have everlastng life")
	if fuzzy.Verdict != "correct" || fuzzy.JudgeTier != "fuzzy" || fuzzy.Similarity < 0.85 {
		t.Fatalf("fuzzy got %+v", fuzzy)
	}

	// Partial match (keyword hits + >= 0.45)
	partial := EvaluateTypedAnswer(item, "believes in him not perish everlasting life")
	if partial.Verdict != "partial" {
		t.Fatalf("partial got %+v", partial)
	}

	// Incorrect match
	incorrect := EvaluateTypedAnswer(item, "something completely unrelated to this verse")
	if incorrect.Verdict != "incorrect" {
		t.Fatalf("incorrect got %+v", incorrect)
	}
}

func TestBuildWordDiff(t *testing.T) {
	diff := BuildWordDiff("I shall not want.", "I shll want")
	if len(diff) != 4 {
		t.Fatalf("len(diff) = %d, want 4", len(diff))
	}
	if diff[0].Status != "matched" {
		t.Errorf("word 0 = %+v, want matched", diff[0])
	}
	if diff[1].Status != "close" {
		t.Errorf("word 1 = %+v, want close", diff[1])
	}
	if diff[2].Status != "missed" {
		t.Errorf("word 2 = %+v, want missed", diff[2])
	}
	if diff[3].Status != "matched" {
		t.Errorf("word 3 = %+v, want matched", diff[3])
	}
}

func TestBuildHintMask(t *testing.T) {
	got := BuildHintMask("I shall not want.")
	want := "I s____ n__ w___."
	if got != want {
		t.Errorf("BuildHintMask = %q, want %q", got, want)
	}

	ruGot := BuildHintMask("дабы всякий, не погиб.")
	ruWant := "д___ в_____, н_ п____."
	if ruGot != ruWant {
		t.Errorf("BuildHintMask RU = %q, want %q", ruGot, ruWant)
	}
}
