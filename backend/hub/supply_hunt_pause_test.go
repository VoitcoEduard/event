package hub

import (
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

func TestPauseAndResumeAutoAdvanceSession(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.CreateSession("mod-sh", "evt-1")

	qs := []models.QuizQuestion{
		{ID: "q1", Type: models.QuestionTypeClassic, Text: "Q1", Answers: []string{"A", "B", "C", "D"}, CorrectIndex: 1, TimeLimit: 15},
		{ID: "q2", Type: models.QuestionTypeClassic, Text: "Q2", Answers: []string{"A", "B", "C", "D"}, CorrectIndex: 2, TimeLimit: 15},
	}

	if _, err := h.StartQuizSessionWithMode("mod-sh", "evt-1", qs, nil, true); err != nil {
		t.Fatalf("StartQuizSessionWithMode failed: %v", err)
	}

	paused, err := h.PauseQuizSession("mod-sh", "evt-1")
	if err != nil || !paused {
		t.Fatalf("expected pause to succeed, paused=%v err=%v", paused, err)
	}

	sess := h.GetSession("mod-sh")
	if sess == nil || !sess.Paused || sess.PausedRemainingMs < 1000 {
		t.Fatalf("unexpected paused session state: %+v", sess)
	}

	// Ensure timer is cancelled while paused.
	h.mu.RLock()
	_, hasTimer := h.quizTimers["mod-sh"]
	h.mu.RUnlock()
	if hasTimer {
		t.Fatalf("expected timer to be cancelled while paused")
	}

	resumed, err := h.ResumeQuizSession("mod-sh", "evt-1")
	if err != nil || !resumed {
		t.Fatalf("expected resume to succeed, resumed=%v err=%v", resumed, err)
	}

	sess = h.GetSession("mod-sh")
	if sess == nil || sess.Paused {
		t.Fatalf("expected session to be unpaused, got %+v", sess)
	}

	h.mu.RLock()
	pending := h.quizTimers["mod-sh"]
	h.mu.RUnlock()
	if pending == nil || time.Until(pending.deadline) <= 0 {
		t.Fatalf("expected rescheduled timer after resume, got %+v", pending)
	}
}
