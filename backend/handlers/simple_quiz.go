package handlers

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/services"
)

func (h *Handler) RequireSimpleQuizModule(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.deps.DB == nil {
			http.Error(w, "Storage unavailable", http.StatusServiceUnavailable)
			return
		}
		eventID, moduleID := simpleQuizIDs(r)
		module, err := h.deps.DB.GetModule(r.Context(), eventID, moduleID)
		if errors.Is(err, postgres.ErrNotFound) || (err == nil && module.Type != models.ModuleTypeSimpleQuiz) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "Storage unavailable", http.StatusServiceUnavailable)
			return
		}
		next(w, r)
	}
}

func simpleQuizIDs(r *http.Request) (eventID, moduleID string) {
	if v := r.PathValue("eventID"); v != "" {
		eventID = v
	}
	if v := r.PathValue("moduleID"); v != "" {
		moduleID = v
	}
	if eventID != "" && moduleID != "" {
		return eventID, moduleID
	}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) >= 5 {
		return parts[2], parts[4]
	}
	return "", ""
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func (h *Handler) simpleQuizHub() *hub.QuizHub {
	return h.deps.QuizHub
}

func (h *Handler) LaunchSimpleQuiz(w http.ResponseWriter, r *http.Request) {
	if h.simpleQuizHub() == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	eventID, moduleID := simpleQuizIDs(r)
	if eventID == "" || moduleID == "" {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	if !h.enforceGameStartCapacity(w) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	tplCfg, err := h.simpleQuizHub().SimpleQuizTemplateConfig(ctx, moduleID)
	if err != nil {
		http.Error(w, "No simple-text questions in template", http.StatusBadRequest)
		return
	}
	if len(tplCfg.Questions) == 0 {
		http.Error(w, "Add at least one text question", http.StatusBadRequest)
		return
	}
	var teamCfg services.TeamModeConfig
	if h.deps.DB != nil {
		if module, err := h.deps.DB.GetModule(ctx, eventID, moduleID); err == nil && module != nil {
			teamCfg, _ = services.ParseTeamMode(module.Data)
		}
	}
	if teamCfg.Enabled() {
		if h.deps.DB == nil {
			http.Error(w, "Team mode storage unavailable", http.StatusServiceUnavailable)
			return
		}
		event, err := h.deps.DB.GetEvent(ctx, eventID)
		if err != nil || event == nil {
			http.Error(w, "Team mode event unavailable", http.StatusServiceUnavailable)
			return
		}
		var extraRoles []models.TeamRole
		if teamCfg.RoleID != "" {
			if act, actErr := database.NewTeamsActivityRepository(h.deps.DB).Get(ctx, eventID, teamCfg.SourceModuleID); actErr == nil && act != nil {
				extraRoles = act.Config.Roles
			}
		}
		if err := services.ValidateTeamModeWithRoles(event, moduleID, teamCfg, extraRoles); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	token := h.simpleQuizHub().EnsureSimpleJudgeToken(ctx, eventID, moduleID)
	if token == "" {
		http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		return
	}
	now := time.Now()
	sess := &models.SimpleQuizSession{
		EventID:            eventID,
		ModuleID:           moduleID,
		Title:              tplCfg.Title,
		Status:             models.SimpleQuizStateLobby,
		CurrentIndex:       0,
		Questions:          tplCfg.Questions,
		Players:            make(map[string]*models.SimpleQuizPlayer),
		Answers:            []models.SimpleQuizAnswer{},
		Grades:             make(map[string]*models.SimpleQuizGrade),
		Revealed:           make(map[int]bool),
		AllowReveal:        tplCfg.AllowAnswerReveal,
		TeamSourceModuleID: teamCfg.SourceModuleID,
		TeamRoleID:         teamCfg.RoleID,
		AudioOutput:        tplCfg.AudioOutput,
		AutoPlayAudio:      tplCfg.AutoPlayAudio,
		AutoAdvance:        tplCfg.AutoAdvance,
		AIJudgeEnabled:     tplCfg.AIJudgeEnabled,
		AIJudgeMode:        tplCfg.AIJudgeMode,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if err := h.simpleQuizHub().TryCreateSimpleQuiz(sess); err != nil {
		if errors.Is(err, postgres.ErrConflict) {
			http.Error(w, "Quiz already launched; reset it first", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	invalidateEventCache(eventID)
	writeJSON(w, map[string]any{
		"session":    publicSimpleQuizState(sess, "host", ""),
		"judgeToken": token,
	})
}

func (h *Handler) OpenSimpleQuizQuestion(w http.ResponseWriter, r *http.Request) {
	qh := h.simpleQuizHub()
	if qh == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	s := qh.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "Launch the quiz first", http.StatusBadRequest)
		return
	}
	var body struct {
		QuestionIndex *int `json:"questionIndex"`
	}
	if err := decodeOptionalJSON(w, r, &body); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	idx := s.CurrentIndex
	if body.QuestionIndex != nil {
		idx = *body.QuestionIndex
	}
	if idx < 0 || idx >= len(s.Questions) {
		http.Error(w, "Invalid question index", http.StatusBadRequest)
		return
	}
	if s.Status != models.SimpleQuizStateLobby &&
		s.Status != models.SimpleQuizStateBetweenQuestions &&
		s.Status != models.SimpleQuizStateAnswersLocked &&
		s.Status != models.SimpleQuizStatePaused {
		http.Error(w, "Cannot open question in state "+s.Status, http.StatusConflict)
		return
	}
	q := s.Questions[idx]
	var deadline int64
	if limit := hub.EffectiveSimpleQuizTimeLimit(s, q); limit > 0 {
		deadline = time.Now().Add(time.Duration(limit) * time.Second).Unix()
	}
	updated, updateErr := qh.TryUpdateSimpleQuizExpected(moduleID, s, func(sess *models.SimpleQuizSession) {
		sess.CurrentIndex = idx
		sess.Status = models.SimpleQuizStateQuestionOpen
		sess.DeadlineUnix = deadline
		sess.QuestionOpenedAt = time.Now()
		sess.PausedFrom = ""
	})
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	writeJSON(w, publicSimpleQuizState(updated, "host", ""))
}

func (h *Handler) LockSimpleQuizAnswers(w http.ResponseWriter, r *http.Request) {
	qh := h.simpleQuizHub()
	if qh == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	s := qh.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	if s.Status != models.SimpleQuizStateQuestionOpen {
		http.Error(w, "Question is not open", http.StatusConflict)
		return
	}
	updated, updateErr := qh.TryUpdateSimpleQuizExpected(moduleID, s, func(sess *models.SimpleQuizSession) {
		hub.LockSimpleQuizQuestion(sess, time.Now())
	})
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	writeJSON(w, publicSimpleQuizState(updated, "host", ""))
}

func (h *Handler) NextSimpleQuizQuestion(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	if s.Status != models.SimpleQuizStateLobby &&
		s.Status != models.SimpleQuizStateQuestionOpen &&
		s.Status != models.SimpleQuizStateAnswersLocked &&
		s.Status != models.SimpleQuizStateBetweenQuestions &&
		s.Status != models.SimpleQuizStatePaused {
		http.Error(w, "Cannot advance question in state "+s.Status, http.StatusConflict)
		return
	}
	if s.CurrentIndex+1 >= len(s.Questions) {
		http.Error(w, "Last question reached; end answering instead", http.StatusBadRequest)
		return
	}
	updated, updateErr := hub.TryUpdateSimpleQuizExpected(moduleID, s, func(sess *models.SimpleQuizSession) {
		sess.CurrentIndex++
		sess.Status = models.SimpleQuizStateBetweenQuestions
		sess.DeadlineUnix = 0
	})
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	writeJSON(w, publicSimpleQuizState(updated, "host", ""))
}

func (h *Handler) EndSimpleQuizAnswering(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	if s.Status != models.SimpleQuizStateLobby &&
		s.Status != models.SimpleQuizStateQuestionOpen &&
		s.Status != models.SimpleQuizStateAnswersLocked &&
		s.Status != models.SimpleQuizStateBetweenQuestions &&
		s.Status != models.SimpleQuizStatePaused {
		http.Error(w, "Cannot end answering in state "+s.Status, http.StatusConflict)
		return
	}
	updated, updateErr := hub.TryUpdateSimpleQuizExpected(moduleID, s, func(sess *models.SimpleQuizSession) {
		sess.Status = models.SimpleQuizStateWaitingGrading
		sess.DeadlineUnix = 0
	})
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	writeJSON(w, publicSimpleQuizState(updated, "host", ""))
}

func (h *Handler) ResumeSimpleQuiz(w http.ResponseWriter, r *http.Request) {
	qh := h.simpleQuizHub()
	if qh == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	s := qh.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	if s.Status != models.SimpleQuizStatePaused {
		http.Error(w, "Session is not paused", http.StatusConflict)
		return
	}
	back := s.PausedFrom
	if back == "" {
		back = models.SimpleQuizStateQuestionOpen
	}
	var deadline int64
	if back == models.SimpleQuizStateQuestionOpen && s.CurrentIndex < len(s.Questions) {
		if limit := hub.EffectiveSimpleQuizTimeLimit(s, s.Questions[s.CurrentIndex]); limit > 0 {
			deadline = time.Now().Add(time.Duration(limit) * time.Second).Unix()
		}
	} else if back == models.SimpleQuizStateAnswersLocked && s.AutoAdvance {
		deadline = time.Now().Add(time.Duration(hub.AutoAdvanceRevealSeconds) * time.Second).Unix()
	}
	updated, updateErr := qh.TryUpdateSimpleQuizExpected(moduleID, s, func(sess *models.SimpleQuizSession) {
		sess.Status = back
		sess.PausedFrom = ""
		sess.DeadlineUnix = deadline
		sess.QuestionOpenedAt = time.Now()
	})
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	writeJSON(w, publicSimpleQuizState(updated, "host", ""))
}

func (h *Handler) RevealSimpleQuizAnswer(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	if !s.AllowReveal {
		http.Error(w, "Answer revealing is disabled for this quiz", http.StatusForbidden)
		return
	}
	var body struct {
		QuestionIndex *int `json:"questionIndex"`
	}
	if err := decodeOptionalJSON(w, r, &body); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	idx := s.CurrentIndex
	if body.QuestionIndex != nil {
		idx = *body.QuestionIndex
	}
	if idx < 0 || idx >= len(s.Questions) {
		http.Error(w, "Invalid question index", http.StatusBadRequest)
		return
	}
	if s.Status == models.SimpleQuizStateLobby ||
		(s.Status == models.SimpleQuizStateQuestionOpen && idx == s.CurrentIndex) {
		http.Error(w, "Lock answers before revealing the current question's answer", http.StatusConflict)
		return
	}
	if strings.TrimSpace(s.Questions[idx].CorrectAnswerText) == "" {
		http.Error(w, "No public answer set for this question", http.StatusBadRequest)
		return
	}
	updated, updateErr := hub.TryUpdateSimpleQuizExpected(moduleID, s, func(sess *models.SimpleQuizSession) {
		if sess.Revealed == nil {
			sess.Revealed = make(map[int]bool)
		}
		sess.Revealed[idx] = true
	})
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	writeJSON(w, publicSimpleQuizState(updated, "host", ""))
}

func (h *Handler) PublishSimpleQuizResults(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	eventID, moduleID := simpleQuizIDs(r)
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	if s.Status != models.SimpleQuizStateWaitingGrading && s.Status != models.SimpleQuizStateAnsweringFinished {
		http.Error(w, "End answering before publishing", http.StatusConflict)
		return
	}
	if !s.GradingComplete() {
		http.Error(w, "Every submitted answer must be marked Right or Wrong", http.StatusConflict)
		return
	}
	updated, updateErr := hub.TryUpdateSimpleQuizExpected(moduleID, s, func(sess *models.SimpleQuizSession) {
		rows := sess.ComputeWorkingResults()
		sess.PublishedVer++
		sess.Published = &models.SimpleQuizPublishedSnapshot{
			Version:     sess.PublishedVer,
			PublishedAt: time.Now(),
			Players:     rows,
			TeamMode:    sess.TeamSourceModuleID != "",
		}
		sess.Status = models.SimpleQuizStateResultsPublished
	})
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	if err := h.writeSimpleQuizTeamEntries(r.Context(), eventID, updated); err != nil {
		http.Error(w, "Team scores unavailable; republish to retry", http.StatusInternalServerError)
		return
	}
	invalidateEventCache(eventID)
	writeJSON(w, map[string]any{
		"session":   publicSimpleQuizState(updated, "host", ""),
		"published": updated.Published,
	})
}

func (h *Handler) UpdateSimpleQuizPublished(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	eventID, moduleID := simpleQuizIDs(r)
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil || s.Published == nil {
		http.Error(w, "Nothing published yet", http.StatusBadRequest)
		return
	}
	if !s.GradingComplete() {
		http.Error(w, "Every submitted answer must be marked Right or Wrong", http.StatusConflict)
		return
	}
	updated, updateErr := hub.TryUpdateSimpleQuizExpected(moduleID, s, func(sess *models.SimpleQuizSession) {
		rows := sess.ComputeWorkingResults()
		sess.PublishedVer++
		sess.Published = &models.SimpleQuizPublishedSnapshot{
			Version:     sess.PublishedVer,
			PublishedAt: time.Now(),
			Players:     rows,
			TeamMode:    sess.TeamSourceModuleID != "",
		}
	})
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	if err := h.writeSimpleQuizTeamEntries(r.Context(), eventID, updated); err != nil {
		http.Error(w, "Team scores unavailable; republish to retry", http.StatusInternalServerError)
		return
	}
	invalidateEventCache(eventID)
	writeJSON(w, map[string]any{
		"session":   publicSimpleQuizState(updated, "host", ""),
		"published": updated.Published,
	})
}

// writeSimpleQuizTeamEntries upserts one score-entry set per graded team
// answer (team row plus member rows) from the submission-time recipients
// snapshot. Deterministic IDs make republishing after regrades idempotent.
func (h *Handler) writeSimpleQuizTeamEntries(ctx context.Context, eventID string, sess *models.SimpleQuizSession) error {
	if sess == nil || sess.TeamSourceModuleID == "" || h.deps.DB == nil {
		return nil
	}
	now := time.Now()
	for _, answer := range sess.Answers {
		if answer.TeamID == "" || answer.QuestionIndex < 0 || answer.QuestionIndex >= len(sess.Questions) {
			continue
		}
		points := 0
		if grade := sess.Grades[answer.ID]; grade != nil && grade.Verdict == models.SimpleQuizVerdictRight {
			points = sess.Questions[answer.QuestionIndex].Points
		}
		baseID := "sqteam:" + answer.ID
		reason := "Командный ответ, вопрос " + strconv.Itoa(answer.QuestionIndex+1)
		for _, entry := range services.TeamAnswerEntries(eventID, sess.ModuleID, baseID, answer.TeamID, points, answer.TeamRecipients, reason, now) {
			e := entry
			if err := h.deps.DB.SaveScore(ctx, &e, true); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *Handler) CompleteSimpleQuiz(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	if s.Status != models.SimpleQuizStateResultsPublished {
		http.Error(w, "Publish results before completing", http.StatusConflict)
		return
	}
	updated, updateErr := hub.TryUpdateSimpleQuizExpected(moduleID, s, func(sess *models.SimpleQuizSession) {
		sess.Status = models.SimpleQuizStateCompleted
	})
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	writeJSON(w, publicSimpleQuizState(updated, "host", ""))
}

func (h *Handler) ResetSimpleQuiz(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	eventID, moduleID := simpleQuizIDs(r)
	if err := hub.TryDeleteSimpleQuiz(moduleID); err != nil {
		http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		return
	}
	invalidateEventCache(eventID)
	writeJSON(w, map[string]string{"message": "Simple quiz reset"})
}

func (h *Handler) LinkSimpleQuizParticipant(w http.ResponseWriter, r *http.Request) {
	if h.simpleQuizHub() == nil || h.deps.DB == nil {
		http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		return
	}
	eventID, moduleID := simpleQuizIDs(r)
	playerID := r.PathValue("playerID")
	var body struct {
		ParticipantID string `json:"participantId"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if len(body.ParticipantID) > 120 || playerID == "" {
		http.Error(w, "Invalid player or participant", http.StatusBadRequest)
		return
	}
	if body.ParticipantID != "" {
		if _, err := h.deps.DB.Participant(r.Context(), eventID, body.ParticipantID); err != nil {
			http.Error(w, "Participant not found in this event", http.StatusNotFound)
			return
		}
	}
	s := h.simpleQuizHub().GetSimpleQuiz(moduleID)
	if s == nil || s.Players[playerID] == nil {
		http.NotFound(w, r)
		return
	}
	for id, p := range s.Players {
		if id != playerID && body.ParticipantID != "" && p.ParticipantID == body.ParticipantID {
			http.Error(w, "Participant already linked to another quiz player", http.StatusConflict)
			return
		}
	}
	_, err := h.simpleQuizHub().TryUpdateSimpleQuizExpected(moduleID, s, func(next *models.SimpleQuizSession) {
		next.Players[playerID].ParticipantID = body.ParticipantID
	})
	if err != nil {
		if errors.Is(err, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	invalidateEventCache(eventID)
	writeJSON(w, map[string]string{"playerId": playerID, "participantId": body.ParticipantID})
}

func clampSimpleQuizNickname(name string) string {
	nick := strings.TrimSpace(name)
	if runes := []rune(nick); len(runes) > 40 {
		nick = strings.TrimSpace(string(runes[:40]))
	}
	return nick
}

func (h *Handler) resolveSimpleQuizParticipantNickname(ctx context.Context, eventID, teamSourceModuleID, participantID string) string {
	if participantID == "" {
		return ""
	}
	if h.lookupParticipantName != nil {
		return clampSimpleQuizNickname(h.lookupParticipantName(ctx, eventID, teamSourceModuleID, participantID))
	}
	if h.deps.DB == nil {
		return ""
	}
	if teamSourceModuleID != "" {
		if activity, err := database.NewTeamsActivityRepository(h.deps.DB).Get(ctx, eventID, teamSourceModuleID); err == nil && activity != nil {
			for _, entrant := range activity.Entrants {
				if entrant.ParticipantID == participantID {
					if nick := clampSimpleQuizNickname(entrant.Name); nick != "" {
						return nick
					}
					break
				}
			}
		}
	}
	if participant, err := h.deps.DB.Participant(ctx, eventID, participantID); err == nil && participant != nil {
		return clampSimpleQuizNickname(participant.DisplayName)
	}
	return ""
}

func (h *Handler) JoinSimpleQuiz(w http.ResponseWriter, r *http.Request) {
	qh := h.simpleQuizHub()
	if qh == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	eventID, moduleID := simpleQuizIDs(r)
	var body struct {
		Nickname          string `json:"nickname"`
		Secret            string `json:"secret"`
		ParticipantID     string `json:"participantId"`
		ParticipantSecret string `json:"participantSecret"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	nick := strings.TrimSpace(body.Nickname)
	if len([]rune(nick)) > 40 {
		http.Error(w, "Nickname required (max 40 chars)", http.StatusBadRequest)
		return
	}
	if body.ParticipantID != "" {
		if len(body.ParticipantID) > 120 || len(body.ParticipantSecret) > 128 {
			http.Error(w, "Invalid participant proof", http.StatusForbidden)
			return
		}
		proofCheck := h.checkParticipantProof
		if proofCheck == nil {
			if h.deps.DB == nil {
				http.Error(w, "Invalid participant proof", http.StatusForbidden)
				return
			}
			proofCheck = h.deps.DB.CheckParticipantProof
		}
		hasProof, valid, err := proofCheck(r.Context(), eventID, body.ParticipantID, body.ParticipantSecret)
		if err != nil || !hasProof || !valid {
			http.Error(w, "Invalid participant proof", http.StatusForbidden)
			return
		}
	}
	if nick == "" {
		if body.ParticipantID == "" && body.Secret == "" {
			http.Error(w, "Nickname required (max 40 chars)", http.StatusBadRequest)
			return
		}
		if body.ParticipantID != "" {
			if sess := qh.GetSimpleQuiz(moduleID); sess != nil {
				alreadyLinked := false
				for _, p := range sess.Players {
					if p != nil && p.ParticipantID == body.ParticipantID {
						alreadyLinked = true
						break
					}
				}
				if !alreadyLinked {
					nick = h.resolveSimpleQuizParticipantNickname(r.Context(), eventID, sess.TeamSourceModuleID, body.ParticipantID)
				}
			}
		}
	}
	id := "sq_" + randHex(8)
	secret := randHex(16)
	player, reconnected, code := qh.JoinSimpleQuizWithParticipant(moduleID, nick, body.Secret, id, secret, time.Now(), body.ParticipantID)
	switch code {
	case hub.SimpleQuizJoinNoSession:
		http.Error(w, "Quiz is not launched yet", http.StatusNotFound)
		return
	case hub.SimpleQuizJoinClosed:
		http.Error(w, "Joining is closed", http.StatusConflict)
		return
	case hub.SimpleQuizJoinTaken:
		http.Error(w, "Nickname is already taken", http.StatusConflict)
		return
	case hub.SimpleQuizJoinParticipantTaken:
		http.Error(w, "Participant already linked to another quiz player", http.StatusConflict)
		return
	case hub.SimpleQuizJoinNicknameRequired:
		http.Error(w, "Nickname required (max 40 chars)", http.StatusBadRequest)
		return
	case hub.SimpleQuizJoinStorageError:
		http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		return
	}
	if reconnected {
		w.Header().Set("Cache-Control", "private, no-store")
		writeJSON(w, map[string]any{"playerId": player.ID, "secret": player.Secret, "nickname": player.Nickname, "reconnected": true})
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, map[string]any{"playerId": player.ID, "secret": player.Secret, "nickname": player.Nickname})
}

func (h *Handler) SubmitSimpleQuizAnswer(w http.ResponseWriter, r *http.Request) {
	qh := h.simpleQuizHub()
	if qh == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	eventID, moduleID := simpleQuizIDs(r)
	var body struct {
		PlayerID      string `json:"playerId"`
		Secret        string `json:"secret"`
		QuestionIndex int    `json:"questionIndex"`
		Text          string `json:"text"`
		AnswerID      string `json:"answerId"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if body.AnswerID == "" {
		if k := r.Header.Get("Idempotency-Key"); k != "" {
			body.AnswerID = k
		}
	}
	if body.AnswerID == "" {
		http.Error(w, "answerId (or Idempotency-Key) is required", http.StatusBadRequest)
		return
	}
	if _, err := uuid.Parse(body.AnswerID); err != nil {
		http.Error(w, "Invalid answer ID", http.StatusBadRequest)
		return
	}
	text := strings.TrimSpace(body.Text)
	if text == "" {
		http.Error(w, "Answer must not be empty", http.StatusBadRequest)
		return
	}
	if len([]rune(text)) > models.SimpleQuizMaxAnswerChars {
		http.Error(w, "Answer exceeds 2000 characters", http.StatusBadRequest)
		return
	}
	// Team mode: a linked participant with a source team may answer only
	// while holding the answering role. Unlinked or team-less players fall
	// back to individual answers.
	teamID := ""
	var teamRecipients []string
	if sess := qh.GetSimpleQuiz(moduleID); sess != nil && sess.TeamSourceModuleID != "" && h.deps.DB != nil {
		participantID := ""
		if player := sess.Players[body.PlayerID]; player != nil {
			participantID = player.ParticipantID
		}
		if participantID != "" {
			if activity, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), eventID, sess.TeamSourceModuleID); err == nil {
				if rights, ok := services.ResolveTeamAnswerRightsForModule(activity, moduleID, participantID, sess.TeamRoleID); ok {
					if !rights.IsResponder {
						http.Error(w, "Только ответственный за команду может отвечать", http.StatusForbidden)
						return
					}
					teamID = rights.TeamID
					teamRecipients = rights.MemberIDs
				}
			}
		}
	}
	id, code := qh.SubmitSimpleQuizAnswerTeam(moduleID, body.PlayerID, body.Secret, body.AnswerID, body.QuestionIndex, text, time.Now(), teamID, teamRecipients)
	switch code {
	case hub.SimpleQuizSubmitNoSession:
		http.Error(w, "No session", http.StatusNotFound)
	case hub.SimpleQuizSubmitUnknownPlayer:
		http.Error(w, "Unknown player", http.StatusForbidden)
	case hub.SimpleQuizSubmitDuplicate:
		writeJSON(w, map[string]any{"answerId": id, "duplicate": true})
	case hub.SimpleQuizSubmitClosed:
		http.Error(w, "Submissions are closed", http.StatusConflict)
	case hub.SimpleQuizSubmitWrongQuestion:
		http.Error(w, "Wrong question is active", http.StatusConflict)
	case hub.SimpleQuizSubmitDeadline:
		http.Error(w, "Deadline has passed", http.StatusConflict)
	case hub.SimpleQuizSubmitInvalid:
		http.Error(w, "Invalid question", http.StatusBadRequest)
	case hub.SimpleQuizSubmitStorageError:
		http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
	default:
		writeJSON(w, map[string]any{"answerId": id})
	}
}

func (h *Handler) GetSimpleQuizState(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil {
		writeJSON(w, map[string]string{"status": "inactive"})
		return
	}
	view := r.URL.Query().Get("view")
	if view == "" {
		view = "player"
	}
	playerID := r.URL.Query().Get("playerId")
	if !h.authorizeSimpleQuizView(w, r, s, view, playerID) {
		return
	}
	writeJSON(w, publicSimpleQuizState(s, view, playerID))
}

func (h *Handler) GetSimpleQuizQueue(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	token := r.URL.Query().Get("judgeToken")
	if token == "" {
		token = r.Header.Get("X-Judge-Token")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if !hub.ValidateSimpleJudgeToken(ctx, moduleID, token) {
		http.Error(w, "Invalid judge token", http.StatusForbidden)
		return
	}
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	q := r.URL.Query()
	qi, limit, err := simpleQuizQueueOptions(q, len(s.Questions))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	filter := q.Get("filter")
	if filter == "" {
		filter = "pending"
	}
	cursor := q.Get("cursor")
	writeJSON(w, buildSimpleQuizQueueResponse(s, qi, filter, cursor, limit))
}

type simpleQuizQueueRow struct {
	AnswerID      string  `json:"answerId"`
	QuestionIndex int     `json:"questionIndex"`
	Text          string  `json:"text"`
	Verdict       string  `json:"verdict"`
	UpdatedBy     string  `json:"updatedBy,omitempty"`
	AIModel       string  `json:"aiModel,omitempty"`
	AIConfidence  float64 `json:"aiConfidence,omitempty"`
	AIReason      string  `json:"aiReason,omitempty"`
	CreatedAt     string  `json:"createdAt"`
}

func buildSimpleQuizQueueResponse(s *models.SimpleQuizSession, qi int, filter, cursor string, limit int) map[string]any {
	rows := []simpleQuizQueueRow{}
	progress := progressAll(s)
	started := cursor == ""
	hasMore := false
	for _, a := range s.Answers {
		if !started {
			if a.ID == cursor {
				started = true
			}
			continue
		}
		if qi >= 0 && a.QuestionIndex != qi {
			continue
		}
		g, graded := s.Grades[a.ID]
		verdict := ""
		var updatedBy, aiModel, aiReason string
		var aiConfidence float64
		if graded && g != nil {
			verdict = g.Verdict
			updatedBy = g.UpdatedBy
			aiModel = g.AIModel
			aiConfidence = g.AIConfidence
			aiReason = g.AIReason
		}
		if verdict == "" {
			graded = false
		}
		if filter == "pending" && graded && verdict != models.SimpleQuizVerdictReviewLater {
			continue
		}
		if !graded {
			verdict = "pending"
		}
		if len(rows) >= limit {
			hasMore = true
			break
		}
		rows = append(rows, simpleQuizQueueRow{
			AnswerID: a.ID, QuestionIndex: a.QuestionIndex, Text: a.Text,
			Verdict: verdict, UpdatedBy: updatedBy,
			AIModel: aiModel, AIConfidence: aiConfidence, AIReason: aiReason,
			CreatedAt: a.CreatedAt.Format(time.RFC3339),
		})
	}
	nextCursor := ""
	if hasMore && len(rows) > 0 {
		nextCursor = rows[len(rows)-1].AnswerID
	}
	qs := make([]map[string]any, 0, len(s.Questions))
	for i, q := range s.Questions {
		qs = append(qs, map[string]any{
			"index": i, "id": q.ID, "text": q.Text,
			"imageId": q.ImageID, "imageAlt": q.ImageAlt,
			"points": q.Points, "timeLimit": q.TimeLimit,
			"judgeNotes":        q.JudgeNotes,
			"correctAnswerText": q.CorrectAnswerText,
			"hasCorrectAnswer":  strings.TrimSpace(q.CorrectAnswerText) != "",
			"revealed":          s.Revealed[i],
		})
	}
	return map[string]any{
		"answers": rows, "progress": progress,
		"gradingComplete": s.GradingComplete(),
		"nextCursor":      nextCursor,
		"questions":       qs,
		"total":           len(s.Questions),
		"status":          s.Status,
		"currentIndex":    s.CurrentIndex,
		"aiJudgeEnabled":  s.AIJudgeEnabled,
		"aiJudgeMode":     s.AIJudgeMode,
	}
}

func (h *Handler) GradeSimpleQuizAnswer(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	var body struct {
		AnswerID   string `json:"answerId"`
		Verdict    string `json:"verdict"`
		JudgeToken string `json:"judgeToken"`
		JudgeKey   string `json:"judgeKey"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if body.JudgeToken == "" {
		body.JudgeToken = r.Header.Get("X-Judge-Token")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if !hub.ValidateSimpleJudgeToken(ctx, moduleID, body.JudgeToken) {
		http.Error(w, "Invalid judge token", http.StatusForbidden)
		return
	}
	if body.Verdict != models.SimpleQuizVerdictRight &&
		body.Verdict != models.SimpleQuizVerdictWrong &&
		body.Verdict != models.SimpleQuizVerdictReviewLater {
		http.Error(w, "Verdict must be right, wrong or review_later", http.StatusBadRequest)
		return
	}
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	found := false
	for _, a := range s.Answers {
		if a.ID == body.AnswerID {
			found = true
			break
		}
	}
	if !found {
		http.Error(w, "Answer not found", http.StatusNotFound)
		return
	}
	by := body.JudgeKey
	if strings.TrimSpace(by) == "" {
		http.Error(w, "Judge key required", http.StatusBadRequest)
		return
	}
	updated, updateErr := hub.TryApplySimpleGrade(moduleID, body.JudgeToken, by, body.AnswerID, body.Verdict)
	if errors.Is(updateErr, postgres.ErrNotFound) {
		http.Error(w, "Answer not found", http.StatusNotFound)
		return
	}
	if updateErr != nil {
		if errors.Is(updateErr, postgres.ErrConflict) {
			http.Error(w, "Quiz changed; retry", http.StatusConflict)
		} else {
			http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		}
		return
	}
	writeJSON(w, map[string]any{
		"answerId": body.AnswerID, "verdict": body.Verdict,
		"gradingComplete": updated.GradingComplete(),
		"progress":        progressAll(updated),
	})
}

func (h *Handler) UndoSimpleQuizGrade(w http.ResponseWriter, r *http.Request) {
	quizHub := h.simpleQuizHub()
	if quizHub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	_, moduleID := simpleQuizIDs(r)
	var body struct {
		JudgeToken string `json:"judgeToken"`
		JudgeKey   string `json:"judgeKey"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if body.JudgeToken == "" {
		body.JudgeToken = r.Header.Get("X-Judge-Token")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if !quizHub.ValidateSimpleJudgeToken(ctx, moduleID, body.JudgeToken) {
		http.Error(w, "Invalid judge token", http.StatusForbidden)
		return
	}
	by := body.JudgeKey
	if strings.TrimSpace(by) == "" {
		http.Error(w, "Judge key required", http.StatusBadRequest)
		return
	}
	answerID, previous, updated, err := quizHub.UndoSimpleGrade(moduleID, body.JudgeToken, by)
	if errors.Is(err, postgres.ErrNotFound) {
		http.Error(w, "Nothing to undo", http.StatusBadRequest)
		return
	}
	if err != nil {
		if errors.Is(err, hub.ErrStaleSimpleGrade) {
			http.Error(w, "Another judge changed this answer; refresh the queue", http.StatusConflict)
			return
		}
		http.Error(w, "Quiz storage unavailable", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, map[string]any{"undone": answerID, "restored": previous, "gradingComplete": updated.GradingComplete()})
}

func (h *Handler) GetSimpleQuizResults(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	eventID, moduleID := simpleQuizIDs(r)
	s := hub.GetSimpleQuiz(moduleID)
	if s == nil {
		http.Error(w, "No session", http.StatusNotFound)
		return
	}
	view := r.URL.Query().Get("view")
	playerID := r.URL.Query().Get("playerId")
	if !h.authorizeSimpleQuizView(w, r, s, view, playerID) {
		return
	}
	resp := map[string]any{
		"status":           s.Status,
		"published":        s.Published,
		"publishedVersion": s.PublishedVer,
		"gradingComplete":  s.GradingComplete(),
	}
	// In team mode teams act as single users in the results: expose one
	// aggregated row per team (names/colors resolved from the source
	// Teams activity) alongside the per-responder published rows.
	if s.Published != nil && s.Published.TeamMode {
		var known []models.ActivityTeam
		if h.deps.DB != nil && s.TeamSourceModuleID != "" {
			if activity, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), eventID, s.TeamSourceModuleID); err == nil && activity != nil {
				known = activity.Teams
			}
		}
		if teams := s.Published.TeamResults(s.Answers, len(s.Questions), known); teams != nil {
			resp["teams"] = teams
			resp["teamMode"] = true
		}
	}
	if view == "host" || view == "judge" {
		if view == "judge" {
			token := r.URL.Query().Get("judgeToken")
			if token == "" {
				token = r.Header.Get("X-Judge-Token")
			}
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			if !hub.ValidateSimpleJudgeToken(ctx, moduleID, token) {
				http.Error(w, "Invalid judge token", http.StatusForbidden)
				return
			}
		}
		resp["working"] = s.ComputeWorkingResults()
		resp["progress"] = progressAll(s)
	}
	if view == "player" && playerID != "" && s.Published != nil {
		for _, p := range s.Published.Players {
			if p.PlayerID == playerID {
				resp["me"] = p
				break
			}
		}
		mine := []models.SimpleQuizAnswer{}
		for _, a := range s.Answers {
			if a.PlayerID == playerID {
				mine = append(mine, a)
			}
		}
		resp["myAnswers"] = mine
	}
	revealedAnswers := []map[string]any{}
	if s.AllowReveal {
		for i, q := range s.Questions {
			if s.Revealed[i] && strings.TrimSpace(q.CorrectAnswerText) != "" {
				revealedAnswers = append(revealedAnswers, map[string]any{
					"index": i,
					"text":  q.CorrectAnswerText,
				})
			}
		}
	}
	resp["revealedAnswers"] = revealedAnswers
	writeJSON(w, resp)
}

func (h *Handler) authorizeSimpleQuizView(w http.ResponseWriter, r *http.Request, s *models.SimpleQuizSession, view, playerID string) bool {
	w.Header().Set("Cache-Control", "private, no-store")
	if view == "host" && !h.canManageEventByID(r, s.EventID) {
		http.Error(w, "Administrator access required", http.StatusUnauthorized)
		return false
	}
	if view == "player" && playerID != "" {
		p := s.Players[playerID]
		secret := r.Header.Get("X-Player-Secret")
		if p == nil || secret == "" || subtle.ConstantTimeCompare([]byte(p.Secret), []byte(secret)) != 1 {
			http.Error(w, "Invalid player credentials", http.StatusForbidden)
			return false
		}
	}
	return true
}

func (h *Handler) RotateSimpleQuizJudgeToken(w http.ResponseWriter, r *http.Request) {
	hub := h.simpleQuizHub()
	if hub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	eventID, moduleID := simpleQuizIDs(r)
	if h.deps.DB == nil {
		http.Error(w, "DB unavailable", http.StatusInternalServerError)
		return
	}
	token := hub.GenerateJudgeTokenForModule(r.Context(), eventID, moduleID)
	if token == "" {
		http.Error(w, "Failed to rotate token", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"judgeToken": token})
}

func progressAll(s *models.SimpleQuizSession) []models.SimpleQuizGradingProgress {
	out := make([]models.SimpleQuizGradingProgress, 0, len(s.Questions))
	for i := range s.Questions {
		out = append(out, s.ProgressFor(i))
	}
	return out
}

func simpleQuizQueueOptions(q url.Values, totalQuestions int) (index, limit int, err error) {
	index, limit = -1, 20
	if value := q.Get("questionIndex"); value != "" {
		index, err = strconv.Atoi(value)
		if err != nil || index < -1 || index >= totalQuestions {
			return 0, 0, errors.New("invalid questionIndex")
		}
	}
	if value := q.Get("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 100 {
			return 0, 0, errors.New("invalid limit")
		}
	}
	return index, limit, nil
}
