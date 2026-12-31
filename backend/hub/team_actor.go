package hub

import (
	"context"
	"errors"
	"time"

	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/services"
)

const teamsActivityCacheTTL = time.Second

type teamsActivityCacheEntry struct {
	activity *models.TeamsActivity
	cachedAt time.Time
}

// preparedTeamRights carries the result of an out-of-lock DB/cache lookup so
// Client fields are only ever mutated under QuizHub.mu.
type preparedTeamRights struct {
	applied        bool
	sourceModuleID string
	roleID         string
	rights         *services.TeamAnswerRights
	resolved       bool
	hadErr         bool
	revision       int64
}

// TeamContext is the per-device projection pushed by the Team-as-Actor layer
// in QuizHub. Every connected phone receives its team membership, responder
// authority, and team answer status so the UI can enable answering only for
// the active responder while keeping view/zoom unlocked for teammates.
type TeamContext struct {
	Enabled        bool   `json:"enabled"`
	SourceModuleID string `json:"sourceModuleId,omitempty"`
	RoleID         string `json:"roleId,omitempty"`
	InTeam         bool   `json:"inTeam"`
	TeamID         string `json:"teamId,omitempty"`
	TeamName       string `json:"teamName,omitempty"`
	TeamColor      string `json:"teamColor,omitempty"`
	CanAnswer      bool   `json:"canAnswer"`
	ResponderName  string `json:"responderName,omitempty"`
	RoleFree       bool   `json:"roleFree"`
	TeamAnswered   bool   `json:"teamAnswered"`
	RightsError    bool   `json:"rightsError,omitempty"`
}

// TeamAnswerView exposes the team's submitted answer for the current question
// to all devices belonging to that team (e.g., to render team guesses and
// earned points on results screens).
type TeamAnswerView struct {
	QuestionIndex int                  `json:"questionIndex"`
	ScoreEarned   int                  `json:"scoreEarned"`
	Status        string               `json:"status"`
	AnswerIndex   int                  `json:"answerIndex"`
	AnswerIndices []int                `json:"answerIndices,omitempty"`
	AnswerValue   float64              `json:"answerValue,omitempty"`
	Guesses       []models.PlayerGuess `json:"guesses,omitempty"`
}

func teamsCacheKey(eventID, sourceModuleID string) string {
	return eventID + "|" + sourceModuleID
}

func (h *QuizHub) cacheTeamsActivity(a *models.TeamsActivity) {
	if h == nil || a == nil || a.EventID == "" || a.ModuleID == "" {
		return
	}
	h.teamsCacheMu.Lock()
	if h.teamsActivityCache == nil {
		h.teamsActivityCache = make(map[string]teamsActivityCacheEntry)
	}
	h.teamsActivityCache[teamsCacheKey(a.EventID, a.ModuleID)] = teamsActivityCacheEntry{
		activity: a,
		cachedAt: time.Now(),
	}
	h.teamsCacheMu.Unlock()
}

func (h *QuizHub) cachedTeamsActivity(eventID, sourceModuleID string) (*models.TeamsActivity, bool) {
	if h == nil || eventID == "" || sourceModuleID == "" {
		return nil, false
	}
	h.teamsCacheMu.Lock()
	defer h.teamsCacheMu.Unlock()
	if h.teamsActivityCache == nil {
		return nil, false
	}
	entry, ok := h.teamsActivityCache[teamsCacheKey(eventID, sourceModuleID)]
	if !ok || entry.activity == nil || time.Since(entry.cachedAt) > teamsActivityCacheTTL {
		return nil, false
	}
	return entry.activity, true
}

// clientActorID maps a physical device client to the game actor ID used inside
// QuizSession (teamID in team mode, participant PlayerID in individual mode).
// In team mode, an unassigned observer returns "".
func clientActorID(session *models.QuizSession, client *Client) string {
	if client == nil {
		return ""
	}
	if session != nil && session.TeamSourceModuleID != "" {
		if client.teamRights != nil && client.teamRights.TeamID != "" {
			return client.teamRights.TeamID
		}
		return ""
	}
	return client.PlayerID
}

// ensureTeamActorLocked guarantees that session.Players contains a single
// actor entry representing the team, keeping its displayed name in sync.
// Returns true if the session players map was created or modified.
func ensureTeamActorLocked(session *models.QuizSession, rights *services.TeamAnswerRights) (*models.Player, bool) {
	if session == nil || rights == nil || rights.TeamID == "" {
		return nil, false
	}
	if session.Players == nil {
		session.Players = make(map[string]*models.Player)
	}
	if existing := session.Players[rights.TeamID]; existing != nil {
		changed := false
		if session.State != "finishing" && session.State != "finished" && rights.TeamName != "" && existing.Nickname != rights.TeamName {
			existing.Nickname = rights.TeamName
			changed = true
		}
		return existing, changed
	}
	if session.State == "finishing" || session.State == "finished" {
		return nil, false
	}
	joinedAt := 0
	if session.State != "lobby" && session.CurrentIndex > 0 {
		joinedAt = session.CurrentIndex
	}
	name := rights.TeamName
	if name == "" {
		name = rights.TeamID
	}
	actor := &models.Player{
		ID:                  rights.TeamID,
		Nickname:            name,
		Score:               0,
		JoinedQuestionIndex: joinedAt,
	}
	session.Players[rights.TeamID] = actor
	return actor, true
}

func teamSignalForQuestion(session *models.QuizSession, teamID string, questionIndex int) *models.PlayerSignal {
	if session == nil || teamID == "" || questionIndex < 0 {
		return nil
	}
	for i := len(session.PlayerSignals) - 1; i >= 0; i-- {
		sig := &session.PlayerSignals[i]
		if sig.PlayerID == teamID && sig.QuestionIndex == questionIndex && sig.Status != "missed" {
			return sig
		}
	}
	return nil
}

func currentQuestionTeamSignals(session *models.QuizSession) map[string]*models.PlayerSignal {
	if session == nil || session.CurrentIndex < 0 || len(session.PlayerSignals) == 0 {
		return nil
	}
	out := make(map[string]*models.PlayerSignal)
	for i := range session.PlayerSignals {
		sig := &session.PlayerSignals[i]
		if sig.QuestionIndex == session.CurrentIndex && sig.Status != "missed" && sig.PlayerID != "" {
			out[sig.PlayerID] = sig
		}
	}
	return out
}

func buildClientTeamContext(session *models.QuizSession, client *Client, teamSig *models.PlayerSignal) *TeamContext {
	if session == nil || session.TeamSourceModuleID == "" {
		return nil
	}
	ctx := &TeamContext{
		Enabled:        true,
		SourceModuleID: session.TeamSourceModuleID,
		RoleID:         session.TeamRoleID,
		RightsError:    client != nil && client.teamRightsErr,
	}
	if client != nil && client.teamRights != nil && client.teamRights.TeamID != "" {
		ctx.InTeam = true
		ctx.TeamID = client.teamRights.TeamID
		ctx.TeamName = client.teamRights.TeamName
		ctx.TeamColor = client.teamRights.TeamColor
		ctx.CanAnswer = client.teamRights.IsResponder && !client.teamRightsErr
		ctx.ResponderName = client.teamRights.ResponderName
		ctx.RoleFree = client.teamRights.ResponderID == ""
		ctx.TeamAnswered = teamSig != nil
	}
	return ctx
}

func buildTeamAnswerView(sig *models.PlayerSignal) *TeamAnswerView {
	if sig == nil {
		return nil
	}
	return &TeamAnswerView{
		QuestionIndex: sig.QuestionIndex,
		ScoreEarned:   sig.ScoreEarned,
		Status:        sig.Status,
		AnswerIndex:   sig.AnswerIndex,
		AnswerIndices: sig.AnswerIndices,
		AnswerValue:   sig.AnswerValue,
		Guesses:       sig.Guesses,
	}
}

func (h *QuizHub) fetchTeamsActivity(ctx context.Context, eventID, sourceModuleID string) (*models.TeamsActivity, bool, bool) {
	if h == nil || h.db == nil || eventID == "" || sourceModuleID == "" {
		return nil, false, false
	}
	if cached, ok := h.cachedTeamsActivity(eventID, sourceModuleID); ok {
		return cached, true, false
	}
	activity, err := h.db.TeamsActivity(ctx, eventID, sourceModuleID)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			return nil, true, false
		}
		return nil, false, true
	}
	if activity != nil {
		h.cacheTeamsActivity(activity)
	}
	return activity, true, false
}

// prepareTeamRights resolves a client's team-mode rights outside h.mu.Lock()
// and returns them as a value to be applied under Lock, preventing data races
// with concurrent SyncTeamsActivity pushes or session resets.
func (h *QuizHub) prepareTeamRights(client *Client) preparedTeamRights {
	if client == nil {
		return preparedTeamRights{}
	}
	h.mu.RLock()
	moduleID := client.ModuleID
	playerID := client.PlayerID
	var sourceModuleID, roleID, eventID string
	if moduleID != "" {
		if session := h.sessions[moduleID]; session != nil {
			sourceModuleID, roleID, eventID = session.TeamSourceModuleID, session.TeamRoleID, session.EventID
		}
	}
	h.mu.RUnlock()
	if sourceModuleID == "" || eventID == "" {
		return preparedTeamRights{}
	}
	if h.db == nil || playerID == "" {
		// No DB (e.g. unit tests) — preserve any pre-stashed rights on client.
		return preparedTeamRights{}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	activity, resolved, hadErr := h.fetchTeamsActivity(ctx, eventID, sourceModuleID)
	prep := preparedTeamRights{
		applied:        true,
		sourceModuleID: sourceModuleID,
		roleID:         roleID,
		resolved:       resolved,
		hadErr:         hadErr,
	}
	if hadErr || !resolved {
		return prep
	}
	if activity != nil {
		prep.revision = activity.Revision
		if rights, ok := services.ResolveTeamAnswerRightsForModule(activity, moduleID, playerID, roleID); ok {
			r := rights
			prep.rights = &r
		}
	}
	return prep
}

func applyPreparedTeamRightsLocked(session *models.QuizSession, client *Client, prep preparedTeamRights) {
	if client == nil || !prep.applied {
		return
	}
	if session == nil || session.TeamSourceModuleID == "" {
		client.teamRights = nil
		client.teamRightsResolved = false
		client.teamRightsErr = false
		client.teamRightsRevision = 0
		return
	}
	if prep.sourceModuleID != session.TeamSourceModuleID || prep.roleID != session.TeamRoleID {
		return
	}
	if prep.hadErr {
		client.teamRightsErr = true
		return
	}
	if !prep.resolved {
		return
	}
	// Never let a slower DB fetch overwrite a fresher live SyncTeamsActivity push.
	if prep.revision > 0 && client.teamRightsRevision > 0 && prep.revision < client.teamRightsRevision {
		client.teamRightsErr = false
		return
	}
	client.teamRights = prep.rights
	client.teamRightsResolved = true
	client.teamRightsErr = false
	if prep.revision > 0 {
		client.teamRightsRevision = prep.revision
	}
}

func teamRightsEqual(a, b *services.TeamAnswerRights) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.TeamID == b.TeamID &&
		a.TeamName == b.TeamName &&
		a.TeamColor == b.TeamColor &&
		a.IsResponder == b.IsResponder &&
		a.ResponderID == b.ResponderID &&
		a.ResponderName == b.ResponderName
}

func (h *QuizHub) applyTeamsActivityLocked(session *models.QuizSession, a *models.TeamsActivity, rebuildLobbyPlayers bool, notifyClients bool) bool {
	if session == nil || session.TeamSourceModuleID == "" {
		return false
	}
	changed := false
	if rebuildLobbyPlayers && session.State == "lobby" {
		session.Players = make(map[string]*models.Player)
		changed = true
	}
	var signalsByTeam map[string]*models.PlayerSignal
	if notifyClients {
		signalsByTeam = currentQuestionTeamSignals(session)
	}
	var rev int64
	if a != nil {
		rev = a.Revision
	}
	for client := range h.clients {
		if client.ModuleID != session.ModuleID || client.IsHost || client.IsProjector || client.PlayerID == "" {
			continue
		}
		prevRights := client.teamRights
		prevResolved := client.teamRightsResolved
		prevErr := client.teamRightsErr

		var nextRights *services.TeamAnswerRights
		if a != nil {
			if rights, ok := services.ResolveTeamAnswerRightsForModule(a, session.ModuleID, client.PlayerID, session.TeamRoleID); ok {
				r := rights
				nextRights = &r
			}
		}
		client.teamRights = nextRights
		client.teamRightsResolved = true
		client.teamRightsErr = false
		if rev > 0 {
			client.teamRightsRevision = rev
		}
		if nextRights != nil {
			if _, addedOrRenamed := ensureTeamActorLocked(session, nextRights); addedOrRenamed {
				changed = true
			}
		}
		if notifyClients && (rebuildLobbyPlayers || !prevResolved || prevErr || !teamRightsEqual(prevRights, nextRights)) {
			if msg := publicSessionMessageWithSignals(ServerMessage{Type: "state:update", Payload: session}, nil, session, client, signalsByTeam); len(msg) > 0 {
				h.sendToClientLocked(client, msg)
			}
		}
	}
	return changed
}

// SyncTeamsActivity pushes updated team membership and responder authority to
// every active QuizSession backed by this TeamsActivity. Called immediately
// after any TeamsActivity mutation so affected phones update in real time.
func (h *QuizHub) SyncTeamsActivity(a *models.TeamsActivity) {
	if h == nil || a == nil || a.EventID == "" || a.ModuleID == "" {
		return
	}
	h.cacheTeamsActivity(a)
	h.mu.Lock()
	defer h.mu.Unlock()
	for moduleID, session := range h.sessions {
		if session == nil || session.EventID != a.EventID || session.TeamSourceModuleID != a.ModuleID {
			continue
		}
		if h.applyTeamsActivityLocked(session, a, false, true) {
			h.broadcastToHostsAndProjectorsLocked(moduleID, ServerMessage{
				Type:    "state:update",
				Payload: session,
			})
		}
	}
}

func (h *QuizHub) notifyTeamClientsLocked(session *models.QuizSession, teamID string, exclude *Client) {
	if session == nil || teamID == "" {
		return
	}
	signalsByTeam := currentQuestionTeamSignals(session)
	for client := range h.clients {
		if client == exclude || client.ModuleID != session.ModuleID || client.IsHost || client.IsProjector {
			continue
		}
		if clientActorID(session, client) != teamID {
			continue
		}
		if msg := publicSessionMessageWithSignals(ServerMessage{Type: "state:update", Payload: session}, nil, session, client, signalsByTeam); len(msg) > 0 {
			h.sendToClientLocked(client, msg)
		}
	}
}

// refreshSessionTeamsFromDB loads the source TeamsActivity outside h.mu.Lock()
// and reconciles connected clients when team mode is toggled in lobby.
func (h *QuizHub) refreshSessionTeamsFromDB(moduleID string, rebuildLobbyPlayers bool) {
	if h == nil || h.db == nil || moduleID == "" {
		return
	}
	h.mu.RLock()
	session := h.sessions[moduleID]
	var eventID, sourceModuleID string
	if session != nil && session.State == "lobby" {
		eventID, sourceModuleID = session.EventID, session.TeamSourceModuleID
	}
	h.mu.RUnlock()
	if eventID == "" || sourceModuleID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	activity, resolved, hadErr := h.fetchTeamsActivity(ctx, eventID, sourceModuleID)
	if !resolved || hadErr {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	current := h.sessions[moduleID]
	if current == nil || current.State != "lobby" || current.EventID != eventID || current.TeamSourceModuleID != sourceModuleID {
		return
	}
	if h.applyTeamsActivityLocked(current, activity, rebuildLobbyPlayers, true) {
		h.broadcastToHostsAndProjectorsLocked(moduleID, ServerMessage{
			Type:    "state:update",
			Payload: current,
		})
	}
}
