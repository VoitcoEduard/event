package hub

import (
	"context"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

func TestEffectiveSimpleQuizTimeLimit(t *testing.T) {
	qDefault := models.SimpleQuizQuestionSnapshot{Text: "Q1", TimeLimit: 0}
	qCustom := models.SimpleQuizQuestionSnapshot{Text: "Q2", TimeLimit: 25}

	manual := &models.SimpleQuizSession{AutoAdvance: false}
	if got := EffectiveSimpleQuizTimeLimit(manual, qDefault); got != 0 {
		t.Fatalf("expected 0 for manual without time limit, got %d", got)
	}
	if got := EffectiveSimpleQuizTimeLimit(manual, qCustom); got != 25 {
		t.Fatalf("expected 25 for manual with custom time limit, got %d", got)
	}

	auto := &models.SimpleQuizSession{AutoAdvance: true}
	if got := EffectiveSimpleQuizTimeLimit(auto, qDefault); got != AutoAdvanceDefaultQuestionSeconds {
		t.Fatalf("expected %d for auto without time limit, got %d", AutoAdvanceDefaultQuestionSeconds, got)
	}
	if got := EffectiveSimpleQuizTimeLimit(auto, qCustom); got != 25 {
		t.Fatalf("expected 25 for auto with custom time limit, got %d", got)
	}
}

func TestSimpleQuizAutoAdvanceFlow(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	defer h.Shutdown()

	now := time.Now().UTC()
	openedAt := now
	deadline := now.Add(time.Second).Unix()
	sess := &models.SimpleQuizSession{
		EventID:      "ev1",
		ModuleID:     "mod-auto",
		Title:        "Auto Text Quiz",
		Status:       models.SimpleQuizStateQuestionOpen,
		CurrentIndex: 0,
		Questions: []models.SimpleQuizQuestionSnapshot{
			{ID: "q1", Text: "First", TimeLimit: 10, CorrectAnswerText: "Alpha"},
			{ID: "q2", Text: "Second", TimeLimit: 0, CorrectAnswerText: "Beta"},
		},
		Players:          map[string]*models.SimpleQuizPlayer{},
		Answers:          []models.SimpleQuizAnswer{},
		Grades:           map[string]*models.SimpleQuizGrade{},
		Revealed:         map[int]bool{},
		AllowReveal:      true,
		AutoAdvance:      true,
		DeadlineUnix:     deadline,
		QuestionOpenedAt: openedAt,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := h.TryCreateSimpleQuiz(sess); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	// Simulate Q1 timer firing -> answers_locked, Q1 revealed, reveal deadline set.
	h.mu.RLock()
	gen := h.simpleQuizTimerGeneration["mod-auto"]
	h.mu.RUnlock()
	h.autoLockSimpleQuiz("mod-auto", gen, models.SimpleQuizStateQuestionOpen, now, openedAt, 0, deadline)

	afterLock := h.GetSimpleQuiz("mod-auto")
	if afterLock == nil {
		t.Fatal("session missing after auto-lock")
	}
	if afterLock.Status != models.SimpleQuizStateAnswersLocked {
		t.Fatalf("expected answers_locked, got %s", afterLock.Status)
	}
	if !afterLock.Revealed[0] {
		t.Fatal("expected question 0 to be auto-revealed when allowReveal is true")
	}
	if afterLock.DeadlineUnix <= 0 {
		t.Fatal("expected reveal pause deadlineUnix to be set")
	}

	// Simulate reveal timer firing -> opens Q2 with default 15s deadline.
	h.mu.RLock()
	gen = h.simpleQuizTimerGeneration["mod-auto"]
	h.mu.RUnlock()
	h.autoLockSimpleQuiz("mod-auto", gen, models.SimpleQuizStateAnswersLocked, afterLock.CreatedAt, afterLock.QuestionOpenedAt, 0, afterLock.DeadlineUnix)

	afterNext := h.GetSimpleQuiz("mod-auto")
	if afterNext == nil {
		t.Fatal("session missing after auto-advance to Q2")
	}
	if afterNext.Status != models.SimpleQuizStateQuestionOpen {
		t.Fatalf("expected question_open for Q2, got %s", afterNext.Status)
	}
	if afterNext.CurrentIndex != 1 {
		t.Fatalf("expected currentIndex 1, got %d", afterNext.CurrentIndex)
	}
	if afterNext.DeadlineUnix < afterNext.QuestionOpenedAt.Add(time.Duration(AutoAdvanceDefaultQuestionSeconds-1)*time.Second).Unix() {
		t.Fatalf("expected Q2 deadlineUnix near +%ds, got %d (opened=%d)", AutoAdvanceDefaultQuestionSeconds, afterNext.DeadlineUnix, afterNext.QuestionOpenedAt.Unix())
	}

	// Simulate Q2 lock -> Q2 reveal -> finishes in waiting_grading (judge still present).
	h.mu.RLock()
	gen = h.simpleQuizTimerGeneration["mod-auto"]
	h.mu.RUnlock()
	h.autoLockSimpleQuiz("mod-auto", gen, models.SimpleQuizStateQuestionOpen, afterNext.CreatedAt, afterNext.QuestionOpenedAt, 1, afterNext.DeadlineUnix)

	afterQ2Lock := h.GetSimpleQuiz("mod-auto")
	if afterQ2Lock == nil || afterQ2Lock.Status != models.SimpleQuizStateAnswersLocked {
		t.Fatalf("expected Q2 answers_locked, got %+v", afterQ2Lock)
	}

	h.mu.RLock()
	gen = h.simpleQuizTimerGeneration["mod-auto"]
	h.mu.RUnlock()
	h.autoLockSimpleQuiz("mod-auto", gen, models.SimpleQuizStateAnswersLocked, afterQ2Lock.CreatedAt, afterQ2Lock.QuestionOpenedAt, 1, afterQ2Lock.DeadlineUnix)

	afterDone := h.GetSimpleQuiz("mod-auto")
	if afterDone == nil || afterDone.Status != models.SimpleQuizStateWaitingGrading {
		t.Fatalf("expected waiting_grading after last question, got %+v", afterDone)
	}
	if afterDone.DeadlineUnix != 0 {
		t.Fatalf("expected cleared deadlineUnix in waiting_grading, got %d", afterDone.DeadlineUnix)
	}
}

func TestSimpleQuizTemplateReturnsAutoAdvance(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	defer h.Shutdown()

	h.eventByModule = func(ctx context.Context, moduleID string) (*models.Event, error) {
		return &models.Event{
			ID: "ev1",
			Modules: []models.Module{
				{
					ID:   "mod1",
					Name: "Auto Simple",
					Type: models.ModuleTypeSimpleQuiz,
					Data: map[string]any{
						"autoAdvance": true,
						"questions": []any{
							map[string]any{"id": "q1", "type": models.QuestionTypeSimpleText, "text": "Hello?"},
						},
					},
				},
			},
		}, nil
	}

	_, _, _, _, _, _, autoAdvance, err := h.SimpleQuizTemplate(context.Background(), "mod1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !autoAdvance {
		t.Fatal("expected autoAdvance=true from template")
	}
}

func TestLockSimpleQuizQuestion(t *testing.T) {
	now := time.Now().UTC()

	t.Run("manual mode clears deadline and does not reveal", func(t *testing.T) {
		s := &models.SimpleQuizSession{
			Status:       models.SimpleQuizStateQuestionOpen,
			CurrentIndex: 0,
			AllowReveal:  true,
			AutoAdvance:  false,
			Questions:    []models.SimpleQuizQuestionSnapshot{{Text: "Q", CorrectAnswerText: "Ans"}},
			Revealed:     map[int]bool{},
		}
		LockSimpleQuizQuestion(s, now)
		if s.Status != models.SimpleQuizStateAnswersLocked || s.DeadlineUnix != 0 || s.Revealed[0] {
			t.Fatalf("unexpected state: status=%s deadline=%d revealed=%v", s.Status, s.DeadlineUnix, s.Revealed[0])
		}
	})

	t.Run("auto mode with allowReveal disabled sets pause deadline without reveal", func(t *testing.T) {
		s := &models.SimpleQuizSession{
			Status:       models.SimpleQuizStateQuestionOpen,
			CurrentIndex: 0,
			AllowReveal:  false,
			AutoAdvance:  true,
			Questions:    []models.SimpleQuizQuestionSnapshot{{Text: "Q", CorrectAnswerText: "Ans"}},
			Revealed:     map[int]bool{},
		}
		LockSimpleQuizQuestion(s, now)
		wantDeadline := now.Add(time.Duration(AutoAdvanceRevealSeconds) * time.Second).Unix()
		if s.Status != models.SimpleQuizStateAnswersLocked || s.DeadlineUnix != wantDeadline || s.Revealed[0] {
			t.Fatalf("unexpected state: status=%s deadline=%d want=%d revealed=%v", s.Status, s.DeadlineUnix, wantDeadline, s.Revealed[0])
		}
	})

	t.Run("auto mode with empty correct answer sets pause deadline without reveal", func(t *testing.T) {
		s := &models.SimpleQuizSession{
			Status:       models.SimpleQuizStateQuestionOpen,
			CurrentIndex: 0,
			AllowReveal:  true,
			AutoAdvance:  true,
			Questions:    []models.SimpleQuizQuestionSnapshot{{Text: "Q", CorrectAnswerText: "   "}},
			Revealed:     map[int]bool{},
		}
		LockSimpleQuizQuestion(s, now)
		wantDeadline := now.Add(time.Duration(AutoAdvanceRevealSeconds) * time.Second).Unix()
		if s.Status != models.SimpleQuizStateAnswersLocked || s.DeadlineUnix != wantDeadline || s.Revealed[0] {
			t.Fatalf("unexpected state: status=%s deadline=%d want=%d revealed=%v", s.Status, s.DeadlineUnix, wantDeadline, s.Revealed[0])
		}
	})
}
