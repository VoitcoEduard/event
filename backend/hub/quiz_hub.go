package hub

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/mljudge"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/scoring"
	"github.com/user/go-expo-sample/backend/services"
)

const (
	GracePeriodSeconds   = 2
	TargetBatchSize      = 50 * 1024
	MaxQuestionsPerBatch = 50

	DefaultQuestionTimeLimit = scoring.DefaultQuestionTimeLimit
)

func EffectiveTimeLimit(q models.QuizQuestion) int64 {
	return scoring.EffectiveTimeLimit(q)
}

type AcceptanceResult struct {
	Valid  bool
	Scored bool
	Reason string
}

func CanAcceptSignal(qw models.QuestionWindow, signalTime int64) AcceptanceResult {
	if signalTime <= qw.EndTime {
		return AcceptanceResult{Valid: true, Scored: true, Reason: "on_time"}
	}
	if signalTime <= qw.GraceEndTime {
		return AcceptanceResult{Valid: true, Scored: false, Reason: "grace_period"}
	}
	return AcceptanceResult{Valid: false, Scored: false, Reason: "too_late"}
}

func CalculateBatches(questions []models.QuizQuestion) []models.QuestionBatch {
	if len(questions) == 0 {
		return []models.QuestionBatch{}
	}

	var batches []models.QuestionBatch
	batchSize := min(MaxQuestionsPerBatch, len(questions))
	totalBatches := (len(questions) + batchSize - 1) / batchSize

	for i := 0; i < totalBatches; i++ {
		start := i * batchSize
		end := min(start+batchSize, len(questions))

		batch := models.QuestionBatch{
			BatchIndex:   i,
			TotalBatches: totalBatches,
			Questions:    questions[start:end],
			NextBatchAt:  end - 2,
			StartIndex:   start,
			EndIndex:     end - 1,
		}
		batches = append(batches, batch)
	}

	return batches
}

type QuizHub struct {
	db              *postgres.Store
	playerIdentity  PlayerIdentityStore
	simpleQuizLocks [256]sync.Mutex
	authService     *auth.Service
	quizResults     *services.QuizResultService
	eventByModule   func(context.Context, string) (*models.Event, error)
	eventByID       func(context.Context, string) (*models.Event, error)
	teamsByEvent    func(context.Context, string) ([]models.Team, error)
	saveQuiz        func(*models.QuizSession) error
	saveTeams       func(string, string, string) (*models.TeamResult, error)
	clients         map[*Client]bool
	closed          bool

	sessions   map[string]*models.QuizSession
	quizTimers map[string]*quizTransition

	simpleQuizSessions        map[string]*models.SimpleQuizSession
	simpleQuizUndo            map[string]map[string][]simpleQuizUndoEntry
	simpleQuizTimers          map[string]*time.Timer
	simpleQuizTimerGeneration map[string]uint64

	mlProvider      mljudge.Provider
	mlCache         *mljudge.TieredCache
	aiJudgeQueue    chan simpleQuizAIJob
	aiJudgeCtx      context.Context
	aiJudgeCancel   context.CancelFunc
	aiJudgeInflight map[string]*simpleQuizAIInflight
	aiJudgePending  map[simpleQuizAIBatchKey]*simpleQuizAIBatch
	aiJudgeCoalesce time.Duration
	aiJudgeMu       sync.Mutex
	aiJudgeStarted  bool

	allowGameStart func() (bool, string, int)

	teamsCacheMu       sync.Mutex
	teamsActivityCache map[string]teamsActivityCacheEntry

	mu sync.RWMutex
}

// Stats summarizes live WebSocket and active game load in the hub.
type Stats struct {
	Clients                  int
	ActiveQuizSessions       int
	ActiveSimpleQuizSessions int
}

// SetGameStartGuard registers an optional admission check invoked before a host
// starts a quiz over WebSocket.
func (h *QuizHub) SetGameStartGuard(fn func() (bool, string, int)) {
	if h == nil {
		return
	}
	h.mu.Lock()
	h.allowGameStart = fn
	h.mu.Unlock()
}

// Stats returns a point-in-time count of connected WebSocket clients and active
// quiz / simple-quiz sessions.
func (h *QuizHub) Stats() Stats {
	if h == nil {
		return Stats{}
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	activeQuiz := 0
	for _, s := range h.sessions {
		if s != nil && s.State != "" && s.State != "inactive" && s.State != "finished" {
			activeQuiz++
		}
	}
	activeSimple := 0
	for _, s := range h.simpleQuizSessions {
		if s != nil && s.Status != "" && s.Status != models.SimpleQuizStateCompleted {
			activeSimple++
		}
	}
	return Stats{
		Clients:                  len(h.clients),
		ActiveQuizSessions:       activeQuiz,
		ActiveSimpleQuizSessions: activeSimple,
	}
}

type PlayerIdentityStore interface {
	GetEventByModule(context.Context, string) (*models.Event, error)
	CheckParticipantProof(context.Context, string, string, string) (bool, bool, error)
	EnsureParticipant(context.Context, *models.Participant) (*models.Participant, error)
}

type Dependencies struct {
	DB             *postgres.Store
	PlayerIdentity PlayerIdentityStore
	AuthService    *auth.Service
	Events         *services.EventService
	Teams          *database.TeamRepository
	QuizResults    *services.QuizResultService
	MLProvider     mljudge.Provider
	MLCache        *mljudge.TieredCache
}

// ActiveUser resolves an active authenticated user from a session token.
func (h *QuizHub) ActiveUser(token string) (auth.User, bool) {
	if h.authService == nil || token == "" {
		return auth.User{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, user, err := h.authService.Store.Resolve(ctx, token)
	if err != nil || user.Status != "active" {
		return auth.User{}, false
	}
	return user, true
}

// RoleActive reports whether the session token belongs to an active user
// holding at least minRole in the global role hierarchy.
func (h *QuizHub) RoleActive(token, minRole string) bool {
	user, ok := h.ActiveUser(token)
	return ok && auth.HasRole(user.Role, minRole)
}

// AdminActive gates admin-only host actions: admin or owner.
func (h *QuizHub) AdminActive(token string) bool {
	return h.RoleActive(token, auth.RoleAdmin)
}

// HostActive gates live hosting messages and keeps privileged sockets open.
func (h *QuizHub) HostActive(token string) bool {
	return h.RoleActive(token, auth.RoleHost)
}

// CanManageModule reports whether the session holder may control live hosting
// actions for moduleID (admins always; regular users only for quick games they own).
func (h *QuizHub) CanManageModule(token, moduleID string) bool {
	user, ok := h.ActiveUser(token)
	if !ok || !auth.HasRole(user.Role, auth.RoleHost) {
		return false
	}
	if auth.HasRole(user.Role, auth.RoleAdmin) {
		return true
	}
	if h.eventByModule == nil || moduleID == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	event, err := h.eventByModule(ctx, moduleID)
	if err != nil || event == nil {
		return false
	}
	return event.Kind == models.EventKindQuickGame && event.OwnerUserID != "" && event.OwnerUserID == user.ID
}

// CanManageEvent reports whether the session holder may control event-level
// live hosting actions for eventID (admins always; regular users only for quick games they own).
func (h *QuizHub) CanManageEvent(token, eventID string) bool {
	user, ok := h.ActiveUser(token)
	if !ok || !auth.HasRole(user.Role, auth.RoleHost) {
		return false
	}
	if auth.HasRole(user.Role, auth.RoleAdmin) {
		return true
	}
	if h.eventByID == nil || eventID == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	event, err := h.eventByID(ctx, eventID)
	if err != nil || event == nil {
		return false
	}
	return event.Kind == models.EventKindQuickGame && event.OwnerUserID != "" && event.OwnerUserID == user.ID
}

// CanManageModuleForEvent verifies both that moduleID belongs to eventID and
// that the session holder may manage that event.
func (h *QuizHub) CanManageModuleForEvent(token, eventID, moduleID string) bool {
	user, ok := h.ActiveUser(token)
	if !ok || !auth.HasRole(user.Role, auth.RoleHost) {
		return false
	}
	if eventID == "" || moduleID == "" {
		return false
	}
	if h.eventByModule == nil {
		return auth.HasRole(user.Role, auth.RoleAdmin)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	event, err := h.eventByModule(ctx, moduleID)
	if err != nil || event == nil || event.ID != eventID {
		return false
	}
	if auth.HasRole(user.Role, auth.RoleAdmin) {
		return true
	}
	return event.Kind == models.EventKindQuickGame && event.OwnerUserID != "" && event.OwnerUserID == user.ID
}

func NewQuizHub(deps Dependencies) *QuizHub {
	identity := deps.PlayerIdentity
	if identity == nil && deps.DB != nil {
		identity = deps.DB
	}
	mlCache := deps.MLCache
	if mlCache == nil && deps.MLProvider != nil {
		mlCache = mljudge.NewTieredCache(nil)
	}
	h := &QuizHub{
		db:                        deps.DB,
		playerIdentity:            identity,
		authService:               deps.AuthService,
		quizResults:               deps.QuizResults,
		clients:                   make(map[*Client]bool),
		sessions:                  make(map[string]*models.QuizSession),
		quizTimers:                make(map[string]*quizTransition),
		simpleQuizSessions:        make(map[string]*models.SimpleQuizSession),
		simpleQuizUndo:            make(map[string]map[string][]simpleQuizUndoEntry),
		simpleQuizTimers:          make(map[string]*time.Timer),
		simpleQuizTimerGeneration: make(map[string]uint64),
		mlProvider:                deps.MLProvider,
		mlCache:                   mlCache,
	}
	if deps.Events != nil {
		h.eventByModule = deps.Events.GetByModule
		h.eventByID = deps.Events.Get
	} else if deps.DB != nil {
		h.eventByModule = deps.DB.GetEventByModule
		h.eventByID = deps.DB.GetEvent
	}
	if deps.Teams != nil {
		h.teamsByEvent = deps.Teams.GetByEventID
	}
	if deps.QuizResults != nil {
		h.saveQuiz = h.saveQuizResults
	}
	h.saveTeams = h.saveTeamResults
	return h
}

func (h *QuizHub) Run() {
}

func (h *QuizHub) Shutdown() {
	h.mu.Lock()
	h.closed = true
	for moduleID := range h.quizTimers {
		h.cancelQuizTransitionLocked(moduleID)
	}
	for moduleID, timer := range h.simpleQuizTimers {
		if timer != nil {
			timer.Stop()
		}
		delete(h.simpleQuizTimers, moduleID)
	}
	clients := make([]*Client, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.Unlock()
	h.stopSimpleQuizAIJudge()
	for _, client := range clients {
		if client.conn != nil {
			_ = client.conn.Close()
		}
	}
}

func (h *QuizHub) Register(client *Client) bool {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		if client.conn != nil {
			_ = client.conn.Close()
		}
		return false
	}
	h.clients[client] = true
	h.mu.Unlock()
	log.Println("New client registered")
	return true
}

func (h *QuizHub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		close(client.send)
		log.Println("Client unregistered")

		if client.ModuleID != "" && !client.IsHost {
		}
	}
}

func (h *QuizHub) BroadcastToSession(moduleID string, message interface{}) {
	jsonMsg, err := json.Marshal(message)
	if err != nil {
		log.Println("Error marshalling broadcast message:", err)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if client.ModuleID == moduleID {
			select {
			case client.send <- jsonMsg:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

func (h *QuizHub) ProcessMessage(client *Client, message []byte) {
	var msg ClientMessage
	defer func() {
		if r := recover(); r != nil {
			log.Printf("recovered panic in hub handler %q: %v\n%s", msg.Type, r, debug.Stack())
		}
	}()
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Println("Error unmarshalling message:", err)
		return
	}
	if strings.HasSuffix(msg.Type, ":join") || strings.HasSuffix(msg.Type, "_join") {
		h.mu.Lock()
		client.quizBinding = nil
		h.mu.Unlock()
	}
	if strings.HasPrefix(msg.Type, "host:") || msg.Type == "simple:host_join" || msg.Type == "simple:audio" {
		targetModuleID := client.ModuleID
		if data, ok := msg.Payload.(map[string]interface{}); ok {
			if mID, _ := data["moduleId"].(string); mID != "" {
				targetModuleID = mID
			}
		}
		if !h.CanManageModule(client.AdminToken, targetModuleID) {
			client.Reject()
			return
		}
	}
	switch msg.Type {
	case "host:join":
		h.processHostJoinWithTeamMode(client, msg)
		return
	case "host:start_quiz":
		h.processHostStartQuiz(client, msg)
		return
	case "host:end_quiz":
		h.processHostEndQuiz(client, msg)
		return
	case "player:join":
		h.processPlayerJoinWithPersistence(client, msg)
		return
	case "simple:host_join":
		h.processSimpleHostJoin(client, msg)
		return
	case "simple:player_join":
		h.processSimplePlayerJoin(client, msg)
		return
	case "simple:projector_join":
		h.processSimpleProjectorJoin(client, msg)
		return
	case "simple:judge_join":
		h.processSimpleJudgeJoin(client, msg)
		return
	case "simple:audio":
		h.processSimpleAudio(client, msg)
		return
	}

	var prep preparedTeamRights
	if msg.Type == "player:signal" || msg.Type == "player:reconnect" {
		prep = h.prepareTeamRights(client)
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if session := h.sessions[client.ModuleID]; session != nil && session.State == "finishing" && strings.HasPrefix(msg.Type, "host:") {
		return
	}

	if msg.Type == "player:signal" || msg.Type == "player:reconnect" {
		applyPreparedTeamRightsLocked(h.sessions[client.ModuleID], client, prep)
	}

	switch msg.Type {
	case "projector:join":
		h.processProjectorJoin(client, msg)
	case "player:signal":
		h.processPlayerSignal(client, msg)
	case "player:batch_request":
		h.processPlayerBatchRequest(client, msg)
	case "player:reconnect":
		h.processPlayerReconnect(client, msg)
	case "host:next_question":
		h.processHostNextQuestion(client, msg)
	case "host:show_results":
		h.processHostShowResults(client, msg)
	case "host:show_leaderboard":
		h.processHostShowLeaderboard(client, msg)
	case "host:reset_quiz":
		h.processHostResetQuiz(client, msg)
	}
}

func (h *QuizHub) sendToClientLocked(client *Client, msg []byte) bool {
	if client == nil || client.send == nil {
		return false
	}
	if _, ok := h.clients[client]; !ok {
		return false
	}
	select {
	case client.send <- msg:
		return true
	default:
		close(client.send)
		delete(h.clients, client)
		return false
	}
}

func (h *QuizHub) sendToClient(client *Client, msg []byte) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[client]; !ok {
		return false
	}
	return h.sendToClientLocked(client, msg)
}

func (h *QuizHub) broadcastToSessionLocked(moduleID string, message interface{}) {
	jsonMsg, err := json.Marshal(message)
	if err != nil {
		return
	}
	session := h.sessions[moduleID]
	var signalsByTeam map[string]*models.PlayerSignal
	if m, ok := message.(ServerMessage); ok && m.Type == "state:update" && session != nil && session.TeamSourceModuleID != "" {
		signalsByTeam = currentQuestionTeamSignals(session)
	}

	for client := range h.clients {
		if client.ModuleID == moduleID {
			out := jsonMsg
			if !client.IsHost {
				out = publicSessionMessageWithSignals(message, jsonMsg, session, client, signalsByTeam)
			}
			select {
			case client.send <- out:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

func (h *QuizHub) broadcastToHostsAndProjectorsLocked(moduleID string, message interface{}) {
	jsonMsg, err := json.Marshal(message)
	if err != nil {
		return
	}

	for client := range h.clients {
		if client.ModuleID == moduleID && (client.IsHost || client.IsProjector) {
			out := jsonMsg
			if !client.IsHost {
				out = publicSessionMessage(message, jsonMsg, h.sessions[moduleID], client)
			}
			select {
			case client.send <- out:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

func publicSessionMessage(message interface{}, original []byte, session *models.QuizSession, client *Client) []byte {
	return publicSessionMessageWithSignals(message, original, session, client, nil)
}

func publicSessionMessageWithSignals(message interface{}, original []byte, session *models.QuizSession, client *Client, signalsByTeam map[string]*models.PlayerSignal) []byte {
	m, ok := message.(ServerMessage)
	if !ok {
		return original
	}
	if m.Type == "data:batch" {
		batch, ok := m.Payload.(models.QuestionBatch)
		if !ok || session == nil {
			return nil
		}
		return publicBatchMessage(batch, session.CurrentIndex, len(session.Questions), session.RunID)
	}
	if m.Type != "state:update" {
		return original
	}
	s, ok := m.Payload.(*models.QuizSession)
	if !ok {
		return original
	}
	players := s.Players
	rank := 0
	actorID := ""
	var teamCtx *TeamContext
	var teamAnswer *TeamAnswerView
	if !client.IsProjector {
		actorID = clientActorID(s, client)
		players = map[string]*models.Player{}
		if actorID != "" {
			if self := s.Players[actorID]; self != nil {
				players[actorID] = self
				rank = 1
				for id, other := range s.Players {
					if id != actorID && other != nil && other.Score > self.Score {
						rank++
					}
				}
			}
		}
		var teamSig *models.PlayerSignal
		if s.TeamSourceModuleID != "" && client != nil && client.teamRights != nil && client.teamRights.TeamID != "" {
			if signalsByTeam != nil {
				teamSig = signalsByTeam[client.teamRights.TeamID]
			} else {
				teamSig = teamSignalForQuestion(s, client.teamRights.TeamID, s.CurrentIndex)
			}
		}
		teamCtx = buildClientTeamContext(s, client, teamSig)
		if teamCtx != nil && teamCtx.TeamID != "" {
			teamAnswer = buildTeamAnswerView(teamSig)
		}
	}
	payload := map[string]any{
		"eventId": s.EventID, "moduleId": s.ModuleID, "state": s.State,
		"currentIndex": s.CurrentIndex, "totalQuestions": len(s.Questions),
		"players": players, "rank": rank,
		"answerCounts": s.AnswerCounts, "answeredCount": len(s.AnsweredPlayerIDs),
		"questionWindows": s.QuestionWindows, "startTime": s.StartTime,
		"autoAdvance": s.AutoAdvance,
		"paused":      s.Paused, "pausedRemainingMs": s.PausedRemainingMs,
		"teamSourceModuleId": s.TeamSourceModuleID,
		"teamRoleId":         s.TeamRoleID,
	}
	if !client.IsProjector {
		payload["actorId"] = actorID
		if teamCtx != nil {
			payload["teamContext"] = teamCtx
		}
		if teamAnswer != nil {
			payload["teamAnswer"] = teamAnswer
		}
	}
	b, err := json.Marshal(ServerMessage{Type: m.Type, Payload: payload})
	if err != nil {
		return nil
	}
	return b
}

func publicBatchMessage(batch models.QuestionBatch, currentIndex, totalQuestions int, runID string) []byte {
	questions := []map[string]any{}
	if currentIndex >= batch.StartIndex && currentIndex <= batch.EndIndex {
		localIndex := currentIndex - batch.StartIndex
		if localIndex < len(batch.Questions) {
			questions = append(questions, models.PublicQuizQuestion(batch.Questions[localIndex]))
		}
	}
	payload := map[string]any{
		"batchIndex": batch.BatchIndex, "totalBatches": batch.TotalBatches,
		"totalQuestions": totalQuestions,
		"startIndex":     currentIndex, "endIndex": currentIndex,
		"nextBatchAt": currentIndex, "questions": questions,
	}
	if runID != "" {
		payload["runId"] = runID
	}
	return mustMarshal(ServerMessage{Type: "data:batch", Payload: payload})
}

func revealQuestionPayload(q models.QuizQuestion, index int) map[string]any {
	return map[string]any{
		"questionIndex": index, "correctIndex": q.CorrectIndex,
		"correctIndices": q.CorrectIndices, "correctNumber": q.CorrectNumber,
		"correctValue": q.CorrectValue, "wrongPictureConfig": q.WrongPictureConfig,
	}
}

func (h *QuizHub) GetSession(moduleID string) *models.QuizSession {
	h.mu.RLock()
	defer h.mu.RUnlock()
	s := h.sessions[moduleID]
	if s == nil {
		return nil
	}
	return snapshotSession(s)
}

func snapshotSession(s *models.QuizSession) *models.QuizSession {
	copy := *s
	copy.Players = make(map[string]*models.Player, len(s.Players))
	for id, player := range s.Players {
		if player != nil {
			p := *player
			copy.Players[id] = &p
		} else {
			copy.Players[id] = nil
		}
	}
	copy.PlayerSignals = slices.Clone(s.PlayerSignals)
	for i := range copy.PlayerSignals {
		copy.PlayerSignals[i].AnswerIndices = slices.Clone(s.PlayerSignals[i].AnswerIndices)
		copy.PlayerSignals[i].Guesses = slices.Clone(s.PlayerSignals[i].Guesses)
	}
	copy.AnswerCounts = maps.Clone(s.AnswerCounts)
	copy.AnsweredPlayerIDs = maps.Clone(s.AnsweredPlayerIDs)
	copy.AnsweredTeamIDs = maps.Clone(s.AnsweredTeamIDs)
	copy.TeamAnswers = make([]models.TeamAnswerRecord, len(s.TeamAnswers))
	for i, rec := range s.TeamAnswers {
		recCopy := rec
		recCopy.RecipientIDs = slices.Clone(rec.RecipientIDs)
		copy.TeamAnswers[i] = recCopy
	}
	copy.QuestionWindows = slices.Clone(s.QuestionWindows)
	copy.Questions = cloneQuestions(s.Questions)
	copy.Batches = slices.Clone(s.Batches)
	for i := range copy.Batches {
		copy.Batches[i].Questions = cloneQuestions(s.Batches[i].Questions)
	}
	return &copy
}

func cloneQuestions(questions []models.QuizQuestion) []models.QuizQuestion {
	cloned := slices.Clone(questions)
	for i := range cloned {
		q := &cloned[i]
		q.Answers = slices.Clone(q.Answers)
		q.CorrectIndices = slices.Clone(q.CorrectIndices)
		q.ImageOptions = slices.Clone(q.ImageOptions)
		if q.ImageID != nil {
			imageID := *q.ImageID
			q.ImageID = &imageID
		}
		if q.WrongPictureConfig != nil {
			config := *q.WrongPictureConfig
			config.Targets = slices.Clone(config.Targets)
			q.WrongPictureConfig = &config
		}
	}
	return cloned
}

func (h *QuizHub) UpdateSession(moduleID string, updater func(*models.QuizSession)) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	session, ok := h.sessions[moduleID]
	if ok && session.State != "finishing" {
		updater(session)
		if timer := h.quizTimers[moduleID]; timer != nil && !h.timerCompatibleLocked(session, timer) {
			h.cancelQuizTransitionLocked(moduleID)
		}
		h.broadcastToSessionLocked(moduleID, ServerMessage{
			Type:    "state:update",
			Payload: session,
		})
		return true
	}
	return false
}

func (h *QuizHub) CreateSession(moduleID string, eventID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, exists := h.sessions[moduleID]; !exists {
		h.sessions[moduleID] = &models.QuizSession{
			EventID:       eventID,
			ModuleID:      moduleID,
			State:         "lobby",
			Players:       make(map[string]*models.Player),
			PlayerSignals: []models.PlayerSignal{},
			AnswerCounts:  make(map[int]int),
		}
	}
}

func (h *QuizHub) ResetSession(moduleID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.sessions[moduleID]; s != nil && s.State == "finishing" {
		return false
	}
	h.resetSessionLocked(moduleID)
	return true
}

func (h *QuizHub) resetSessionLocked(moduleID string) {
	h.cancelQuizTransitionLocked(moduleID)
	DebugLog("resetSessionLocked: Starting reset for module: %s", moduleID)

	session, exists := h.sessions[moduleID]
	if !exists {
		DebugLog("resetSessionLocked: No session found for module: %s", moduleID)
		return
	}

	DebugLog("resetSessionLocked: Session found, current state: %s, players: %d", session.State, len(session.Players))

	session.RunID = ""
	session.State = "lobby"
	session.CurrentIndex = 0
	session.Players = make(map[string]*models.Player)
	session.PlayerSignals = []models.PlayerSignal{}
	session.AnswerCounts = make(map[int]int)
	session.AnsweredPlayerIDs = make(map[string]struct{})
	session.AnsweredTeamIDs = make(map[string]struct{})
	session.TeamAnswers = nil
	session.Streaks = make(map[string]int)
	session.WrongPictureAspects = nil
	session.Questions = nil
	session.Batches = nil
	session.QuestionWindows = nil
	session.StartTime = 0
	session.AutoAdvance = false
	session.Paused = false
	session.PausedPhase = ""
	session.PausedRemainingMs = 0
	session.PausedAt = time.Time{}

	h.broadcastToSessionLocked(moduleID, ServerMessage{
		Type:    "cmd:state",
		Payload: map[string]interface{}{"state": session.State, "currentIndex": session.CurrentIndex, "runId": session.RunID, "reset": true},
	})
	h.broadcastToHostsAndProjectorsLocked(moduleID, ServerMessage{
		Type:    "state:update",
		Payload: session,
	})
	for client := range h.clients {
		if (client.ModuleID == moduleID && !client.IsHost && !client.IsProjector) ||
			(client.quizBinding != nil && client.quizBinding.moduleID == moduleID) {
			client.ModuleID = ""
			client.EventID = ""
			client.PlayerID = ""
			client.Nickname = ""
			client.quizBinding = nil
			client.teamRights = nil
			client.teamRightsResolved = false
			client.teamRightsErr = false
			client.teamRightsRevision = 0
		}
	}

	DebugLog("resetSessionLocked: Reset complete for module: %s, broadcast sent", moduleID)
}

// SetSessionTeamMode updates team mode on an existing session while it is
// still in lobby. Mid-game toggles are ignored so individual and team actors
// can never mix inside one run or corrupt persistence.
func (h *QuizHub) SetSessionTeamMode(moduleID string, cfg services.TeamModeConfig) {
	if h == nil || moduleID == "" {
		return
	}
	h.mu.Lock()
	s := h.sessions[moduleID]
	if s == nil || s.State != "lobby" {
		h.mu.Unlock()
		return
	}
	prevSource := s.TeamSourceModuleID
	s.TeamSourceModuleID = cfg.SourceModuleID
	s.TeamRoleID = cfg.RoleID
	enabled := cfg.Enabled()
	if !enabled && prevSource != "" {
		s.Players = make(map[string]*models.Player)
		for client := range h.clients {
			if client.ModuleID == moduleID && !client.IsHost && !client.IsProjector {
				client.teamRights = nil
				client.teamRightsResolved = false
				client.teamRightsErr = false
				client.teamRightsRevision = 0
				if client.PlayerID != "" {
					nick := client.Nickname
					if nick == "" {
						nick = client.PlayerID
					}
					s.Players[client.PlayerID] = &models.Player{
						ID:       client.PlayerID,
						Nickname: nick,
						Score:    0,
					}
				}
			}
		}
		h.broadcastToSessionLocked(moduleID, ServerMessage{
			Type:    "state:update",
			Payload: s,
		})
		h.mu.Unlock()
		return
	}
	if enabled {
		s.Players = make(map[string]*models.Player)
		for client := range h.clients {
			if client.ModuleID == moduleID && !client.IsHost && !client.IsProjector {
				client.teamRights = nil
				client.teamRightsResolved = false
				client.teamRightsErr = false
				client.teamRightsRevision = 0
			}
		}
	}
	h.mu.Unlock()
	if enabled {
		h.refreshSessionTeamsFromDB(moduleID, true)
	}
}

func (h *QuizHub) saveQuizResults(session *models.QuizSession) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// In team mode session.Players stores team actors (keyed by teamID).
	// Persist team + member scores exclusively via ScoreEntry rows below so
	// team IDs are never inserted as individual participants in quiz_run_players.
	persist := session
	if session.TeamSourceModuleID != "" {
		adjusted := *session
		adjusted.Players = make(map[string]*models.Player)
		persist = &adjusted
	} else if len(session.TeamAnswers) > 0 {
		adjusted := *session
		adjusted.Players = make(map[string]*models.Player, len(session.Players))
		for id, player := range session.Players {
			if player == nil {
				adjusted.Players[id] = nil
				continue
			}
			p := *player
			adjusted.Players[id] = &p
		}
		for _, rec := range session.TeamAnswers {
			if p := adjusted.Players[rec.ResponderID]; p != nil {
				p.Score -= rec.Points
				if p.Score < 0 {
					p.Score = 0
				}
			}
		}
		persist = &adjusted
	}
	if err := h.quizResults.SaveQuiz(ctx, persist); err != nil {
		return err
	}
	if len(session.TeamAnswers) == 0 || h.db == nil {
		return nil
	}
	eventID := session.EventID
	if eventID == "" {
		event, err := h.db.GetEventByModule(ctx, session.ModuleID)
		if err != nil || event == nil {
			return err
		}
		eventID = event.ID
	}
	now := time.Now()
	for _, rec := range session.TeamAnswers {
		if rec.Points == 0 {
			continue
		}
		baseID := fmt.Sprintf("quizteam:%s:%d:%s", session.RunID, rec.QuestionIndex, rec.TeamID)
		reason := fmt.Sprintf("Командный ответ, вопрос %d", rec.QuestionIndex+1)
		for _, entry := range services.TeamAnswerEntries(eventID, session.ModuleID, baseID, rec.TeamID, rec.Points, rec.RecipientIDs, reason, now) {
			e := entry
			if err := h.db.SaveScore(ctx, &e, true); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *QuizHub) saveTeamResults(eventID, moduleID, moduleName string) (*models.TeamResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return h.quizResults.SaveTeams(ctx, eventID, moduleID, moduleName)
}

func mustMarshal(v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		log.Println("Error marshalling message:", err)
		return nil
	}
	return b
}

func (h *QuizHub) BroadcastScreenState(eventID string, state interface{}) {
	jsonMsg, err := json.Marshal(ServerMessage{
		Type:    "screen:state_update",
		Payload: state,
	})
	if err != nil {
		log.Println("Error marshalling broadcast message:", err)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for client := range h.clients {
		if client.IsProjector && client.EventID == eventID {
			select {
			case client.send <- jsonMsg:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

func (h *QuizHub) BroadcastToEvent(eventID string, message interface{}) {
	jsonMsg, err := json.Marshal(message)
	if err != nil {
		log.Println("Error marshalling broadcast message:", err)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if client.EventID == eventID {
			select {
			case client.send <- jsonMsg:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

// BroadcastToSessionOrEvent delivers a single marshaled message to every client
// matching either moduleID or eventID without double-delivering to clients that
// match both.
func (h *QuizHub) BroadcastToSessionOrEvent(moduleID, eventID string, message interface{}) {
	jsonMsg, err := json.Marshal(message)
	if err != nil {
		log.Println("Error marshalling broadcast message:", err)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if (moduleID != "" && client.ModuleID == moduleID) || (eventID != "" && client.EventID == eventID) {
			select {
			case client.send <- jsonMsg:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

// SendToEventPlayer delivers a message strictly to non-host, non-projector
// player clients belonging to (eventID, participantID), including players
// currently connected to a SimpleQuiz session linked to participantID.
func (h *QuizHub) SendToEventPlayer(eventID, participantID string, message interface{}) {
	if eventID == "" || participantID == "" {
		return
	}
	jsonMsg, err := json.Marshal(message)
	if err != nil {
		log.Println("Error marshalling player message:", err)
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if client.IsHost || client.IsProjector {
			continue
		}
		matched := client.EventID == eventID && client.PlayerID == participantID
		if !matched && client.ModuleID != "" && client.PlayerID != "" {
			if sq := h.simpleQuizSessions[client.ModuleID]; sq != nil && sq.EventID == eventID {
				if p := sq.Players[client.PlayerID]; p != nil && p.ParticipantID == participantID {
					matched = true
				}
			}
		}
		if matched {
			select {
			case client.send <- jsonMsg:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

// MigrateSessionPlayer updates live in-memory quiz and SimpleQuiz sessions when
// a duplicate participant device (fromID) is relinked to an existing entity (toID),
// preventing ghost leaderboard rows and preserving live scores and streaks.
func (h *QuizHub) MigrateSessionPlayer(eventID, fromID, toID, toName string) {
	if eventID == "" || fromID == "" || toID == "" || fromID == toID {
		return
	}
	var sqModules []string
	h.mu.Lock()
	for _, session := range h.sessions {
		if session == nil || session.EventID != eventID {
			continue
		}
		if fromPlayer, ok := session.Players[fromID]; ok && fromPlayer != nil {
			if existing, exists := session.Players[toID]; exists && existing != nil {
				if fromPlayer.Score > existing.Score {
					existing.Score = fromPlayer.Score
				}
				if strings.TrimSpace(toName) != "" {
					existing.Nickname = toName
				}
			} else {
				fromPlayer.ID = toID
				if strings.TrimSpace(toName) != "" {
					fromPlayer.Nickname = toName
				}
				session.Players[toID] = fromPlayer
			}
			delete(session.Players, fromID)
		}
		if session.Streaks != nil {
			if fromStreak, ok := session.Streaks[fromID]; ok {
				if fromStreak > session.Streaks[toID] {
					session.Streaks[toID] = fromStreak
				}
				delete(session.Streaks, fromID)
			}
		}
		for i := range session.PlayerSignals {
			if session.PlayerSignals[i].PlayerID == fromID {
				session.PlayerSignals[i].PlayerID = toID
			}
		}
	}
	for client := range h.clients {
		if !client.IsHost && !client.IsProjector && client.EventID == eventID && client.PlayerID == fromID {
			client.PlayerID = toID
			if strings.TrimSpace(toName) != "" {
				client.Nickname = toName
			}
			if client.quizBinding != nil && client.quizBinding.eventID == eventID && client.quizBinding.playerID == fromID {
				client.quizBinding.playerID = toID
			}
		}
	}
	for modID, sq := range h.simpleQuizSessions {
		if sq != nil && sq.EventID == eventID {
			sqModules = append(sqModules, modID)
		}
	}
	h.mu.Unlock()

	for _, modID := range sqModules {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		lock := h.simpleLock(modID)
		lock.Lock()
		_, _ = h.tryUpdateSimpleLocked(ctx, modID, func(s *models.SimpleQuizSession) error {
			changed := false
			for _, p := range s.Players {
				if p != nil && p.ParticipantID == fromID {
					p.ParticipantID = toID
					changed = true
				}
			}
			if !changed {
				return errNoSimpleChange
			}
			return nil
		})
		lock.Unlock()
		cancel()
	}
}
