package hub

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/user/go-expo-sample/backend/postgres"
	"hash/fnv"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

type simpleQuizUndoEntry struct {
	AnswerID       string    `json:"answerId"`
	Prev           string    `json:"prev"`
	PrevBy         string    `json:"prevBy"`
	PrevAt         time.Time `json:"prevAt"`
	PrevMutationID string    `json:"prevMutationId"`
	MutationID     string    `json:"mutationId"`
	NewVerdict     string    `json:"newVerdict"`
	At             time.Time `json:"at"`
	By             string    `json:"by"`
}

func GenerateJudgeToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func (h *QuizHub) simpleLock(moduleID string) *sync.Mutex {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(moduleID))
	return &h.simpleQuizLocks[hash.Sum32()%uint32(len(h.simpleQuizLocks))]
}
func copySimple(s *models.SimpleQuizSession) (*models.SimpleQuizSession, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var out models.SimpleQuizSession
	if err = json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (h *QuizHub) readSimpleLocked(ctx context.Context, moduleID string) (*models.SimpleQuizSession, error) {
	h.mu.RLock()
	s := h.simpleQuizSessions[moduleID]
	h.mu.RUnlock()
	if s != nil {
		return s, nil
	}
	if h.db == nil {
		return nil, postgres.ErrNotFound
	}
	restored, err := h.db.ReadSimpleQuiz(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	restored, err = h.db.PauseRestoredSimpleQuiz(ctx, restored)
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	h.simpleQuizSessions[moduleID] = restored
	h.mu.Unlock()
	return restored, nil
}
func (h *QuizHub) GetSimpleQuiz(moduleID string) *models.SimpleQuizSession {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := h.simpleLock(moduleID)
	lock.Lock()
	defer lock.Unlock()
	s, err := h.readSimpleLocked(ctx, moduleID)
	if err != nil {
		return nil
	}
	out, err := copySimple(s)
	if err != nil {
		return nil
	}
	return out
}

func (h *QuizHub) TrySetSimpleQuiz(s *models.SimpleQuizSession) error {
	return h.trySetSimpleQuiz(s, false)
}

func (h *QuizHub) TryCreateSimpleQuiz(s *models.SimpleQuizSession) error {
	return h.trySetSimpleQuiz(s, true)
}

func (h *QuizHub) trySetSimpleQuiz(s *models.SimpleQuizSession, requireAbsent bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := h.simpleLock(s.ModuleID)
	lock.Lock()
	if requireAbsent {
		if _, existingErr := h.readSimpleLocked(ctx, s.ModuleID); existingErr == nil {
			lock.Unlock()
			return postgres.ErrConflict
		} else if !errors.Is(existingErr, postgres.ErrNotFound) {
			lock.Unlock()
			return existingErr
		}
	}
	next, err := copySimple(s)
	if err == nil && h.db != nil {
		err = h.db.SaveSimpleQuiz(ctx, nil, next)
	}
	if err == nil {
		h.mu.Lock()
		h.simpleQuizSessions[s.ModuleID] = next
		delete(h.simpleQuizUndo, s.ModuleID)
		h.mu.Unlock()
		h.reconcileSimpleQuizTimer(next)
	}
	lock.Unlock()
	if err == nil {
		h.BroadcastSimpleQuiz(s.ModuleID)
	}
	return err
}
func (h *QuizHub) SetSimpleQuiz(s *models.SimpleQuizSession) { _ = h.TrySetSimpleQuiz(s) }
func (h *QuizHub) tryUpdateSimpleLocked(ctx context.Context, moduleID string, fn func(*models.SimpleQuizSession) error) (*models.SimpleQuizSession, error) {
	old, err := h.readSimpleLocked(ctx, moduleID)
	if err != nil {
		return nil, err
	}
	next, err := copySimple(old)
	if err != nil {
		return nil, err
	}
	if err = fn(next); err != nil {
		return nil, err
	}
	next.UpdatedAt = time.Now().UTC()
	if h.db != nil {
		if err = h.db.SaveSimpleQuiz(ctx, old, next); err != nil {
			return nil, err
		}
	}
	h.mu.Lock()
	h.simpleQuizSessions[moduleID] = next
	h.mu.Unlock()
	h.reconcileSimpleQuizTimer(next)
	return copySimple(next)
}

func (h *QuizHub) TryUpdateSimpleQuizExpected(moduleID string, expected *models.SimpleQuizSession, fn func(*models.SimpleQuizSession)) (*models.SimpleQuizSession, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := h.simpleLock(moduleID)
	lock.Lock()
	next, err := h.tryUpdateSimpleLocked(ctx, moduleID, func(current *models.SimpleQuizSession) error {
		if expected == nil || !current.CreatedAt.Equal(expected.CreatedAt) || !current.UpdatedAt.Equal(expected.UpdatedAt) {
			return postgres.ErrConflict
		}
		fn(current)
		return nil
	})
	lock.Unlock()
	if err == nil {
		h.BroadcastSimpleQuiz(moduleID)
	}
	return next, err
}

func (h *QuizHub) TryUpdateSimpleQuiz(moduleID string, fn func(*models.SimpleQuizSession)) (*models.SimpleQuizSession, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := h.simpleLock(moduleID)
	lock.Lock()
	next, err := h.tryUpdateSimpleLocked(ctx, moduleID, func(s *models.SimpleQuizSession) error { fn(s); return nil })
	lock.Unlock()
	if err == nil {
		h.BroadcastSimpleQuiz(moduleID)
	}
	return next, err
}
func (h *QuizHub) UpdateSimpleQuiz(moduleID string, fn func(*models.SimpleQuizSession)) *models.SimpleQuizSession {
	s, _ := h.TryUpdateSimpleQuiz(moduleID, fn)
	return s
}

func (h *QuizHub) BroadcastSimpleQuiz(moduleID string) {
	s := h.GetSimpleQuiz(moduleID)
	if s == nil {
		return
	}
	h.BroadcastToSession(moduleID, ServerMessage{
		Type:    "simple:state",
		Payload: simpleStatePayload(s),
	})
}

// BroadcastSimpleQuizToControl sends a state notification only to non-player
// clients (host, judge, projector) so background grading updates never trigger
// HTTP refetch storms across 100+ mobile players.
func (h *QuizHub) BroadcastSimpleQuizToControl(moduleID string) {
	s := h.GetSimpleQuiz(moduleID)
	if s == nil {
		return
	}
	jsonMsg, err := json.Marshal(ServerMessage{
		Type:    "simple:state",
		Payload: simpleStatePayload(s),
	})
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if client.ModuleID == moduleID && client.PlayerID == "" {
			select {
			case client.send <- jsonMsg:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

func EffectiveSimpleQuizTimeLimit(s *models.SimpleQuizSession, q models.SimpleQuizQuestionSnapshot) int64 {
	if q.TimeLimit > 0 {
		return int64(q.TimeLimit)
	}
	if s != nil && s.AutoAdvance {
		return AutoAdvanceDefaultQuestionSeconds
	}
	return 0
}

func (h *QuizHub) reconcileSimpleQuizTimer(s *models.SimpleQuizSession) {
	moduleID := s.ModuleID
	h.mu.Lock()
	defer h.mu.Unlock()
	if t, ok := h.simpleQuizTimers[moduleID]; ok && t != nil {
		t.Stop()
	}
	delete(h.simpleQuizTimers, moduleID)
	h.simpleQuizTimerGeneration[moduleID]++
	generation := h.simpleQuizTimerGeneration[moduleID]
	canSchedule := s.DeadlineUnix > 0 && (s.Status == models.SimpleQuizStateQuestionOpen ||
		(s.Status == models.SimpleQuizStateAnswersLocked && s.AutoAdvance))
	if h.closed || !canSchedule {
		return
	}
	status, created, opened, index, deadline := s.Status, s.CreatedAt, s.QuestionOpenedAt, s.CurrentIndex, s.DeadlineUnix
	delay := time.Until(time.Unix(deadline, 0))
	if delay < 0 {
		delay = 0
	}
	h.simpleQuizTimers[moduleID] = time.AfterFunc(delay, func() {
		h.autoLockSimpleQuiz(moduleID, generation, status, created, opened, index, deadline)
	})
}

func (h *QuizHub) cancelSimpleQuizTimer(moduleID string) {
	h.mu.Lock()
	h.simpleQuizTimerGeneration[moduleID]++
	if t, ok := h.simpleQuizTimers[moduleID]; ok && t != nil {
		t.Stop()
		delete(h.simpleQuizTimers, moduleID)
	}
	h.mu.Unlock()
}

// LockSimpleQuizQuestion transitions a question_open session to answers_locked.
// In auto-advance mode, it also reveals the answer (when allowed and non-empty)
// and sets the short reveal pause deadline so the session advances automatically.
func LockSimpleQuizQuestion(s *models.SimpleQuizSession, now time.Time) {
	s.Status = models.SimpleQuizStateAnswersLocked
	if s.AutoAdvance {
		if s.AllowReveal && s.CurrentIndex >= 0 && s.CurrentIndex < len(s.Questions) {
			if strings.TrimSpace(s.Questions[s.CurrentIndex].CorrectAnswerText) != "" {
				if s.Revealed == nil {
					s.Revealed = make(map[int]bool)
				}
				s.Revealed[s.CurrentIndex] = true
			}
		}
		s.DeadlineUnix = now.Add(time.Duration(AutoAdvanceRevealSeconds) * time.Second).Unix()
	} else {
		s.DeadlineUnix = 0
	}
}

func (h *QuizHub) autoLockSimpleQuiz(moduleID string, generation uint64, expectedStatus string, created, opened time.Time, index int, deadline int64) {
	lock := h.simpleLock(moduleID)
	lock.Lock()
	h.mu.RLock()
	closed := h.closed || h.simpleQuizTimerGeneration[moduleID] != generation
	h.mu.RUnlock()
	if closed {
		lock.Unlock()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := h.tryUpdateSimpleLocked(ctx, moduleID, func(s *models.SimpleQuizSession) error {
		if s.Status != expectedStatus || !s.CreatedAt.Equal(created) || !s.QuestionOpenedAt.Equal(opened) || s.CurrentIndex != index || s.DeadlineUnix != deadline {
			return errNoSimpleChange
		}
		if expectedStatus == models.SimpleQuizStateQuestionOpen {
			LockSimpleQuizQuestion(s, time.Now())
			return nil
		}
		if expectedStatus == models.SimpleQuizStateAnswersLocked && s.AutoAdvance {
			if s.CurrentIndex+1 < len(s.Questions) {
				s.CurrentIndex++
				s.Status = models.SimpleQuizStateQuestionOpen
				now := time.Now()
				s.QuestionOpenedAt = now
				limit := EffectiveSimpleQuizTimeLimit(s, s.Questions[s.CurrentIndex])
				if limit > 0 {
					s.DeadlineUnix = now.Add(time.Duration(limit) * time.Second).Unix()
				} else {
					s.DeadlineUnix = 0
				}
			} else {
				s.Status = models.SimpleQuizStateWaitingGrading
				s.DeadlineUnix = 0
			}
			return nil
		}
		return errNoSimpleChange
	})
	lock.Unlock()
	if err == nil {
		h.BroadcastSimpleQuiz(moduleID)
		return
	}
	if !errors.Is(err, postgres.ErrNotFound) && !errors.Is(err, errNoSimpleChange) {
		slog.Error("simple quiz auto-timer failed", "module", moduleID, "status", expectedStatus, "error", err)
		time.AfterFunc(time.Second, func() {
			h.autoLockSimpleQuiz(moduleID, generation, expectedStatus, created, opened, index, deadline)
		})
	}
}

func hasValidAudioClips(clips []models.AudioClip) bool {
	for _, c := range clips {
		if strings.TrimSpace(c.MediaID) != "" {
			return true
		}
	}
	return false
}

type SimpleQuizTemplateSettings struct {
	Questions         []models.SimpleQuizQuestionSnapshot
	AllowAnswerReveal bool
	JudgeToken        string
	Title             string
	AudioOutput       string
	AutoPlayAudio     bool
	AutoAdvance       bool
	AIJudgeEnabled    bool
	AIJudgeMode       string
}

func (h *QuizHub) SimpleQuizTemplateConfig(ctx context.Context, moduleID string) (SimpleQuizTemplateSettings, error) {
	if h.eventByModule == nil {
		return SimpleQuizTemplateSettings{}, errSimpleNoLookup()
	}
	event, err := h.eventByModule(ctx, moduleID)
	if err != nil || event == nil {
		return SimpleQuizTemplateSettings{}, err
	}
	for _, mod := range event.Modules {
		if mod.ID != moduleID {
			continue
		}
		data, err := json.Marshal(mod.Data)
		if err != nil {
			return SimpleQuizTemplateSettings{}, err
		}
		var qd models.QuizModuleData
		if err := json.Unmarshal(data, &qd); err != nil {
			return SimpleQuizTemplateSettings{}, err
		}
		snaps := make([]models.SimpleQuizQuestionSnapshot, 0, len(qd.Questions))
		for _, q := range qd.Questions {
			if q.Type != "" && q.Type != models.QuestionTypeSimpleText {
				continue
			}
			if q.Text == "" && (q.ImageID == nil || *q.ImageID == "") && !hasValidAudioClips(q.AudioClips) {
				continue
			}
			snaps = append(snaps, models.SnapshotSimpleQuizQuestion(q))
		}
		audioOutput := qd.AudioOutput
		switch audioOutput {
		case "projector", "admin", "both":
		default:
			audioOutput = "projector"
		}
		return SimpleQuizTemplateSettings{
			Questions:         snaps,
			AllowAnswerReveal: qd.AllowAnswerReveal,
			JudgeToken:        qd.JudgeToken,
			Title:             mod.Name,
			AudioOutput:       audioOutput,
			AutoPlayAudio:     qd.AutoPlayAudio,
			AutoAdvance:       qd.AutoAdvance,
			AIJudgeEnabled:    qd.AIJudgeEnabled,
			AIJudgeMode:       models.NormalizeSimpleQuizAIJudgeMode(qd.AIJudgeMode),
		}, nil
	}
	return SimpleQuizTemplateSettings{}, errSimpleNotFound()
}

func (h *QuizHub) SimpleQuizTemplate(ctx context.Context, moduleID string) ([]models.SimpleQuizQuestionSnapshot, bool, string, string, string, bool, bool, error) {
	cfg, err := h.SimpleQuizTemplateConfig(ctx, moduleID)
	if err != nil {
		return nil, false, "", "", "", false, false, err
	}
	return cfg.Questions, cfg.AllowAnswerReveal, cfg.JudgeToken, cfg.Title, cfg.AudioOutput, cfg.AutoPlayAudio, cfg.AutoAdvance, nil
}

type simpleErr string

func (e simpleErr) Error() string { return string(e) }

func errSimpleNoLookup() error { return simpleErr("event lookup unavailable") }
func errSimpleNotFound() error { return simpleErr("module not found in event") }

func (h *QuizHub) ValidateSimpleJudgeToken(ctx context.Context, moduleID, token string) bool {
	if token == "" || h.eventByModule == nil {
		return false
	}
	event, err := h.eventByModule(ctx, moduleID)
	if err != nil || event == nil {
		return false
	}
	for _, mod := range event.Modules {
		if mod.ID != moduleID {
			continue
		}
		data, _ := json.Marshal(mod.Data)
		var qd models.QuizModuleData
		_ = json.Unmarshal(data, &qd)
		if qd.JudgeToken == "" {
			return false
		}
		return subtle.ConstantTimeCompare([]byte(qd.JudgeToken), []byte(token)) == 1
	}
	return false
}

func (h *QuizHub) EnsureSimpleJudgeToken(ctx context.Context, eventID, moduleID string) string {
	if h.eventByModule == nil || h.db == nil {
		return ""
	}
	event, err := h.eventByModule(ctx, moduleID)
	if err != nil || event == nil {
		return ""
	}
	for _, mod := range event.Modules {
		if mod.ID != moduleID {
			continue
		}
		data, _ := json.Marshal(mod.Data)
		var qd models.QuizModuleData
		_ = json.Unmarshal(data, &qd)
		if qd.JudgeToken != "" {
			return qd.JudgeToken
		}
		token := GenerateJudgeToken()
		if token == "" {
			return ""
		}
		token, err = h.db.EnsureJudgeToken(ctx, eventID, moduleID, token)
		if err != nil {
			return ""
		}
		return token
	}
	return ""
}

func (h *QuizHub) simpleJoinModule(moduleID string) bool {
	if h.db == nil {
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	event, err := h.db.GetEventByModule(ctx, moduleID)
	if err != nil {
		return false
	}
	for _, module := range event.Modules {
		if module.ID == moduleID {
			return module.Type == models.ModuleTypeSimpleQuiz
		}
	}
	return false
}

func (h *QuizHub) processSimpleHostJoin(client *Client, msg ClientMessage) {
	data, _ := msg.Payload.(map[string]interface{})
	moduleID, _ := data["moduleId"].(string)
	if moduleID == "" || !h.simpleJoinModule(moduleID) {
		return
	}
	h.mu.Lock()
	client.ModuleID = moduleID
	client.IsHost = true
	client.IsProjector = false
	client.PlayerID = ""
	h.mu.Unlock()
	s := h.GetSimpleQuiz(moduleID)
	if s == nil {
		return
	}
	h.sendToClient(client, mustMarshal(ServerMessage{Type: "simple:state", Payload: simpleStatePayload(s)}))
}

func (h *QuizHub) processSimplePlayerJoin(client *Client, msg ClientMessage) {
	data, _ := msg.Payload.(map[string]interface{})
	moduleID, _ := data["moduleId"].(string)
	playerID, _ := data["playerId"].(string)
	secret, _ := data["secret"].(string)
	if moduleID == "" || !h.simpleJoinModule(moduleID) {
		return
	}
	s := h.GetSimpleQuiz(moduleID)
	if s == nil || secret == "" || s.Players[playerID] == nil || subtle.ConstantTimeCompare([]byte(s.Players[playerID].Secret), []byte(secret)) != 1 {
		return
	}
	h.mu.Lock()
	client.ModuleID = moduleID
	client.IsHost = false
	client.IsProjector = false
	client.PlayerID = playerID
	h.mu.Unlock()
	h.sendToClient(client, mustMarshal(ServerMessage{Type: "simple:state", Payload: simpleStatePayload(s)}))
}

func (h *QuizHub) processSimpleProjectorJoin(client *Client, msg ClientMessage) {
	data, _ := msg.Payload.(map[string]interface{})
	moduleID, _ := data["moduleId"].(string)
	if moduleID == "" || !h.simpleJoinModule(moduleID) {
		return
	}
	h.mu.Lock()
	client.ModuleID = moduleID
	client.IsProjector = true
	client.IsHost = false
	client.PlayerID = ""
	h.mu.Unlock()
	s := h.GetSimpleQuiz(moduleID)
	if s == nil {
		return
	}
	h.sendToClient(client, mustMarshal(ServerMessage{Type: "simple:state", Payload: simpleStatePayload(s)}))
}

func (h *QuizHub) processSimpleJudgeJoin(client *Client, msg ClientMessage) {
	data, _ := msg.Payload.(map[string]interface{})
	moduleID, _ := data["moduleId"].(string)
	token, _ := data["judgeToken"].(string)
	if moduleID == "" || token == "" || !h.simpleJoinModule(moduleID) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if !h.ValidateSimpleJudgeToken(ctx, moduleID, token) {
		return
	}
	h.mu.Lock()
	client.ModuleID = moduleID
	client.IsHost = false
	client.IsProjector = false
	client.PlayerID = ""
	h.mu.Unlock()
	s := h.GetSimpleQuiz(moduleID)
	if s == nil {
		return
	}
	h.sendToClient(client, mustMarshal(ServerMessage{Type: "simple:state", Payload: simpleStatePayload(s)}))
}

func (h *QuizHub) broadcastSimpleToDisplays(moduleID string, exclude *Client, message ServerMessage) {
	jsonMsg, err := json.Marshal(message)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if client == exclude {
			continue
		}
		if client.ModuleID == moduleID && (client.IsHost || client.IsProjector) {
			select {
			case client.send <- jsonMsg:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

func (h *QuizHub) processSimpleAudio(client *Client, msg ClientMessage) {
	if !client.IsHost {
		return
	}
	data, ok := msg.Payload.(map[string]interface{})
	if !ok {
		return
	}
	moduleID, _ := data["moduleId"].(string)
	if moduleID == "" {
		moduleID = client.ModuleID
	}
	if moduleID == "" || (client.ModuleID != "" && client.ModuleID != moduleID) || !h.simpleJoinModule(moduleID) {
		return
	}
	action, _ := data["action"].(string)
	switch action {
	case "play", "play_all", "pause", "stop":
	default:
		return
	}
	qIdx := 0
	if v, ok := data["questionIndex"].(float64); ok && v >= 0 {
		qIdx = int(v)
	}
	clipIdx := 0
	if v, ok := data["clipIndex"].(float64); ok && v >= 0 {
		clipIdx = int(v)
	}
	h.broadcastSimpleToDisplays(moduleID, client, ServerMessage{
		Type: "simple:audio",
		Payload: map[string]interface{}{
			"moduleId":      moduleID,
			"action":        action,
			"questionIndex": qIdx,
			"clipIndex":     clipIdx,
			"sentAt":        time.Now().UnixMilli(),
		},
	})
}

func simpleStatePayload(s *models.SimpleQuizSession) map[string]interface{} {
	answered := 0
	for _, a := range s.Answers {
		if a.QuestionIndex == s.CurrentIndex {
			answered++
		}
	}
	return map[string]interface{}{
		"status":           s.Status,
		"currentIndex":     s.CurrentIndex,
		"total":            len(s.Questions),
		"players":          len(s.Players),
		"answeredCount":    answered,
		"progress":         s.ProgressFor(s.CurrentIndex),
		"revealed":         s.Revealed,
		"deadlineUnix":     s.DeadlineUnix,
		"autoAdvance":      s.AutoAdvance,
		"publishedVersion": s.PublishedVer,
		"updatedAt":        s.UpdatedAt,
	}
}
