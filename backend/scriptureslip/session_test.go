package scriptureslip

import (
	"context"
	"testing"
)

func TestEndlessLivesAndScoring(t *testing.T) {
	svc, err := NewServiceFromEnv()
	if err != nil {
		t.Fatal(err)
	}

	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang: "ru",
		Mode: "endless",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Lives != 3 || created.TotalRounds != 0 || created.Round == nil {
		t.Fatalf("unexpected create response: %+v", created)
	}

	// Play until 3 lives lost
	roundIdx := 0
	for {
		managed, err := svc.store.Get(created.SessionID, created.SessionToken)
		if err != nil {
			t.Fatal(err)
		}
		p := managed.State.current.puzzle
		var req AnswerRequest
		req.RoundIndex = roundIdx

		if roundIdx == 0 {
			// Answer round 0 correctly
			if p.IsModified {
				for _, w := range managed.State.current.words {
					if w.Start == p.FlawedStart {
						idx := w.Index
						req.Choice = "word"
						req.WordIndex = &idx
						break
					}
				}
			} else {
				req.Choice = "authentic"
			}
		} else {
			// Intentionally lose a life via giveup
			req.Choice = "giveup"
		}

		resp, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, req)
		if err != nil {
			t.Fatalf("SubmitAnswer round %d: %v", roundIdx, err)
		}
		if roundIdx == 0 {
			if !resp.Correct || resp.PointsAwarded <= 0 || resp.Lives != 3 {
				t.Fatalf("expected correct round 0, got %+v", resp)
			}
		}
		if resp.Finished {
			if resp.Lives != 0 || resp.FinalSummary == nil || resp.FinalSummary.RoundsPlayed != 4 {
				t.Fatalf("unexpected final summary: %+v", resp)
			}
			break
		}
		roundIdx++
		if roundIdx > 10 {
			t.Fatal("infinite loop")
		}
	}
}

func TestClassicDeckSession(t *testing.T) {
	svc, err := NewServiceFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:       "en",
		Mode:       "classic",
		Difficulty: "easy",
		RoundCount: 4,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.TotalRounds != 4 {
		t.Fatalf("totalRounds = %d, want 4", created.TotalRounds)
	}

	for i := 0; i < 4; i++ {
		resp, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{
			RoundIndex: i,
			Choice:     "authentic",
		})
		if err != nil {
			t.Fatal(err)
		}
		if i == 3 && !resp.Finished {
			t.Fatal("expected finished on round 3")
		}
	}
}
