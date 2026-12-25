package continueverse

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/mljudge"
)

type blockingMLProvider struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (p *blockingMLProvider) Enabled() bool { return true }
func (p *blockingMLProvider) Name() string  { return "blocking-test" }
func (p *blockingMLProvider) EvaluateDecisions(context.Context, mljudge.DecisionsRequest) (*mljudge.DecisionsResponse, error) {
	p.once.Do(func() { close(p.started) })
	<-p.release
	return nil, errors.New("test provider failure")
}
func (p *blockingMLProvider) EscalateInteraction(context.Context, mljudge.InteractionRequest) (*mljudge.InteractionResult, error) {
	return nil, nil
}

func TestSubmitAnswerReleasesSessionLockDuringAIJudge(t *testing.T) {
	provider := &blockingMLProvider{started: make(chan struct{}), release: make(chan struct{})}
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(provider.release) })
	bank, err := LoadDefaultBank()
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(bank, NewAIJudge(provider, nil))
	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{Lang: "en", Mode: "hard", RoundCount: 1})
	if err != nil {
		t.Fatal(err)
	}

	req := AnswerRequest{RoundIndex: 0, TypedText: "an unrelated answer"}
	result := make(chan error, 1)
	go func() {
		_, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, req)
		result <- err
	}()
	select {
	case <-provider.started:
	case <-time.After(time.Second):
		t.Fatal("AI judge did not start")
	}

	hintResult := make(chan error, 1)
	go func() {
		_, err := svc.UseHint(created.SessionID, created.SessionToken, 0)
		hintResult <- err
	}()
	select {
	case err := <-hintResult:
		if err != nil {
			t.Fatalf("UseHint during AI evaluation failed: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("UseHint blocked while AI judge was running")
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

	releaseOnce.Do(func() { close(provider.release) })
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("SubmitAnswer failed: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("SubmitAnswer did not finish after releasing AI judge")
	}
}

func TestSessionLifecycleAndNoLeak(t *testing.T) {
	bank, err := LoadDefaultBank()
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(bank, nil)

	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang: "en",
		Mode: "ladder",
	})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	if created.TotalRounds != 10 {
		t.Fatalf("TotalRounds = %d, want 10", created.TotalRounds)
	}
	if created.Round.Difficulty != "easy" || created.Round.InputMode != "choice" {
		t.Fatalf("round 0 = %+v, want easy/choice", created.Round)
	}
	if created.Round.Ref == "" {
		t.Fatal("easy round should include Ref")
	}
	if created.Round.HasHint {
		t.Fatal("easy round should have HasHint=false")
	}
	if len(created.Round.Options) != 4 {
		t.Fatalf("easy round options = %d, want 4", len(created.Round.Options))
	}

	// Ensure RoundView JSON never leaks sensitive fields
	rawRound, _ := json.Marshal(created.Round)
	roundJSON := string(rawRound)
	for _, forbidden := range []string{"missing", "acceptedAnswers", "context", "correctIndex"} {
		if strings.Contains(roundJSON, forbidden) {
			t.Fatalf("RoundView JSON leaked %q: %s", forbidden, roundJSON)
		}
	}

	// Hint on easy round should fail with ErrInvalidInput
	if _, err := svc.UseHint(created.SessionID, created.SessionToken, 0); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("hint on easy err = %v, want ErrInvalidInput", err)
	}

	// Wrong token -> ErrUnauthorized
	if _, err := svc.SubmitAnswer(context.Background(), created.SessionID, "bad-token", AnswerRequest{RoundIndex: 0}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("bad token err = %v, want ErrUnauthorized", err)
	}
}

func TestSessionMediumHintAndScoringAndHardAI(t *testing.T) {
	bank, err := LoadDefaultBank()
	if err != nil {
		t.Fatal(err)
	}

	provider := mljudge.NewGeminiProvider(mljudge.GeminiConfig{
		APIKey:  "test-key",
		BaseURL: "https://generativelanguage.googleapis.com",
	})
	provider.HTTPClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			payload, _ := json.Marshal(map[string]any{
				"answers": map[string]any{
					"verdict":             map[string]any{"choice": "correct", "confidence": 0.96},
					"is_accurate_meaning": map[string]any{"noul": 0.95},
					"is_prompt_injection": map[string]any{"noul": 0.01},
				},
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewReader(payload)),
				Header:     http.Header{"Content-Type": []string{"application/json"}},
			}, nil
		}),
	}
	ai := NewAIJudge(provider, nil)
	svc := NewService(bank, ai)

	// Test medium session with idempotent hint
	medSess, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:       "en",
		Mode:       "medium",
		RoundCount: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if medSess.Round.Ref != "" || !medSess.Round.HasHint {
		t.Fatalf("medium round should hide ref and have hint: %+v", medSess.Round)
	}

	hint1, err := svc.UseHint(medSess.SessionID, medSess.SessionToken, 0)
	if err != nil {
		t.Fatalf("UseHint failed: %v", err)
	}
	if hint1.Ref == "" || hint1.Hint == "" || hint1.MaskedText != "" || hint1.PointsMultiplier != 0.5 {
		t.Fatalf("unexpected medium hint: %+v", hint1)
	}
	// Idempotent second hint call
	hint2, err := svc.UseHint(medSess.SessionID, medSess.SessionToken, 0)
	if err != nil || hint2.Hint != hint1.Hint {
		t.Fatalf("second UseHint failed: %v", err)
	}

	// Test hard session with masked hint and AI upgrade
	hardSess, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:       "en",
		Mode:       "hard",
		RoundCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if hardSess.Round.InputMode != "type" || hardSess.Round.WordCount == 0 || len(hardSess.Round.Options) != 0 {
		t.Fatalf("unexpected hard round: %+v", hardSess.Round)
	}
	hardHint, err := svc.UseHint(hardSess.SessionID, hardSess.SessionToken, 0)
	if err != nil {
		t.Fatalf("hard UseHint failed: %v", err)
	}
	if hardHint.MaskedText == "" {
		t.Fatal("hard hint should populate MaskedText")
	}

	ans, err := svc.SubmitAnswer(context.Background(), hardSess.SessionID, hardSess.SessionToken, AnswerRequest{
		RoundIndex: 0,
		TypedText:  "paraphrased biblical continuation",
	})
	if err != nil {
		t.Fatalf("hard SubmitAnswer failed: %v", err)
	}
	if ans.Verdict != "correct" || ans.JudgeTier != "ai" {
		t.Fatalf("expected AI upgrade to correct, got verdict=%q tier=%q", ans.Verdict, ans.JudgeTier)
	}
	// 250 * 0.5 (hint) = 125
	if ans.PointsAwarded != 125 {
		t.Fatalf("PointsAwarded = %d, want 125", ans.PointsAwarded)
	}
	if !ans.Finished || ans.FinalSummary == nil {
		t.Fatalf("expected finished session with FinalSummary")
	}
	if ans.FinalSummary.HintsUsed != 1 || ans.FinalSummary.Accuracy != 100 {
		t.Fatalf("unexpected FinalSummary: %+v", ans.FinalSummary)
	}
}

func TestFinishSessionRejectsWhileEvaluating(t *testing.T) {
	bank, err := LoadDefaultBank()
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(bank, NewAIJudge(nil, nil))
	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:       "en",
		Mode:       "hard",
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
