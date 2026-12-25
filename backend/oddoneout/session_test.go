package oddoneout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	mathrand "math/rand"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

func buildTestBank(t *testing.T) *Bank {
	t.Helper()
	var puzzles []Puzzle
	diffs := []string{"easy", "medium", "hard", "very_subtle"}
	for _, diff := range diffs {
		for i := 0; i < 10; i++ {
			puzzles = append(puzzles, Puzzle{
				ID:          fmt.Sprintf("en-%s-%d", diff, i),
				Difficulty:  diff,
				Mode:        "classic",
				Category:    "people",
				Items:       [3]string{fmt.Sprintf("A-%s-%d", diff, i), fmt.Sprintf("B-%s-%d", diff, i), fmt.Sprintf("C-%s-%d", diff, i)},
				OddIndex:    2,
				Hint:        "Check their calling",
				CommonTrait: "First two share a trait",
				Explanation: "The third item is distinct.",
				Refs:        []string{"Genesis 1:1"},
			})
		}
	}
	for i := 0; i < 8; i++ {
		p := testOpenPuzzle()
		p.ID = fmt.Sprintf("en-exp-%d", i)
		puzzles = append(puzzles, p)
	}

	raw, err := json.Marshal(PuzzlePack{
		Lang:        "en",
		Translation: "KJV",
		Puzzles:     puzzles,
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

type blockingJudgeBackend struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (b *blockingJudgeBackend) Enabled() bool { return true }
func (b *blockingJudgeBackend) EvaluateDecision(context.Context, DecisionRequest) (*DecisionAPIResponse, error) {
	b.once.Do(func() { close(b.started) })
	<-b.release
	return &DecisionAPIResponse{}, nil
}
func (b *blockingJudgeBackend) EscalateReasoning(context.Context, EscalationRequest) (*EscalationResult, error) {
	return nil, nil
}

func TestSubmitAnswerReleasesSessionLockDuringAIJudge(t *testing.T) {
	backend := &blockingJudgeBackend{started: make(chan struct{}), release: make(chan struct{})}
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(backend.release) })
	svc := NewService(buildTestBank(t), NewHybridJudge(backend))
	svc.rng = mathrand.New(mathrand.NewSource(42))
	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{Lang: "en", Mode: "expert", RoundCount: 1})
	if err != nil {
		t.Fatal(err)
	}

	selectedIndex := -1
	for i, item := range created.Round.Items {
		if item == "David" {
			selectedIndex = i
			break
		}
	}
	if selectedIndex < 0 {
		t.Fatalf("could not find valid odd item in %v", created.Round.Items)
	}
	req := AnswerRequest{RoundIndex: 0, SelectedIndex: selectedIndex, ReasonText: "A meaningful reason"}
	result := make(chan error, 1)
	go func() {
		_, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, req)
		result <- err
	}()

	select {
	case <-backend.started:
	case <-time.After(time.Second):
		t.Fatal("AI judge did not start")
	}

	duplicate := make(chan error, 1)
	go func() {
		_, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, req)
		duplicate <- err
	}()
	select {
	case err := <-duplicate:
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("duplicate submit error = %v, want ErrConflict", err)
		}
	case <-time.After(time.Second):
		t.Fatal("duplicate submit blocked while AI judge was running")
	}

	createdAgain := make(chan error, 1)
	go func() {
		_, err := svc.CreateSession(context.Background(), CreateSessionRequest{Lang: "en", Mode: "expert", RoundCount: 1})
		createdAgain <- err
	}()
	select {
	case err := <-createdAgain:
		if err != nil {
			t.Fatalf("creating another session failed: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("creating another session blocked behind the AI judge")
	}

	releaseOnce.Do(func() { close(backend.release) })
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("SubmitAnswer failed: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("SubmitAnswer did not finish after releasing AI judge")
	}
}

func TestSessionClassicScoringHintAndErrors(t *testing.T) {
	bank := buildTestBank(t)
	svc := NewService(bank, nil)
	svc.rng = mathrand.New(mathrand.NewSource(42))

	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:       "en",
		Mode:       "easy",
		RoundCount: 2,
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	if created.TotalRounds != 2 || created.Round == nil || !created.Round.HasHint {
		t.Fatalf("unexpected create response: %+v", created)
	}

	// Wrong token -> ErrUnauthorized
	if _, err := svc.UseHint(created.SessionID, "wrong-token", 0); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}

	// Out-of-order round -> ErrInvalidInput
	if _, err := svc.UseHint(created.SessionID, created.SessionToken, 1); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

	// Use hint on round 0 -> 0.5x multiplier
	hintResp, err := svc.UseHint(created.SessionID, created.SessionToken, 0)
	if err != nil || hintResp.PointsMultiplier != 0.5 {
		t.Fatalf("UseHint failed: resp=%+v err=%v", hintResp, err)
	}

	// Find which displayed index corresponds to original oddIndex 2 (item starts with "C-")
	correctDispIdx := -1
	for i, item := range created.Round.Items {
		if len(item) >= 2 && item[:2] == "C-" {
			correctDispIdx = i
			break
		}
	}
	if correctDispIdx == -1 {
		t.Fatalf("could not locate odd item in %v", created.Round.Items)
	}

	ans0, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{
		RoundIndex:    0,
		SelectedIndex: correctDispIdx,
	})
	if err != nil {
		t.Fatalf("SubmitAnswer round 0 failed: %v", err)
	}
	if ans0.Verdict != "correct" || ans0.PointsAwarded != 50 || ans0.Streak != 1 || ans0.Finished {
		t.Fatalf("unexpected round 0 answer: %+v", ans0)
	}
	if ans0.MatchedSolution == nil || ans0.MatchedSolution.OddIndex != correctDispIdx {
		t.Fatalf("matchedSolution oddIndex mismatch: %+v, want %d", ans0.MatchedSolution, correctDispIdx)
	}

	// Duplicate round 0 submission -> ErrConflict
	if _, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{
		RoundIndex:    0,
		SelectedIndex: correctDispIdx,
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate round, got %v", err)
	}

	// Round 1 without hint -> 100 + 25 streak bonus = 125
	correctDispIdx1 := -1
	for i, item := range ans0.NextRound.Items {
		if len(item) >= 2 && item[:2] == "C-" {
			correctDispIdx1 = i
			break
		}
	}
	ans1, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{
		RoundIndex:    1,
		SelectedIndex: correctDispIdx1,
	})
	if err != nil {
		t.Fatalf("SubmitAnswer round 1 failed: %v", err)
	}
	if !ans1.Finished || ans1.PointsAwarded != 125 || ans1.TotalScore != 175 || ans1.Summary == nil {
		t.Fatalf("unexpected round 1 answer: %+v", ans1)
	}
	if ans1.Summary.HintsUsed != 1 || ans1.Summary.MaxStreak != 2 || ans1.Summary.CorrectCount != 2 {
		t.Fatalf("unexpected summary: %+v", ans1.Summary)
	}
}

func TestFinishSessionRejectsWhileEvaluating(t *testing.T) {
	bank := buildTestBank(t)
	svc := NewService(bank, NewHybridJudge(nil))
	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:       "en",
		Mode:       "easy",
		RoundCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}

	managed, err := svc.store.Get(created.SessionID, created.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	managed.Lock()
	managed.State.rounds[0].evaluating = true
	managed.Unlock()

	if _, _, err := svc.Builtin().FinishSession(context.Background(), created.SessionID, created.SessionToken); !errors.Is(err, ErrConflict) {
		t.Fatalf("FinishSession while evaluating = %v, want ErrConflict", err)
	}

	managed.Lock()
	managed.State.rounds[0].evaluating = false
	managed.Unlock()

	if _, _, err := svc.Builtin().FinishSession(context.Background(), created.SessionID, created.SessionToken); err != nil {
		t.Fatalf("FinishSession after evaluation = %v, want nil", err)
	}
}
