package truename

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	mathrand "math/rand"
	"testing"
	"testing/fstest"
)

func buildTestBank(t *testing.T) *Bank {
	t.Helper()
	var items []Item
	diffs := []string{"easy", "medium", "hard"}
	for _, diff := range diffs {
		for i := 0; i < 20; i++ {
			isTrue := i%2 == 0
			var refs []string
			if isTrue {
				refs = []string{"Gen 1:1"}
			}
			items = append(items, Item{
				ID:         fmt.Sprintf("en-%s-%03d", diff, i+1),
				Name:       fmt.Sprintf("Name-%s-%03d", diff, i+1),
				IsTrue:     isTrue,
				Difficulty: diff,
				Category:   "person",
				Summary:    fmt.Sprintf("Summary for %s-%03d", diff, i+1),
				Refs:       refs,
			})
		}
		// Add place/other items so topic="other" is also testable.
		for i := 0; i < 4; i++ {
			isTrue := i%2 == 0
			cat := "place"
			if i >= 2 {
				cat = "other"
			}
			var refs []string
			if isTrue {
				refs = []string{"Exod 1:1"}
			}
			items = append(items, Item{
				ID:         fmt.Sprintf("en-%s-other-%03d", diff, i+1),
				Name:       fmt.Sprintf("Other-%s-%03d", diff, i+1),
				IsTrue:     isTrue,
				Difficulty: diff,
				Category:   cat,
				Summary:    fmt.Sprintf("Other summary for %s-%03d", diff, i+1),
				Refs:       refs,
			})
		}
	}

	raw, err := json.Marshal(ItemPack{
		Lang:        "en",
		Translation: "KJV",
		Items:       items,
	})
	if err != nil {
		t.Fatal(err)
	}

	bank, err := LoadBankFromFS(fstest.MapFS{
		"data/en.json": &fstest.MapFile{Data: raw},
	})
	if err != nil {
		t.Fatalf("LoadBankFromFS failed: %v", err)
	}
	return bank
}

func boolPtr(b bool) *bool { return &b }

func TestSessionLifecycleScoringStreaksAndNoLeak(t *testing.T) {
	bank := buildTestBank(t)
	svc := NewService(bank)
	svc.rng = mathrand.New(mathrand.NewSource(42))

	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:       "en",
		Mode:       "ladder",
		RoundCount: 6,
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	if created.TotalRounds != 6 || created.Round == nil {
		t.Fatalf("unexpected create response: %+v", created)
	}

	// Ensure RoundView never leaks isTrue, summary, or refs in JSON.
	roundJSON, err := json.Marshal(created.Round)
	if err != nil {
		t.Fatal(err)
	}
	var roundMap map[string]any
	if err := json.Unmarshal(roundJSON, &roundMap); err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"isTrue", "summary", "refs"} {
		if _, exists := roundMap[forbidden]; exists {
			t.Fatalf("round JSON leaked forbidden field %q: %s", forbidden, string(roundJSON))
		}
	}

	// Auth rejections.
	if _, err := svc.SubmitAnswer(context.Background(), created.SessionID, "", AnswerRequest{RoundIndex: 0, Guess: boolPtr(true)}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("empty token: got %v, want ErrUnauthorized", err)
	}
	if _, err := svc.SubmitAnswer(context.Background(), created.SessionID, "wrong", AnswerRequest{RoundIndex: 0, Guess: boolPtr(true)}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("wrong token: got %v, want ErrUnauthorized", err)
	}
	if _, err := svc.SubmitAnswer(context.Background(), "missing-id", created.SessionToken, AnswerRequest{RoundIndex: 0, Guess: boolPtr(true)}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing session: got %v, want ErrNotFound", err)
	}

	// Out-of-order round -> ErrInvalidInput.
	if _, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{RoundIndex: 1, Guess: boolPtr(true)}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("out-of-order round: got %v, want ErrInvalidInput", err)
	}

	// Missing guess -> ErrInvalidInput.
	if _, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{RoundIndex: 0}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("missing guess: got %v, want ErrInvalidInput", err)
	}

	// Play all 6 rounds: look up actual truth from session state to test exact scoring & streak cap.
	managed, err := svc.store.Get(created.SessionID, created.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	sess := managed.State
	expectedTotal := 0
	var lastResp *AnswerResponse
	for i := 0; i < 6; i++ {
		actual := sess.rounds[i].item
		guess := actual.IsTrue
		// Make round 4 wrong to test streak reset!
		if i == 4 {
			guess = !actual.IsTrue
		}

		resp, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{
			RoundIndex: i,
			Guess:      boolPtr(guess),
		})
		if err != nil {
			t.Fatalf("SubmitAnswer round %d failed: %v", i, err)
		}

		if i == 0 {
			// Duplicate submission -> ErrConflict
			if _, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{
				RoundIndex: 0,
				Guess:      boolPtr(guess),
			}); !errors.Is(err, ErrConflict) {
				t.Fatalf("duplicate round 0: got %v, want ErrConflict", err)
			}
		}

		if i != 4 {
			base := basePointsByDifficulty[actual.Difficulty]
			bonus := 0
			if resp.Streak >= 2 {
				bonus = 25 * min(resp.Streak-1, 4)
			}
			expectedTotal += base + bonus
			if !resp.IsCorrect || resp.StreakBonus != bonus || resp.PointsAwarded != base+bonus {
				t.Fatalf("round %d unexpected scoring: %+v", i, resp)
			}
		} else {
			if resp.IsCorrect || resp.Streak != 0 || resp.PointsAwarded != 0 || resp.MaxStreak != 4 {
				t.Fatalf("round 4 unexpected miss behavior: %+v", resp)
			}
		}

		if i < 5 {
			if resp.Finished || resp.NextRound == nil || resp.FinalSummary != nil {
				t.Fatalf("round %d should not be finished: %+v", i, resp)
			}
		}
		lastResp = resp
	}

	if !lastResp.Finished || lastResp.NextRound != nil || lastResp.FinalSummary == nil {
		t.Fatalf("final round should be finished with summary: %+v", lastResp)
	}
	if lastResp.FinalSummary.TotalScore != expectedTotal ||
		lastResp.FinalSummary.CorrectCount != 5 ||
		lastResp.FinalSummary.IncorrectCount != 1 ||
		lastResp.FinalSummary.TotalRounds != 6 ||
		lastResp.FinalSummary.Accuracy != 83 ||
		lastResp.FinalSummary.MaxStreak != 4 ||
		len(lastResp.FinalSummary.History) != 6 {
		t.Fatalf("unexpected finalSummary: %+v", lastResp.FinalSummary)
	}

	// Submitting after finish -> ErrConflict.
	if _, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{
		RoundIndex: 5,
		Guess:      boolPtr(true),
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("post-finish submit: got %v, want ErrConflict", err)
	}
}

func TestSessionTopicFiltering(t *testing.T) {
	bank := buildTestBank(t)
	svc := NewService(bank)
	svc.rng = mathrand.New(mathrand.NewSource(7))

	// Default topic -> people
	peopleSess, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:       "en",
		Mode:       "random",
		RoundCount: 6,
	})
	if err != nil {
		t.Fatalf("CreateSession default topic failed: %v", err)
	}
	if peopleSess.Topic != TopicPeople || peopleSess.Round.Category != "person" {
		t.Fatalf("expected default people topic, got topic=%q category=%q", peopleSess.Topic, peopleSess.Round.Category)
	}

	// Explicit other topic -> place/other only
	otherSess, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:       "en",
		Topic:      TopicOther,
		Mode:       "random",
		RoundCount: 6,
	})
	if err != nil {
		t.Fatalf("CreateSession other topic failed: %v", err)
	}
	if otherSess.Topic != TopicOther || otherSess.Round.Category == "person" {
		t.Fatalf("expected other topic with non-person category, got topic=%q category=%q", otherSess.Topic, otherSess.Round.Category)
	}

	// Invalid topic -> ErrInvalidInput
	if _, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:  "en",
		Topic: "invalid",
		Mode:  "random",
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid topic: got %v, want ErrInvalidInput", err)
	}
}
