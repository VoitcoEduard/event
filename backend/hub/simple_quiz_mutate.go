package hub

import (
	"context"
	"crypto/subtle"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
)

var errNoSimpleChange = errors.New("no change")
var ErrStaleSimpleGrade = errors.New("grade changed by another judge")

func (h *QuizHub) TryDeleteSimpleQuiz(moduleID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := h.simpleLock(moduleID)
	lock.Lock()
	var err error
	if h.db != nil {
		err = h.db.DeleteSimpleQuiz(ctx, moduleID)
	}
	if err == nil {
		h.cancelSimpleQuizTimer(moduleID)
		h.mu.Lock()
		delete(h.simpleQuizSessions, moduleID)
		delete(h.simpleQuizUndo, moduleID)
		h.mu.Unlock()
	}
	lock.Unlock()
	if err == nil {
		h.BroadcastToSession(moduleID, ServerMessage{Type: "simple:state", Payload: map[string]interface{}{"status": "inactive"}})
	}
	return err
}
func (h *QuizHub) DeleteSimpleQuiz(moduleID string) { _ = h.TryDeleteSimpleQuiz(moduleID) }

func (h *QuizHub) TryApplySimpleGrade(moduleID, judgeToken, by, answerID, verdict string) (*models.SimpleQuizSession, error) {
	mutationID, idErr := uuid.NewRandom()
	if idErr != nil {
		return nil, idErr
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := h.simpleLock(moduleID)
	lock.Lock()
	judgeKey := judgeToken + "|" + by
	var entry simpleQuizUndoEntry
	next, err := h.tryUpdateSimpleLocked(ctx, moduleID, func(s *models.SimpleQuizSession) error {
		found := false
		for _, answer := range s.Answers {
			if answer.ID == answerID {
				found = true
				break
			}
		}
		if !found {
			return postgres.ErrNotFound
		}
		entry = simpleQuizUndoEntry{AnswerID: answerID, NewVerdict: verdict, At: time.Now().UTC(), By: by, MutationID: mutationID.String()}
		g := s.Grades[answerID]
		if g != nil {
			entry.Prev = g.Verdict
			entry.PrevBy = g.UpdatedBy
			entry.PrevAt = g.UpdatedAt
			entry.PrevMutationID = g.MutationID
		} else {
			g = &models.SimpleQuizGrade{AnswerID: answerID}
			s.Grades[answerID] = g
		}
		g.Verdict = verdict
		g.MutationID = entry.MutationID
		g.UpdatedBy = by
		g.UpdatedAt = entry.At
		g.History = append(g.History, models.SimpleQuizGradeHistoryEntry{Verdict: verdict, By: by, At: entry.At})
		return nil
	})
	if err == nil {
		h.mu.Lock()
		if h.simpleQuizUndo[moduleID] == nil {
			h.simpleQuizUndo[moduleID] = map[string][]simpleQuizUndoEntry{}
		}
		h.simpleQuizUndo[moduleID][judgeKey] = append(h.simpleQuizUndo[moduleID][judgeKey], entry)
		h.mu.Unlock()
	}
	lock.Unlock()
	if err == nil {
		h.BroadcastSimpleQuiz(moduleID)
	}
	return next, err
}

func (h *QuizHub) UndoSimpleGrade(moduleID, judgeToken, by string) (string, string, *models.SimpleQuizSession, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := h.simpleLock(moduleID)
	lock.Lock()
	key := judgeToken + "|" + by
	h.mu.RLock()
	stack := h.simpleQuizUndo[moduleID][key]
	var entry simpleQuizUndoEntry
	if len(stack) > 0 {
		entry = stack[len(stack)-1]
	}
	h.mu.RUnlock()
	if len(stack) == 0 {
		lock.Unlock()
		return "", "", nil, postgres.ErrNotFound
	}
	next, err := h.tryUpdateSimpleLocked(ctx, moduleID, func(s *models.SimpleQuizSession) error {
		g := s.Grades[entry.AnswerID]
		if g == nil || g.MutationID != entry.MutationID {
			return ErrStaleSimpleGrade
		}
		g.Verdict = entry.Prev
		g.MutationID = entry.PrevMutationID
		g.UpdatedBy = by + " (undo)"
		g.UpdatedAt = time.Now().UTC()
		g.History = append(g.History, models.SimpleQuizGradeHistoryEntry{Verdict: entry.Prev, By: g.UpdatedBy, At: g.UpdatedAt})
		return nil
	})
	if err == nil || errors.Is(err, ErrStaleSimpleGrade) {
		h.mu.Lock()
		h.simpleQuizUndo[moduleID][key] = h.simpleQuizUndo[moduleID][key][:len(stack)-1]
		h.mu.Unlock()
	}
	lock.Unlock()
	if err == nil {
		h.BroadcastSimpleQuiz(moduleID)
	}
	return entry.AnswerID, entry.Prev, next, err
}

const (
	SimpleQuizSubmitOK            = "ok"
	SimpleQuizSubmitNoSession     = "no_session"
	SimpleQuizSubmitUnknownPlayer = "unknown_player"
	SimpleQuizSubmitDuplicate     = "duplicate"
	SimpleQuizSubmitClosed        = "closed"
	SimpleQuizSubmitWrongQuestion = "wrong_question"
	SimpleQuizSubmitDeadline      = "deadline"
	SimpleQuizSubmitInvalid       = "invalid_question"
	SimpleQuizSubmitStorageError  = "storage_error"
)

func (h *QuizHub) SubmitSimpleQuizAnswer(moduleID, playerID, secret, answerID string, questionIndex int, text string, now time.Time) (string, string) {
	return h.SubmitSimpleQuizAnswerTeam(moduleID, playerID, secret, answerID, questionIndex, text, now, "", nil)
}

// SubmitSimpleQuizAnswerTeam is SubmitSimpleQuizAnswer with team-mode
// attribution: when teamID is set, at most one answer per team per question
// is stored (atomically, under the session lock).
func (h *QuizHub) SubmitSimpleQuizAnswerTeam(moduleID, playerID, secret, answerID string, questionIndex int, text string, now time.Time, teamID string, teamRecipients []string) (string, string) {
	if now.IsZero() {
		now = time.Now()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := h.simpleLock(moduleID)
	lock.Lock()
	code := SimpleQuizSubmitOK
	id := answerID
	var aiEnabled bool
	var aiMode string
	var aiSessionCreatedAt time.Time
	var aiQuestion models.SimpleQuizQuestionSnapshot
	_, err := h.tryUpdateSimpleLocked(ctx, moduleID, func(s *models.SimpleQuizSession) error {
		p, ok := s.Players[playerID]
		if !ok || p.Secret == "" || subtle.ConstantTimeCompare([]byte(p.Secret), []byte(secret)) != 1 {
			code = SimpleQuizSubmitUnknownPlayer
			return errNoSimpleChange
		}
		for _, a := range s.Answers {
			if a.ID == answerID {
				id = a.ID
				code = SimpleQuizSubmitDuplicate
				return errNoSimpleChange
			}
		}
		if s.Status != models.SimpleQuizStateQuestionOpen {
			code = SimpleQuizSubmitClosed
			return errNoSimpleChange
		}
		if questionIndex != s.CurrentIndex {
			code = SimpleQuizSubmitWrongQuestion
			return errNoSimpleChange
		}
		if s.DeadlineUnix > 0 && now.Unix() > s.DeadlineUnix {
			code = SimpleQuizSubmitDeadline
			return errNoSimpleChange
		}
		for _, a := range s.Answers {
			if a.PlayerID == playerID && a.QuestionIndex == questionIndex {
				id = a.ID
				code = SimpleQuizSubmitDuplicate
				return errNoSimpleChange
			}
			if teamID != "" && a.TeamID == teamID && a.QuestionIndex == questionIndex {
				id = a.ID
				code = SimpleQuizSubmitDuplicate
				return errNoSimpleChange
			}
		}
		if questionIndex < 0 || questionIndex >= len(s.Questions) {
			code = SimpleQuizSubmitInvalid
			return errNoSimpleChange
		}
		answer := models.SimpleQuizAnswer{ID: answerID, PlayerID: playerID, QuestionIndex: questionIndex, QuestionID: s.Questions[questionIndex].ID, Text: text, CreatedAt: now}
		if teamID != "" {
			answer.TeamID = teamID
			answer.TeamRecipients = append([]string(nil), teamRecipients...)
		}
		s.Answers = append(s.Answers, answer)
		if s.AIJudgeEnabled {
			aiEnabled = true
			aiMode = s.AIJudgeMode
			aiSessionCreatedAt = s.CreatedAt
			aiQuestion = s.Questions[questionIndex]
		}
		return nil
	})
	lock.Unlock()
	if errors.Is(err, postgres.ErrNotFound) {
		return "", SimpleQuizSubmitNoSession
	}
	if err != nil && !errors.Is(err, errNoSimpleChange) {
		return "", SimpleQuizSubmitStorageError
	}
	if code == SimpleQuizSubmitOK {
		h.BroadcastSimpleQuiz(moduleID)
		if aiEnabled {
			h.enqueueSimpleQuizAIJudge(moduleID, aiSessionCreatedAt, aiMode, aiQuestion, id, text)
		}
	}
	if code != SimpleQuizSubmitOK && code != SimpleQuizSubmitDuplicate {
		return "", code
	}
	return id, code
}

const (
	SimpleQuizJoinOK               = "ok"
	SimpleQuizJoinNoSession        = "no_session"
	SimpleQuizJoinClosed           = "closed"
	SimpleQuizJoinTaken            = "taken"
	SimpleQuizJoinParticipantTaken = "participant_taken"
	SimpleQuizJoinNicknameRequired = "nickname_required"
	SimpleQuizJoinStorageError     = "storage_error"
)

func (h *QuizHub) JoinSimpleQuiz(moduleID, nick, providedSecret, newID, newSecret string, now time.Time) (models.SimpleQuizPlayer, bool, string) {
	return h.JoinSimpleQuizWithParticipant(moduleID, nick, providedSecret, newID, newSecret, now, "")
}

func (h *QuizHub) JoinSimpleQuizWithParticipant(moduleID, nick, providedSecret, newID, newSecret string, now time.Time, participantID string) (models.SimpleQuizPlayer, bool, string) {
	if now.IsZero() {
		now = time.Now()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := h.simpleLock(moduleID)
	lock.Lock()
	var out models.SimpleQuizPlayer
	var reconnected bool
	code := SimpleQuizJoinOK
	_, err := h.tryUpdateSimpleLocked(ctx, moduleID, func(s *models.SimpleQuizSession) error {
		// Existing players can always reconnect with their secret or verified participant ID,
		// even while paused, grading, or viewing published results.
		if providedSecret != "" {
			for _, p := range s.Players {
				if p.Secret != "" && subtle.ConstantTimeCompare([]byte(p.Secret), []byte(providedSecret)) == 1 && (nick == "" || strings.EqualFold(p.Nickname, nick)) {
					if p.ParticipantID == "" && participantID != "" {
						taken := false
						for _, other := range s.Players {
							if other.ID != p.ID && other.ParticipantID == participantID {
								taken = true
								break
							}
						}
						if !taken {
							p.ParticipantID = participantID
						}
					}
					p.Connected = true
					out = *p
					reconnected = true
					return nil
				}
			}
		}
		if participantID != "" {
			for _, p := range s.Players {
				if p.ParticipantID == participantID && (nick == "" || strings.EqualFold(p.Nickname, nick)) {
					p.Connected = true
					out = *p
					reconnected = true
					return nil
				}
			}
		}
		if s.Status != models.SimpleQuizStateLobby && s.Status != models.SimpleQuizStateQuestionOpen && s.Status != models.SimpleQuizStateAnswersLocked && s.Status != models.SimpleQuizStateBetweenQuestions {
			code = SimpleQuizJoinClosed
			return errNoSimpleChange
		}
		if participantID != "" {
			for _, p := range s.Players {
				if p.ParticipantID == participantID {
					code = SimpleQuizJoinParticipantTaken
					return errNoSimpleChange
				}
			}
		}
		if nick == "" {
			code = SimpleQuizJoinNicknameRequired
			return errNoSimpleChange
		}
		for _, p := range s.Players {
			if strings.EqualFold(p.Nickname, nick) {
				code = SimpleQuizJoinTaken
				return errNoSimpleChange
			}
		}
		if s.Players == nil {
			s.Players = map[string]*models.SimpleQuizPlayer{}
		}
		s.Players[newID] = &models.SimpleQuizPlayer{ID: newID, ParticipantID: participantID, Nickname: nick, Secret: newSecret, JoinedAt: now, Connected: true}
		out = *s.Players[newID]
		return nil
	})
	lock.Unlock()
	if errors.Is(err, postgres.ErrNotFound) {
		return models.SimpleQuizPlayer{}, false, SimpleQuizJoinNoSession
	}
	if err != nil && !errors.Is(err, errNoSimpleChange) {
		return models.SimpleQuizPlayer{}, false, SimpleQuizJoinStorageError
	}
	if code == SimpleQuizJoinOK {
		h.BroadcastSimpleQuiz(moduleID)
	}
	return out, reconnected, code
}
func (h *QuizHub) GenerateJudgeTokenForModule(ctx context.Context, eventID, moduleID string) string {
	if h.db == nil {
		return ""
	}
	token := GenerateJudgeToken()
	if token == "" {
		return ""
	}
	if err := h.db.PatchModule(ctx, eventID, moduleID, map[string]any{"judgeToken": token}); err != nil {
		return ""
	}
	return token
}
