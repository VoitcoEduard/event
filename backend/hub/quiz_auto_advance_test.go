package hub

import (
	"encoding/json"
	"testing"

	"github.com/user/go-expo-sample/backend/models"
)

func TestAutoAdvanceQuizLifecycleSkipsPresentingAndAdvances(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.CreateSession("m-auto", "e1")

	player := &Client{
		ModuleID:    "m-auto",
		PlayerID:    "p1",
		quizBinding: &quizPlayerBinding{eventID: "e1", moduleID: "m-auto", playerID: "p1"},
		send:        make(chan []byte, 32),
	}
	host := &Client{ModuleID: "m-auto", IsHost: true, send: make(chan []byte, 32)}
	h.Register(host)
	h.Register(player)

	h.mu.Lock()
	h.sessions["m-auto"].Players["p1"] = &models.Player{ID: "p1", Nickname: "Alice"}
	h.sessions["m-auto"].Players["p2"] = &models.Player{ID: "p2", Nickname: "Bob"}
	h.mu.Unlock()

	questions := []models.QuizQuestion{
		{ID: "q0", Type: "classic", Text: "Q0", Answers: []string{"A", "B"}, CorrectIndex: 1, TimeLimit: 0, ExplainTime: 5, ScoringConfig: models.ScoringConfig{MaxPoints: 100}},
		{ID: "q1", Type: "classic", Text: "Q1", Answers: []string{"C", "D"}, CorrectIndex: 0, TimeLimit: 12, ExplainTime: 5, ScoringConfig: models.ScoringConfig{MaxPoints: 100}},
	}

	sess, err := h.StartQuizSessionWithMode("m-auto", "e1", questions, nil, true)
	if err != nil {
		t.Fatalf("StartQuizSessionWithMode: %v", err)
	}
	if sess.State != "question-active" || !sess.AutoAdvance || sess.CurrentIndex != 0 {
		t.Fatalf("expected direct question-active auto session, got state=%s auto=%v idx=%d", sess.State, sess.AutoAdvance, sess.CurrentIndex)
	}
	if got := sess.QuestionWindows[0].EndTime - sess.QuestionWindows[0].StartTime; got != AutoAdvanceDefaultQuestionSeconds {
		t.Fatalf("expected default 15s window in auto mode, got %ds", got)
	}

	var sawActive bool
	for len(player.send) > 0 {
		raw := <-player.send
		var msg struct {
			Type    string         `json:"type"`
			Payload map[string]any `json:"payload"`
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatal(err)
		}
		if msg.Type == "cmd:state" && msg.Payload["state"] == "question-active" {
			sawActive = true
			if msg.Payload["autoAdvance"] != true || msg.Payload["timeLimit"] != float64(15) {
				t.Fatalf("unexpected auto cmd:state payload: %s", raw)
			}
			if _, ok := msg.Payload["deadline"].(float64); !ok {
				t.Fatalf("missing deadline in auto cmd:state: %s", raw)
			}
			if _, ok := msg.Payload["serverNow"].(float64); !ok {
				t.Fatalf("missing serverNow in auto cmd:state: %s", raw)
			}
		}
	}
	if !sawActive {
		t.Fatal("player did not receive question-active cmd:state")
	}

	h.mu.Lock()
	s := h.sessions["m-auto"]
	s.Streaks["p1"] = 2
	s.Streaks["p2"] = 3
	s.AnsweredPlayerIDs["p1"] = struct{}{}
	pendingResults := h.quizTimers["m-auto"]
	if pendingResults == nil || pendingResults.phase != quizPhaseResults {
		h.mu.Unlock()
		t.Fatalf("expected armed results timer, got %+v", pendingResults)
	}
	h.mu.Unlock()

	h.autoShowResults("m-auto", pendingResults)

	h.mu.RLock()
	pendingAdvance := h.quizTimers["m-auto"]
	stateAfterResults := h.sessions["m-auto"].State
	h.mu.RUnlock()
	if stateAfterResults != "results" || pendingAdvance == nil || pendingAdvance.phase != quizPhaseAdvance {
		t.Fatalf("expected results state with advance timer, got state=%s timer=%+v", stateAfterResults, pendingAdvance)
	}

	proj := &Client{send: make(chan []byte, 16)}
	h.Register(proj)
	h.mu.Lock()
	h.processProjectorJoin(proj, ClientMessage{Payload: map[string]any{"moduleId": "m-auto", "eventId": "e1"}})
	h.mu.Unlock()
	var sawProjRevealTimer bool
	for len(proj.send) > 0 {
		raw := <-proj.send
		var msg struct {
			Type    string         `json:"type"`
			Payload map[string]any `json:"payload"`
		}
		if err := json.Unmarshal(raw, &msg); err == nil && msg.Type == "cmd:state" {
			if msg.Payload["state"] == "results" && msg.Payload["autoAdvance"] == true && msg.Payload["timeLimit"] == float64(AutoAdvanceRevealSeconds) && msg.Payload["deadline"] != nil {
				sawProjRevealTimer = true
			}
		}
	}
	if !sawProjRevealTimer {
		t.Fatal("late-joining projector did not receive auto-advance reveal timer metadata")
	}

	h.autoAdvanceFromResults("m-auto", pendingAdvance)

	afterQ1 := h.GetSession("m-auto")
	if afterQ1.State != "question-active" || afterQ1.CurrentIndex != 1 {
		t.Fatalf("expected Q1 question-active, got state=%s idx=%d", afterQ1.State, afterQ1.CurrentIndex)
	}
	if got := afterQ1.QuestionWindows[1].EndTime - afterQ1.QuestionWindows[1].StartTime; got != 12 {
		t.Fatalf("expected explicit 12s window for Q1, got %ds", got)
	}
	h.mu.RLock()
	p1Streak := h.sessions["m-auto"].Streaks["p1"]
	p2Streak := h.sessions["m-auto"].Streaks["p2"]
	h.mu.RUnlock()
	if p1Streak != 2 || p2Streak != 0 {
		t.Fatalf("unexpected streaks after advance: p1=%d p2=%d", p1Streak, p2Streak)
	}

	h.ResetSession("m-auto")
	h.autoShowResults("m-auto", pendingResults)
	h.autoAdvanceFromResults("m-auto", pendingAdvance)
	if got := h.GetSession("m-auto"); got.State != "lobby" || got.AutoAdvance {
		t.Fatalf("abandoned auto callbacks mutated reset session: %+v", got)
	}
}

func TestAutoAdvanceLastQuestionSavesAndFinishes(t *testing.T) {
	var saved bool
	h := NewQuizHub(Dependencies{})
	h.saveQuiz = func(_ *models.QuizSession) error {
		saved = true
		return nil
	}
	t.Cleanup(h.Shutdown)
	h.CreateSession("m-end", "e1")

	_, err := h.StartQuizSessionWithMode("m-end", "e1", []models.QuizQuestion{
		{ID: "q0", Type: "classic", Text: "Only", Answers: []string{"A", "B"}, CorrectIndex: 0, TimeLimit: 15, ScoringConfig: models.ScoringConfig{MaxPoints: 50}},
	}, nil, true)
	if err != nil {
		t.Fatal(err)
	}

	h.mu.RLock()
	resTimer := h.quizTimers["m-end"]
	h.mu.RUnlock()
	h.autoShowResults("m-end", resTimer)

	h.mu.RLock()
	advTimer := h.quizTimers["m-end"]
	h.mu.RUnlock()
	h.autoAdvanceFromResults("m-end", advTimer)

	got := h.GetSession("m-end")
	if !saved || got.State != "finished" {
		t.Fatalf("expected saved=true and state=finished, got saved=%v state=%s", saved, got.State)
	}
}
