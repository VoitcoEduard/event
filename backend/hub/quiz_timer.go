package hub

import (
	"log"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

const (
	AutoAdvanceDefaultQuestionSeconds int64 = 15
	AutoAdvanceRevealSeconds          int64 = 3
)

const (
	quizPhaseActivate = "activate"
	quizPhaseResults  = "results"
	quizPhaseAdvance  = "advance"
)

type quizTransition struct {
	timer    *time.Timer
	runID    string
	index    int
	phase    string
	deadline time.Time
}

func effectiveSessionTimeLimit(session *models.QuizSession, q models.QuizQuestion) int64 {
	if q.TimeLimit > 0 {
		return int64(q.TimeLimit)
	}
	if session != nil && session.AutoAdvance {
		return AutoAdvanceDefaultQuestionSeconds
	}
	return DefaultQuestionTimeLimit
}

func windowDeadlineMillis(windows []models.QuestionWindow, index int) int64 {
	if index < 0 || index >= len(windows) {
		return 0
	}
	return windows[index].EndTime * 1000
}

func (h *QuizHub) cancelQuizTransitionLocked(moduleID string) {
	if pending := h.quizTimers[moduleID]; pending != nil {
		pending.timer.Stop()
		delete(h.quizTimers, moduleID)
	}
}

func (h *QuizHub) timerCompatibleLocked(session *models.QuizSession, pending *quizTransition) bool {
	if session == nil || pending == nil {
		return false
	}
	if pending.runID != session.RunID || pending.index != session.CurrentIndex {
		return false
	}
	phase := pending.phase
	if phase == "" {
		phase = quizPhaseActivate
	}
	switch phase {
	case quizPhaseActivate:
		return session.State == "question-presenting"
	case quizPhaseResults:
		return session.State == "question-active" && session.AutoAdvance
	case quizPhaseAdvance:
		return session.State == "results" && session.AutoAdvance
	default:
		return false
	}
}

func (h *QuizHub) cmdStateTimingLocked(moduleID string, session *models.QuizSession, payload map[string]interface{}) {
	if session == nil {
		return
	}
	if session.AutoAdvance {
		payload["autoAdvance"] = true
	}
	pending := h.quizTimers[moduleID]
	if !h.timerCompatibleLocked(session, pending) {
		if session.State == "question-active" && session.CurrentIndex >= 0 && session.CurrentIndex < len(session.QuestionWindows) && session.CurrentIndex < len(session.Questions) {
			payload["timeLimit"] = effectiveSessionTimeLimit(session, session.Questions[session.CurrentIndex])
			payload["serverNow"] = time.Now().UnixMilli()
			payload["deadline"] = windowDeadlineMillis(session.QuestionWindows, session.CurrentIndex)
		}
		return
	}
	phase := pending.phase
	if phase == "" {
		phase = quizPhaseActivate
	}
	switch phase {
	case quizPhaseResults:
		if session.CurrentIndex >= 0 && session.CurrentIndex < len(session.Questions) {
			payload["timeLimit"] = effectiveSessionTimeLimit(session, session.Questions[session.CurrentIndex])
		}
		payload["serverNow"] = time.Now().UnixMilli()
		payload["deadline"] = pending.deadline.UnixMilli()
	case quizPhaseAdvance:
		payload["timeLimit"] = AutoAdvanceRevealSeconds
		payload["serverNow"] = time.Now().UnixMilli()
		payload["deadline"] = pending.deadline.UnixMilli()
	}
}

func (h *QuizHub) scheduleQuizTransitionLocked(session *models.QuizSession, delay time.Duration) {
	h.scheduleQuizPhaseLocked(session, quizPhaseActivate, delay)
}

func (h *QuizHub) scheduleQuizPhaseLocked(session *models.QuizSession, phase string, delay time.Duration) {
	h.cancelQuizTransitionLocked(session.ModuleID)
	if h.closed {
		return
	}
	if delay < 0 {
		delay = 0
	}
	moduleID := session.ModuleID
	pending := &quizTransition{
		runID:    session.RunID,
		index:    session.CurrentIndex,
		phase:    phase,
		deadline: time.Now().Add(delay),
	}
	h.quizTimers[moduleID] = pending
	pending.timer = time.AfterFunc(delay, func() {
		h.runQuizTransition(moduleID, pending)
	})
}

func (h *QuizHub) runQuizTransition(moduleID string, pending *quizTransition) {
	switch pending.phase {
	case quizPhaseResults:
		h.autoShowResults(moduleID, pending)
	case quizPhaseAdvance:
		h.autoAdvanceFromResults(moduleID, pending)
	default:
		h.activateQuizQuestion(moduleID, pending)
	}
}

func (h *QuizHub) activateQuizQuestion(moduleID string, pending *quizTransition) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("panic in question-timer for module %s: %v", moduleID, r)
		}
	}()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.quizTimers[moduleID] != pending {
		return
	}
	delete(h.quizTimers, moduleID)
	session := h.sessions[moduleID]
	idx := pending.index
	if session == nil || session.RunID != pending.runID || session.CurrentIndex != idx ||
		session.State != "question-presenting" || idx < 0 || idx >= len(session.Questions) {
		return
	}
	h.enterActiveQuestionLocked(session, idx)
}

func (h *QuizHub) enterActiveQuestionLocked(session *models.QuizSession, idx int) {
	now := time.Now()
	limit := effectiveSessionTimeLimit(session, session.Questions[idx])
	deadline := now.Add(time.Duration(limit) * time.Second)
	session.State = "question-active"
	session.StartTime = now.Unix()
	if idx < len(session.QuestionWindows) {
		window := &session.QuestionWindows[idx]
		window.StartTime = session.StartTime
		window.EndTime = session.StartTime + limit
		window.GraceEndTime = window.EndTime + GracePeriodSeconds
		window.State = "active"
	} else {
		session.QuestionWindows = append(session.QuestionWindows, models.QuestionWindow{
			QuestionIndex: int64(idx),
			StartTime:     session.StartTime,
			EndTime:       session.StartTime + limit,
			GraceEndTime:  session.StartTime + limit + GracePeriodSeconds,
			State:         "active",
		})
	}
	deadlineMs := windowDeadlineMillis(session.QuestionWindows, idx)
	if session.AutoAdvance {
		deadlineMs = deadline.UnixMilli()
		h.scheduleQuizPhaseLocked(session, quizPhaseResults, time.Duration(limit)*time.Second)
	}
	payload := map[string]interface{}{
		"state":          "question-active",
		"currentIndex":   idx,
		"totalQuestions": len(session.Questions),
		"timeLimit":      limit,
		"runId":          session.RunID,
		"serverNow":      now.UnixMilli(),
		"deadline":       deadlineMs,
	}
	if session.AutoAdvance {
		payload["autoAdvance"] = true
	}
	h.broadcastToSessionLocked(session.ModuleID, ServerMessage{
		Type:    "cmd:state",
		Payload: payload,
	})
}

func (h *QuizHub) showResultsLocked(session *models.QuizSession) {
	if session == nil || session.State == "finishing" || session.State == "finished" {
		return
	}
	h.cancelQuizTransitionLocked(session.ModuleID)
	session.State = "results"
	if session.CurrentIndex >= 0 && session.CurrentIndex < len(session.Questions) {
		q := session.Questions[session.CurrentIndex]
		h.broadcastToSessionLocked(session.ModuleID, ServerMessage{
			Type:    "data:reveal",
			Payload: revealQuestionPayload(q, session.CurrentIndex),
		})
	}
	now := time.Now()
	payload := map[string]interface{}{
		"state":          session.State,
		"currentIndex":   session.CurrentIndex,
		"totalQuestions": len(session.Questions),
		"runId":          session.RunID,
	}
	if session.AutoAdvance {
		delay := time.Duration(AutoAdvanceRevealSeconds) * time.Second
		payload["autoAdvance"] = true
		payload["timeLimit"] = AutoAdvanceRevealSeconds
		payload["serverNow"] = now.UnixMilli()
		payload["deadline"] = now.Add(delay).UnixMilli()
		h.scheduleQuizPhaseLocked(session, quizPhaseAdvance, delay)
	}
	h.broadcastToSessionLocked(session.ModuleID, ServerMessage{
		Type:    "cmd:state",
		Payload: payload,
	})
	h.broadcastToSessionLocked(session.ModuleID, ServerMessage{
		Type:    "state:update",
		Payload: session,
	})
}

func (h *QuizHub) autoShowResults(moduleID string, pending *quizTransition) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("panic in auto-results timer for module %s: %v", moduleID, r)
		}
	}()
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.quizTimers[moduleID] != pending {
		return
	}
	delete(h.quizTimers, moduleID)
	session := h.sessions[moduleID]
	if session == nil || !session.AutoAdvance || session.RunID != pending.runID ||
		session.CurrentIndex != pending.index || session.State != "question-active" {
		return
	}
	h.showResultsLocked(session)
}

func (h *QuizHub) autoAdvanceFromResults(moduleID string, pending *quizTransition) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("panic in auto-advance timer for module %s: %v", moduleID, r)
		}
	}()
	h.mu.Lock()
	if h.closed || h.quizTimers[moduleID] != pending {
		h.mu.Unlock()
		return
	}
	delete(h.quizTimers, moduleID)
	session := h.sessions[moduleID]
	if session == nil || !session.AutoAdvance || session.RunID != pending.runID ||
		session.CurrentIndex != pending.index || session.State != "results" {
		h.mu.Unlock()
		return
	}
	if session.CurrentIndex+1 < len(session.Questions) {
		_ = h.nextQuizQuestionLocked(session, "")
		h.mu.Unlock()
		return
	}
	h.finishQuizSessionLocked(moduleID, session, nil)
}
