package hub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/services"
)

var (
	ErrQuizNotActive       = errors.New("quiz session not active")
	ErrQuizEventMismatch   = errors.New("quiz session belongs to another event")
	ErrQuizFinishing       = errors.New("quiz results are being saved")
	ErrQuizFinished        = errors.New("quiz session already finished")
	ErrQuizPaused          = errors.New("quiz session is paused")
	ErrQuizNoMoreQuestions = errors.New("no more questions")
	ErrInvalidImageMeta    = errors.New("invalid image metadata")
)

func (h *QuizHub) processHostJoinWithTeamMode(client *Client, msg ClientMessage) {
	var eventID string
	var teamCfg services.TeamModeConfig
	var moduleID string
	if data, ok := msg.Payload.(map[string]interface{}); ok {
		moduleID, _ = data["moduleId"].(string)
	}
	if moduleID != "" && h.eventByModule != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if event, err := h.eventByModule(ctx, moduleID); err == nil && event != nil {
			eventID = event.ID
			teamCfg, _ = services.ParseTeamMode(quizDataModuleData(event, moduleID))
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if session := h.sessions[moduleID]; session != nil && session.State == "finishing" {
		return
	}
	if moduleID != "" && eventID != "" {
		if session, exists := h.sessions[moduleID]; !exists || session == nil {
			h.sessions[moduleID] = &models.QuizSession{
				EventID:            eventID,
				ModuleID:           moduleID,
				State:              "lobby",
				Players:            make(map[string]*models.Player),
				PlayerSignals:      []models.PlayerSignal{},
				AnswerCounts:       make(map[int]int),
				TeamSourceModuleID: teamCfg.SourceModuleID,
				TeamRoleID:         teamCfg.RoleID,
			}
		} else if session.State == "lobby" {
			if session.EventID == "" {
				session.EventID = eventID
			}
			session.TeamSourceModuleID = teamCfg.SourceModuleID
			session.TeamRoleID = teamCfg.RoleID
		}
	}
	h.processHostJoin(client, msg)
}

func (h *QuizHub) processHostJoin(client *Client, msg ClientMessage) {
	client.IsHost, client.IsProjector = false, false
	data, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}
	moduleID, _ := data["moduleId"].(string)

	DebugLog("host:join received for module: %s", moduleID)

	client.ModuleID = moduleID
	client.IsHost = true

	if _, exists := h.sessions[moduleID]; !exists {
		DebugLog("host:join: Creating new session for module: %s", moduleID)
		h.sessions[moduleID] = &models.QuizSession{
			ModuleID:      moduleID,
			State:         "lobby",
			Players:       make(map[string]*models.Player),
			PlayerSignals: []models.PlayerSignal{},
			AnswerCounts:  make(map[int]int),
		}
	} else {
		DebugLog("host:join: Session exists for module: %s, state: %s, players: %d", moduleID, h.sessions[moduleID].State, len(h.sessions[moduleID].Players))
	}

	statePayload := map[string]interface{}{
		"state":          h.sessions[moduleID].State,
		"currentIndex":   h.sessions[moduleID].CurrentIndex,
		"totalQuestions": len(h.sessions[moduleID].Questions),
		"runId":          h.sessions[moduleID].RunID,
	}
	h.cmdStateTimingLocked(moduleID, h.sessions[moduleID], statePayload)
	jsonMsg, _ := json.Marshal(ServerMessage{
		Type:    "cmd:state",
		Payload: statePayload,
	})
	if !h.sendToClientLocked(client, jsonMsg) {
		return
	}

	jsonMsg2, _ := json.Marshal(ServerMessage{
		Type:    "state:update",
		Payload: h.sessions[moduleID],
	})
	if !h.sendToClientLocked(client, jsonMsg2) {
		return
	}
	DebugLog("host:join: Sent state:update to host for module: %s", moduleID)
}

func (h *QuizHub) WrongPictureAspects(ctx context.Context, questions []models.QuizQuestion) (map[int]float64, error) {
	aspects := make(map[int]float64)
	for i, question := range questions {
		if question.Type != models.QuestionTypeWrongPictures {
			continue
		}
		if h.db == nil {
			aspects[i] = 1
			continue
		}
		if question.ImageID == nil || *question.ImageID == "" {
			return nil, fmt.Errorf("%w: question %d missing image", ErrInvalidImageMeta, i)
		}
		media, mediaErr := h.db.Media(ctx, *question.ImageID)
		if mediaErr != nil || media.Width <= 0 || media.Height <= 0 {
			return nil, fmt.Errorf("%w: question %d missing dimensions: %v", ErrInvalidImageMeta, i, mediaErr)
		}
		aspects[i] = float64(media.Width) / float64(media.Height)
	}
	return aspects, nil
}

func (h *QuizHub) startQuizSessionLocked(session *models.QuizSession, moduleID, eventID string, questions []models.QuizQuestion, aspects map[int]float64, autoAdvance bool, teamCfg services.TeamModeConfig) error {
	if session == nil {
		return ErrQuizNotActive
	}
	if session.EventID != "" && eventID != "" && session.EventID != eventID {
		return ErrQuizEventMismatch
	}
	if session.State == "finishing" {
		return ErrQuizFinishing
	}
	if len(questions) == 0 {
		return ErrQuizNoMoreQuestions
	}

	session.RunID = uuid.NewString()
	session.EventID = eventID
	session.AutoAdvance = autoAdvance
	session.Paused = false
	session.PausedPhase = ""
	session.PausedRemainingMs = 0
	session.PausedAt = time.Time{}
	session.CurrentIndex = 0
	session.PlayerSignals = []models.PlayerSignal{}
	session.AnswerCounts = make(map[int]int)
	session.AnsweredPlayerIDs = make(map[string]struct{})
	session.TeamSourceModuleID = teamCfg.SourceModuleID
	session.TeamRoleID = teamCfg.RoleID
	session.AnsweredTeamIDs = make(map[string]struct{})
	session.TeamAnswers = nil
	session.Streaks = make(map[string]int)
	if teamCfg.Enabled() {
		// Guarantee session.Players holds only team actors (never stale
		// individual lobby entries even if an activity lookup failed).
		session.Players = make(map[string]*models.Player)
		for client := range h.clients {
			if client.ModuleID == moduleID && !client.IsHost && !client.IsProjector && client.teamRights != nil && client.teamRights.TeamID != "" {
				ensureTeamActorLocked(session, client.teamRights)
			}
		}
	}
	for _, player := range session.Players {
		if player != nil {
			player.Score = 0
			player.JoinedQuestionIndex = 0
		}
	}
	session.WrongPictureAspects = aspects
	session.Questions = questions
	session.Batches = CalculateBatches(questions)
	session.StartTime = time.Now().Unix()

	firstLimit := effectiveSessionTimeLimit(session, questions[0])
	qWindow := models.QuestionWindow{
		QuestionIndex: int64(session.CurrentIndex),
		StartTime:     session.StartTime,
		EndTime:       session.StartTime + firstLimit,
		GraceEndTime:  session.StartTime + firstLimit + GracePeriodSeconds,
		State:         "active",
	}
	session.QuestionWindows = []models.QuestionWindow{qWindow}

	if len(session.Batches) > 0 {
		h.broadcastToSessionLocked(moduleID, ServerMessage{
			Type:    "data:batch",
			Payload: session.Batches[0],
		})
	}

	if autoAdvance {
		h.enterActiveQuestionLocked(session, session.CurrentIndex)
		h.broadcastToSessionLocked(moduleID, ServerMessage{
			Type:    "state:update",
			Payload: session,
		})
		return nil
	}

	session.State = "question-presenting"
	explainTime := session.Questions[session.CurrentIndex].ExplainTime
	if explainTime == 0 {
		explainTime = 5
	}
	h.broadcastToSessionLocked(moduleID, ServerMessage{
		Type:    "cmd:state",
		Payload: map[string]interface{}{"state": "question-presenting", "currentIndex": session.CurrentIndex, "totalQuestions": len(session.Questions), "timeLimit": explainTime, "runId": session.RunID},
	})
	h.broadcastToSessionLocked(moduleID, ServerMessage{
		Type:    "state:update",
		Payload: session,
	})

	h.scheduleQuizTransitionLocked(session, time.Duration(explainTime)*time.Second)
	return nil
}

func (h *QuizHub) nextQuizQuestionLocked(session *models.QuizSession, eventID string) error {
	if session == nil {
		return ErrQuizNotActive
	}
	if session.EventID != "" && eventID != "" && session.EventID != eventID {
		return ErrQuizEventMismatch
	}
	if h.closed || session.State == "finishing" {
		return ErrQuizFinishing
	}
	if session.State == "finished" {
		return ErrQuizFinished
	}
	if session.Paused {
		return ErrQuizPaused
	}
	if session.CurrentIndex+1 >= len(session.Questions) {
		return ErrQuizNoMoreQuestions
	}
	if session.Streaks == nil {
		session.Streaks = make(map[string]int)
	}
	for playerID := range session.Players {
		if _, answered := session.AnsweredPlayerIDs[playerID]; !answered {
			session.Streaks[playerID] = 0
		}
	}
	session.CurrentIndex++
	session.AnswerCounts = make(map[int]int)
	session.AnsweredPlayerIDs = make(map[string]struct{})
	session.AnsweredTeamIDs = make(map[string]struct{})
	session.StartTime = time.Now().Unix()

	limit := effectiveSessionTimeLimit(session, session.Questions[session.CurrentIndex])
	qWindow := models.QuestionWindow{
		QuestionIndex: int64(session.CurrentIndex),
		StartTime:     session.StartTime,
		EndTime:       session.StartTime + limit,
		GraceEndTime:  session.StartTime + limit + GracePeriodSeconds,
		State:         "active",
	}
	session.QuestionWindows = append(session.QuestionWindows, qWindow)
	batchIndex := session.CurrentIndex / MaxQuestionsPerBatch
	if batchIndex < len(session.Batches) {
		h.broadcastToSessionLocked(session.ModuleID, ServerMessage{
			Type: "data:batch", Payload: session.Batches[batchIndex],
		})
	}

	if session.AutoAdvance {
		h.enterActiveQuestionLocked(session, session.CurrentIndex)
		h.broadcastToSessionLocked(session.ModuleID, ServerMessage{
			Type:    "state:update",
			Payload: session,
		})
		return nil
	}

	session.State = "question-presenting"
	explainTime := session.Questions[session.CurrentIndex].ExplainTime
	if explainTime == 0 {
		explainTime = 5
	}
	h.broadcastToSessionLocked(session.ModuleID, ServerMessage{
		Type:    "cmd:state",
		Payload: map[string]interface{}{"state": "question-presenting", "currentIndex": session.CurrentIndex, "totalQuestions": len(session.Questions), "timeLimit": explainTime, "runId": session.RunID},
	})

	h.scheduleQuizTransitionLocked(session, time.Duration(explainTime)*time.Second)
	return nil
}

func (h *QuizHub) StartQuizSession(moduleID, eventID string, questions []models.QuizQuestion, aspects map[int]float64) (*models.QuizSession, error) {
	return h.StartQuizSessionWithMode(moduleID, eventID, questions, aspects, false)
}

func (h *QuizHub) StartQuizSessionWithTeamMode(moduleID, eventID string, questions []models.QuizQuestion, aspects map[int]float64, autoAdvance bool, teamCfg services.TeamModeConfig) (*models.QuizSession, error) {
	return h.StartQuizSessionWithTeamActivity(moduleID, eventID, questions, aspects, autoAdvance, teamCfg, nil)
}

func (h *QuizHub) StartQuizSessionWithTeamActivity(moduleID, eventID string, questions []models.QuizQuestion, aspects map[int]float64, autoAdvance bool, teamCfg services.TeamModeConfig, activity *models.TeamsActivity) (*models.QuizSession, error) {
	if activity != nil {
		h.cacheTeamsActivity(activity)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, ErrQuizFinishing
	}
	session, exists := h.sessions[moduleID]
	if !exists || session == nil {
		session = &models.QuizSession{
			EventID:       eventID,
			ModuleID:      moduleID,
			State:         "lobby",
			Players:       make(map[string]*models.Player),
			PlayerSignals: []models.PlayerSignal{},
			AnswerCounts:  make(map[int]int),
		}
		h.sessions[moduleID] = session
	}
	if teamCfg.Enabled() && activity != nil {
		session.EventID = eventID
		session.TeamSourceModuleID = teamCfg.SourceModuleID
		session.TeamRoleID = teamCfg.RoleID
		h.applyTeamsActivityLocked(session, activity, true, false)
	}
	if err := h.startQuizSessionLocked(session, moduleID, eventID, questions, aspects, autoAdvance, teamCfg); err != nil {
		return nil, err
	}
	return snapshotSession(session), nil
}

func (h *QuizHub) StartQuizSessionWithMode(moduleID, eventID string, questions []models.QuizQuestion, aspects map[int]float64, autoAdvance bool) (*models.QuizSession, error) {
	return h.StartQuizSessionWithTeamMode(moduleID, eventID, questions, aspects, autoAdvance, services.TeamModeConfig{})
}

func (h *QuizHub) NextQuizQuestion(moduleID, eventID string) (*models.QuizSession, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	session := h.sessions[moduleID]
	if err := h.nextQuizQuestionLocked(session, eventID); err != nil {
		return nil, err
	}
	return snapshotSession(session), nil
}

func (h *QuizHub) FinishQuizSession(moduleID, eventID string) (*models.QuizSession, error) {
	h.mu.Lock()
	session := h.sessions[moduleID]
	if session == nil {
		h.mu.Unlock()
		return nil, ErrQuizNotActive
	}
	if session.EventID != "" && eventID != "" && session.EventID != eventID {
		h.mu.Unlock()
		return nil, ErrQuizEventMismatch
	}
	if session.State == "finishing" {
		h.mu.Unlock()
		return nil, ErrQuizFinishing
	}
	if session.State == "finished" {
		snap := snapshotSession(session)
		h.mu.Unlock()
		return snap, nil
	}
	if err := h.finishQuizSessionLocked(moduleID, session, nil); err != nil {
		return nil, err
	}
	return h.GetSession(moduleID), nil
}

func (h *QuizHub) processHostStartQuiz(client *Client, msg ClientMessage) {
	h.mu.RLock()
	isHost, moduleID := client.IsHost, client.ModuleID
	allowGameStart := h.allowGameStart
	h.mu.RUnlock()
	if !isHost {
		return
	}
	if allowGameStart != nil {
		if ok, _, retryAfter := allowGameStart(); !ok {
			if retryAfter <= 0 {
				retryAfter = 15
			}
			h.sendToClient(client, mustMarshal(ServerMessage{
				Type: "cmd:error",
				Payload: map[string]any{
					"code":       "service_busy",
					"message":    "Sorry, the service is currently busy. Please try again in a moment.",
					"retryAfter": retryAfter,
				},
			}))
			return
		}
	}
	if h.eventByModule == nil {
		log.Printf("Error finding event for module %s: event lookup unavailable", moduleID)
		h.sendToClient(client, mustMarshal(ServerMessage{Type: "cmd:error", Payload: map[string]any{"code": "start_failed", "message": "Could not load quiz event. Please try again."}}))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	event, err := h.eventByModule(ctx, moduleID)
	if err != nil || event == nil {
		log.Printf("Error finding event for module %s: %v", moduleID, err)
		h.sendToClient(client, mustMarshal(ServerMessage{Type: "cmd:error", Payload: map[string]any{"code": "start_failed", "message": "Could not load quiz event. Please try again."}}))
		return
	}
	quizData, err := quizDataForModule(event, moduleID)
	if err != nil {
		log.Printf("Cannot start quiz for module %s: %v", moduleID, err)
		h.sendToClient(client, mustMarshal(ServerMessage{Type: "cmd:error", Payload: map[string]any{"code": "start_failed", "message": "Cannot start quiz: " + err.Error()}}))
		return
	}
	aspects, err := h.WrongPictureAspects(ctx, quizData.Questions)
	if err != nil {
		log.Printf("Cannot start Wrong Pictures for module %s: %v", moduleID, err)
		h.sendToClient(client, mustMarshal(ServerMessage{Type: "cmd:error", Payload: map[string]any{"code": "invalid_image_metadata", "message": "This image has no dimensions. Reupload it before starting the quiz."}}))
		return
	}
	teamCfg, _ := services.ParseTeamMode(quizDataModuleData(event, moduleID))
	var teamActivity *models.TeamsActivity
	var teamActivityResolved bool
	if teamCfg.Enabled() && h.db != nil {
		activity, resolved, hadErr := h.fetchTeamsActivity(ctx, event.ID, teamCfg.SourceModuleID)
		if resolved && !hadErr {
			teamActivity = activity
			teamActivityResolved = true
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || !client.IsHost || client.ModuleID != moduleID {
		return
	}

	if session := h.sessions[moduleID]; session != nil && teamCfg.Enabled() {
		session.EventID = event.ID
		session.TeamSourceModuleID = teamCfg.SourceModuleID
		session.TeamRoleID = teamCfg.RoleID
		if teamActivityResolved {
			h.applyTeamsActivityLocked(session, teamActivity, true, false)
		}
	}
	if err := h.startQuizSessionLocked(h.sessions[moduleID], client.ModuleID, event.ID, quizData.Questions, aspects, quizData.AutoAdvance, teamCfg); err != nil {
		if errors.Is(err, ErrQuizFinishing) {
			h.sendToClientLocked(client, mustMarshal(ServerMessage{Type: "cmd:error", Payload: map[string]any{
				"code": "quiz_finishing", "message": "Quiz results are being saved. Wait a moment and try again.",
			}}))
		} else {
			h.sendToClientLocked(client, mustMarshal(ServerMessage{Type: "cmd:error", Payload: map[string]any{
				"code": "start_failed", "message": err.Error(),
			}}))
		}
	}
}

func quizDataModuleData(event *models.Event, moduleID string) map[string]any {
	for _, mod := range event.Modules {
		if mod.ID == moduleID {
			return mod.Data
		}
	}
	return nil
}

func quizDataForModule(event *models.Event, moduleID string) (models.QuizModuleData, error) {
	for _, mod := range event.Modules {
		if mod.ID != moduleID {
			continue
		}
		data, err := json.Marshal(mod.Data)
		if err != nil {
			return models.QuizModuleData{}, err
		}
		var quiz models.QuizModuleData
		if err := json.Unmarshal(data, &quiz); err != nil {
			return models.QuizModuleData{}, err
		}
		if len(quiz.Questions) == 0 {
			return models.QuizModuleData{}, fmt.Errorf("no questions")
		}
		return quiz, nil
	}
	return models.QuizModuleData{}, fmt.Errorf("module not found in event")
}

func (h *QuizHub) processHostNextQuestion(client *Client, msg ClientMessage) {
	if !client.IsHost {
		return
	}
	if err := h.nextQuizQuestionLocked(h.sessions[client.ModuleID], ""); err != nil {
		DebugLog("host:next_question ignored for module %s: %v", client.ModuleID, err)
	}
}

func (h *QuizHub) processHostShowResults(client *Client, msg ClientMessage) {
	if !client.IsHost {
		return
	}
	h.showResultsLocked(h.sessions[client.ModuleID])
}

func (h *QuizHub) processHostShowLeaderboard(client *Client, msg ClientMessage) {
	if !client.IsHost {
		return
	}
	session := h.sessions[client.ModuleID]
	if session != nil {
		if session.State == "finishing" || session.State == "finished" {
			return
		}
		h.cancelQuizTransitionLocked(client.ModuleID)
		session.Paused = false
		session.PausedPhase = ""
		session.PausedRemainingMs = 0
		session.PausedAt = time.Time{}
		session.State = "leaderboard"
		h.broadcastToSessionLocked(session.ModuleID, ServerMessage{
			Type:    "cmd:state",
			Payload: map[string]interface{}{"state": session.State, "currentIndex": session.CurrentIndex, "totalQuestions": len(session.Questions), "runId": session.RunID},
		})

		h.broadcastToSessionLocked(session.ModuleID, ServerMessage{
			Type:    "state:update",
			Payload: session,
		})
	}
}

func (h *QuizHub) processHostEndQuiz(client *Client, msg ClientMessage) {
	h.mu.Lock()
	if !client.IsHost {
		h.mu.Unlock()
		return
	}
	moduleID := client.ModuleID
	session := h.sessions[moduleID]
	_ = h.finishQuizSessionLocked(moduleID, session, client)
}

func (h *QuizHub) finishQuizSessionLocked(moduleID string, session *models.QuizSession, notifyClient *Client) error {
	if session == nil || session.State == "finishing" || session.State == "finished" {
		h.mu.Unlock()
		return nil
	}
	if session.RunID == "" {
		session.RunID = uuid.NewString()
	}
	runID := session.RunID
	previous := session.State
	wasPaused := session.Paused
	savedPausedPhase := session.PausedPhase
	savedPausedRemainingMs := session.PausedRemainingMs
	savedPausedAt := session.PausedAt
	pending := h.quizTimers[moduleID]
	h.cancelQuizTransitionLocked(moduleID)
	session.State = "finishing"
	session.Paused = false
	session.PausedPhase = ""
	session.PausedRemainingMs = 0
	session.PausedAt = time.Time{}
	snapshot := snapshotSession(session)
	h.mu.Unlock()
	var err error
	if h.saveQuiz == nil {
		err = fmt.Errorf("quiz result store unavailable")
	} else {
		err = h.saveQuiz(snapshot)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	current := h.sessions[moduleID]
	if current != session || current.RunID != runID {
		return err
	}
	if err != nil {
		current.State = previous
		if wasPaused {
			current.Paused = true
			current.PausedPhase = savedPausedPhase
			current.PausedRemainingMs = savedPausedRemainingMs
			current.PausedAt = savedPausedAt
		} else if pending != nil {
			phase := pending.phase
			if phase == "" {
				phase = quizPhaseActivate
			}
			h.scheduleQuizPhaseLocked(current, phase, time.Until(pending.deadline))
		}
		log.Printf("Error saving quiz results for module %s: %v", moduleID, err)
		if notifyClient != nil {
			if _, ok := h.clients[notifyClient]; ok {
				h.sendToClientLocked(notifyClient, mustMarshal(ServerMessage{Type: "cmd:error", Payload: map[string]interface{}{"code": "save_failed", "message": "Could not save results. Retry ending the quiz."}}))
			}
		} else {
			h.broadcastToHostsAndProjectorsLocked(moduleID, ServerMessage{Type: "cmd:error", Payload: map[string]interface{}{"code": "save_failed", "message": "Could not save results. Retry ending the quiz."}})
		}
		return err
	}
	current.State = "finished"
	payload := map[string]interface{}{"state": "finished", "currentIndex": current.CurrentIndex, "totalQuestions": len(current.Questions), "runId": current.RunID}
	if current.AutoAdvance {
		payload["autoAdvance"] = true
	}
	h.broadcastToSessionLocked(moduleID, ServerMessage{Type: "cmd:state", Payload: payload})
	h.broadcastToSessionLocked(moduleID, ServerMessage{Type: "state:update", Payload: current})
	return nil
}

func (h *QuizHub) processHostResetQuiz(client *Client, msg ClientMessage) {
	if !client.IsHost {
		DebugLog("host:reset_quiz rejected - not a host")
		return
	}
	DebugLog("host:reset_quiz received for module: %s", client.ModuleID)
	h.resetSessionLocked(client.ModuleID)
	DebugLog("host:reset_quiz completed for module: %s", client.ModuleID)
}
