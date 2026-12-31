package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/services"
	"github.com/user/go-expo-sample/backend/utils"
)

func teamsIDs(r *http.Request) (string, string) {
	return r.PathValue("eventID"), r.PathValue("moduleID")
}
func (h *Handler) teamsModule(r *http.Request) (*models.Module, error) {
	e, m := teamsIDs(r)
	module, err := h.deps.Modules.Get(r.Context(), e, m)
	if err == nil && module.Type != models.ModuleTypeTeams {
		return nil, services.ErrModuleNotFound
	}
	return module, err
}
func teamsFailure(w http.ResponseWriter, err error) {
	var validation *services.TeamsError
	code := http.StatusInternalServerError
	if errors.As(err, &validation) || errors.Is(err, services.ErrTeamsConflict) {
		code = http.StatusConflict
	}
	if errors.Is(err, database.ErrNotFound) || errors.Is(err, services.ErrModuleNotFound) {
		code = http.StatusNotFound
	}
	if code == http.StatusInternalServerError {
		writeRequestError(w, err, code)
		return
	}
	http.Error(w, err.Error(), code)
}
func (h *Handler) teamsService() *services.TeamsActivityService {
	return &services.TeamsActivityService{Store: database.NewTeamsActivityRepository(h.deps.DB)}
}
func (h *Handler) teamsChanged(a *models.TeamsActivity) {
	h.teamsChangedScoped(a, "all")
}
func (h *Handler) teamsChangedScoped(a *models.TeamsActivity, scope string) {
	invalidateEventCache(a.EventID)
	notifyTeamsSubscribersScoped(a.EventID, a.ModuleID, a.Revision, scope)
	if h.deps.QuizHub != nil {
		if scope != "presentation" {
			h.deps.QuizHub.SyncTeamsActivity(a)
		}
		payload := map[string]any{"eventId": a.EventID, "moduleId": a.ModuleID, "revision": a.Revision}
		if scope != "" && scope != "all" {
			payload["scope"] = scope
		}
		h.deps.QuizHub.BroadcastToEvent(a.EventID, hub.ServerMessage{Type: "teams:changed", Payload: payload})
	}
}

func (h *Handler) setTeamsModuleActive(ctx context.Context, eventID, moduleID string, active bool) error {
	found, err := h.deps.Modules.SetActive(ctx, eventID, moduleID, active)
	if err != nil {
		return err
	}
	if !found {
		return services.ErrModuleNotFound
	}
	invalidateEventCache(eventID)
	return nil
}

func (h *Handler) teamsParticipants(ctx context.Context, eventID string) ([]models.TeamsEntrant, error) {
	people, err := h.deps.DB.Participants(ctx, eventID)
	if err != nil {
		return nil, err
	}
	out := make([]models.TeamsEntrant, 0, len(people))
	for _, p := range people {
		if p.Status == models.ParticipantStatusMerged {
			continue
		}
		out = append(out, models.TeamsEntrant{ParticipantID: p.ID, Name: p.DisplayName, TeamID: p.TeamID})
	}
	return out, nil
}
func (h *Handler) resolveTeamsParticipant(ctx context.Context, eventID, userID, name string, create bool) (models.TeamsEntrant, error) {
	if userID == "" || len(userID) > 120 {
		return models.TeamsEntrant{}, &services.TeamsError{Message: "A device user ID is required"}
	}
	p, err := h.deps.DB.Participant(ctx, eventID, userID)
	if errors.Is(err, database.ErrNotFound) && create {
		name = strings.TrimSpace(name)
		if name == "" || len(name) > 120 {
			return models.TeamsEntrant{}, &services.TeamsError{Message: "Enter your name before joining"}
		}
		now := time.Now().UTC()
		p, err = h.deps.DB.EnsureParticipant(ctx, &models.Participant{ID: userID, EventID: eventID, DisplayName: name, NormalizedName: strings.ToLower(name), Status: models.ParticipantStatusJoined, CreatedAt: now, UpdatedAt: now})
	}
	if err != nil {
		return models.TeamsEntrant{}, err
	}
	return models.TeamsEntrant{ParticipantID: p.ID, Name: p.DisplayName, TeamID: p.TeamID}, nil
}

type publicTeamsMember struct {
	Name     string `json:"name"`
	RoleID   string `json:"roleId,omitempty"`
	RoleName string `json:"roleName,omitempty"`
	IsMe     bool   `json:"isMe,omitempty"`
}
type publicTeamRoleSlot struct {
	RoleID     string `json:"roleId"`
	HolderName string `json:"holderName,omitempty"`
	IsMe       bool   `json:"isMe,omitempty"`
}
type publicTeamsRow struct {
	models.ActivityTeam
	Score     int                  `json:"score"`
	Rank      int                  `json:"rank"`
	Members   []publicTeamsMember  `json:"members"`
	RoleSlots []publicTeamRoleSlot `json:"roleSlots"`
	Full      bool                 `json:"full"`
}
type publicTeamAward struct {
	ID         string    `json:"id"`
	TeamID     string    `json:"teamId"`
	Points     int       `json:"points"`
	Reason     string    `json:"reason"`
	CreatedAt  time.Time `json:"createdAt"`
	ReversesID string    `json:"reversesId,omitempty"`
	ForYou     bool      `json:"forYou"`
}

func publicTeamsState(a *models.TeamsActivity, userID string, total float64) map[string]any {
	return publicTeamsStateForModule(a, userID, total, "")
}

func publicTeamsStateForModule(a *models.TeamsActivity, userID string, total float64, targetModuleID string) map[string]any {
	roles := a.Config.Roles
	if roles == nil {
		roles = []models.TeamRole{}
	}
	roleNameByID := make(map[string]string, len(roles))
	for _, role := range roles {
		roleNameByID[role.ID] = role.Name
	}
	entrantNameByID := make(map[string]string, len(a.Entrants))
	entrantTeamByID := make(map[string]string, len(a.Entrants))
	for _, p := range a.Entrants {
		entrantNameByID[p.ParticipantID] = p.Name
		entrantTeamByID[p.ParticipantID] = p.TeamID
	}
	roleByParticipant := make(map[string]string, len(a.RoleAssignments))
	holderByTeamRole := make(map[string]map[string]string)
	for _, ra := range a.RoleAssignments {
		if roleNameByID[ra.RoleID] == "" || entrantTeamByID[ra.ParticipantID] != ra.TeamID {
			continue
		}
		roleByParticipant[ra.ParticipantID] = ra.RoleID
		if holderByTeamRole[ra.TeamID] == nil {
			holderByTeamRole[ra.TeamID] = make(map[string]string)
		}
		holderByTeamRole[ra.TeamID][ra.RoleID] = ra.ParticipantID
	}
	teams := []publicTeamsRow{}
	for _, row := range a.Standings() {
		members := []publicTeamsMember{}
		for _, p := range row.Members {
			roleID := roleByParticipant[p.ParticipantID]
			members = append(members, publicTeamsMember{
				Name:     p.Name,
				RoleID:   roleID,
				RoleName: roleNameByID[roleID],
				IsMe:     userID != "" && p.ParticipantID == userID,
			})
		}
		roleSlots := make([]publicTeamRoleSlot, 0, len(roles))
		for _, role := range roles {
			holderID := holderByTeamRole[row.ID][role.ID]
			roleSlots = append(roleSlots, publicTeamRoleSlot{
				RoleID:     role.ID,
				HolderName: entrantNameByID[holderID],
				IsMe:       userID != "" && holderID == userID,
			})
		}
		teams = append(teams, publicTeamsRow{row.ActivityTeam, row.Score, row.Rank, members, roleSlots, false})
	}
	awards := []publicTeamAward{}
	for _, award := range a.Awards {
		forYou := false
		for _, id := range award.Recipients {
			if userID != "" && id == userID {
				forYou = true
			}
		}
		awards = append(awards, publicTeamAward{award.ID, award.TeamID, award.Points, award.Reason, award.CreatedAt, award.ReversesID, forYou})
	}
	_, scores := a.Scores()
	joined := false
	teamID := ""
	myRoleID := ""
	myName := ""
	for _, p := range a.Entrants {
		if p.ParticipantID == userID {
			joined = true
			teamID = p.TeamID
			myRoleID = roleByParticipant[p.ParticipantID]
			myName = p.Name
		}
	}
	unassigned := []publicTeamsMember{}
	for _, p := range a.Entrants {
		if p.TeamID == "" {
			unassigned = append(unassigned, publicTeamsMember{Name: p.Name, IsMe: userID != "" && p.ParticipantID == userID})
		}
	}
	out := map[string]any{"initialized": true, "eventId": a.EventID, "moduleId": a.ModuleID, "name": a.Name, "status": a.Status, "revision": a.Revision, "method": a.Config.Method, "roles": roles, "teams": teams, "awards": awards, "unassigned": unassigned, "joined": joined, "myTeamId": teamID, "myRoleId": myRoleID, "myName": myName, "myPoints": scores[userID], "totalPoints": total, "entrantCount": len(a.Entrants), "finishedAt": a.FinishedAt}
	defaultResponderName := ""
	isDefaultResponder := false
	if teamID != "" && a.DefaultResponders != nil {
		if holderID := a.DefaultResponders[teamID]; holderID != "" && entrantTeamByID[holderID] == teamID {
			defaultResponderName = entrantNameByID[holderID]
			isDefaultResponder = userID != "" && holderID == userID
		}
	}
	out["isDefaultResponder"] = isDefaultResponder
	out["defaultResponderName"] = defaultResponderName
	if targetModuleID = strings.TrimSpace(targetModuleID); targetModuleID != "" {
		responderName := ""
		isModuleResponder := false
		if teamID != "" && a.ModuleResponders != nil {
			if holderID := a.ModuleResponders[targetModuleID][teamID]; holderID != "" && entrantTeamByID[holderID] == teamID {
				responderName = entrantNameByID[holderID]
				isModuleResponder = userID != "" && holderID == userID
			}
		}
		out["isModuleResponder"] = isModuleResponder
		out["moduleResponderName"] = responderName
	}
	return out
}
func (h *Handler) GetTeamsActivity(w http.ResponseWriter, r *http.Request) {
	module, err := h.teamsModule(r)
	if err != nil {
		teamsFailure(w, err)
		return
	}
	e, m := teamsIDs(r)
	a, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), e, m)
	if errors.Is(err, database.ErrNotFound) {
		writeJSON(w, map[string]any{"initialized": false, "name": module.Name, "roles": []any{}, "teams": []any{}, "awards": []any{}})
		return
	}
	if err != nil {
		teamsFailure(w, err)
		return
	}
	userID := r.Header.Get("X-Teams-Player")
	total := 0.0
	lite := r.URL.Query().Get("lite") == "1"
	if userID != "" && !lite {
		scores, err := database.LoadEventScores(r.Context(), h.deps.DB, e)
		if err != nil {
			teamsFailure(w, err)
			return
		}
		total = scores.PlayerTotal(userID)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	state := publicTeamsStateForModule(a, userID, total, r.URL.Query().Get("moduleId"))
	if userID != "" && h.deps.DB != nil {
		if relink, relinkErr := h.deps.DB.GetPendingParticipantRelink(r.Context(), e, userID); relinkErr == nil && relink != nil {
			state["relink"] = map[string]any{
				"relinkId":          relink.RelinkID,
				"targetDisplayName": relink.TargetDisplayName,
			}
		}
	}
	writeJSON(w, state)
}
func quizPresentationFromModule(module *models.Module) *models.QuizPresentation {
	if module == nil || module.Data == nil {
		return nil
	}
	raw, ok := module.Data["quizPresentation"]
	if !ok || raw == nil {
		return nil
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var qp models.QuizPresentation
	if err := json.Unmarshal(encoded, &qp); err != nil {
		return nil
	}
	if len(qp.Questions) == 0 {
		return nil
	}
	return &qp
}

type publicPresentationSlide struct {
	ID                 string                     `json:"id"`
	Type               string                     `json:"type"`
	Text               string                     `json:"text"`
	Answers            []string                   `json:"answers,omitempty"`
	CorrectIndex       *int                       `json:"correctIndex,omitempty"`
	CorrectIndices     []int                      `json:"correctIndices,omitempty"`
	CorrectValue       *float64                   `json:"correctValue,omitempty"`
	RangeConfig        *models.RangeConfig        `json:"rangeConfig,omitempty"`
	ImageID            *string                    `json:"imageId,omitempty"`
	ImageAlt           string                     `json:"imageAlt,omitempty"`
	ImageOptions       []models.ImageOption       `json:"imageOptions,omitempty"`
	WrongPictureConfig *models.WrongPictureConfig `json:"wrongPictureConfig,omitempty"`
	CorrectNumber      *int                       `json:"correctNumber,omitempty"`
	CorrectAnswerText  string                     `json:"correctAnswerText,omitempty"`
}

func projectorPresentationPayload(a *models.TeamsActivity, qp *models.QuizPresentation) map[string]any {
	if qp == nil || len(qp.Questions) == 0 {
		return nil
	}
	view := "teams"
	idx := 0
	if a != nil && a.Presentation != nil {
		switch a.Presentation.View {
		case "question", "answer", "teams":
			view = a.Presentation.View
		}
		idx = a.Presentation.QuestionIndex
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= len(qp.Questions) {
		idx = len(qp.Questions) - 1
	}
	payload := map[string]any{
		"title":          qp.Title,
		"view":           view,
		"questionIndex":  idx,
		"totalQuestions": len(qp.Questions),
	}
	if view == "question" || view == "answer" {
		q := qp.Questions[idx]
		slide := publicPresentationSlide{
			ID:           q.ID,
			Type:         q.Type,
			Text:         q.Text,
			Answers:      q.Answers,
			RangeConfig:  q.RangeConfig,
			ImageID:      q.ImageID,
			ImageAlt:     q.ImageAlt,
			ImageOptions: q.ImageOptions,
		}
		if view == "answer" {
			correctIndex := q.CorrectIndex
			slide.CorrectIndex = &correctIndex
			slide.CorrectIndices = q.CorrectIndices
			correctValue := q.CorrectValue
			slide.CorrectValue = &correctValue
			correctNumber := q.CorrectNumber
			slide.CorrectNumber = &correctNumber
			slide.CorrectAnswerText = q.CorrectAnswerText
			slide.WrongPictureConfig = q.WrongPictureConfig
		}
		payload["slide"] = slide
	}
	return payload
}

func (h *Handler) GetTeamsActivityProjector(w http.ResponseWriter, r *http.Request) {
	module, err := h.teamsModule(r)
	if err != nil {
		teamsFailure(w, err)
		return
	}
	e, m := teamsIDs(r)
	a, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), e, m)
	if errors.Is(err, database.ErrNotFound) {
		writeJSON(w, map[string]any{"initialized": false, "name": module.Name, "roles": []any{}, "teams": []any{}, "awards": []any{}})
		return
	}
	if err != nil {
		teamsFailure(w, err)
		return
	}
	state := publicTeamsState(a, "", 0)
	if pres := projectorPresentationPayload(a, quizPresentationFromModule(module)); pres != nil {
		state["presentation"] = pres
	}
	writeJSON(w, state)
}

func (h *Handler) GetTeamsActivityAdmin(w http.ResponseWriter, r *http.Request) {
	module, err := h.teamsModule(r)
	if err != nil {
		teamsFailure(w, err)
		return
	}
	e, m := teamsIDs(r)
	a, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), e, m)
	if err != nil && !errors.Is(err, database.ErrNotFound) {
		teamsFailure(w, err)
		return
	}
	people, err := h.teamsParticipants(r.Context(), e)
	if err != nil {
		teamsFailure(w, err)
		return
	}
	if a != nil && a.ID == "" {
		a = nil
	}
	writeJSON(w, map[string]any{
		"activity":         a,
		"module":           module,
		"participants":     people,
		"quizPresentation": quizPresentationFromModule(module),
	})
}
func (h *Handler) JoinTeamsActivity(w http.ResponseWriter, r *http.Request) {
	if _, err := h.teamsModule(r); err != nil {
		teamsFailure(w, err)
		return
	}
	var input struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	e, m := teamsIDs(r)
	existing, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), e, m)
	if err != nil {
		teamsFailure(w, err)
		return
	}
	id := r.Header.Get("X-Teams-Player")
	if existing.Status == "completed" {
		found := false
		for _, p := range existing.Entrants {
			if p.ParticipantID == id {
				found = true
			}
		}
		if !found {
			teamsFailure(w, &services.TeamsError{Message: "This activity has completed"})
			return
		}
	}
	p, err := h.resolveTeamsParticipant(r.Context(), e, id, input.Name, true)
	if err != nil {
		teamsFailure(w, err)
		return
	}
	a, err := h.teamsService().Mutate(r.Context(), e, m, func(a *models.TeamsActivity) error { return services.AddTeamsEntrant(a, p) })
	if err != nil {
		teamsFailure(w, err)
		return
	}
	h.teamsChanged(a)
	h.GetTeamsActivity(w, r)
}
func (h *Handler) ChooseTeamsActivity(w http.ResponseWriter, r *http.Request) {
	if _, err := h.teamsModule(r); err != nil {
		teamsFailure(w, err)
		return
	}
	var input struct {
		TeamID string `json:"teamId"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	e, m := teamsIDs(r)
	id := r.Header.Get("X-Teams-Player")
	if id == "" {
		http.Error(w, "Device identity required", 403)
		return
	}
	a, err := h.teamsService().Mutate(r.Context(), e, m, func(a *models.TeamsActivity) error { return services.AssignTeamsEntrant(a, id, input.TeamID, true) })
	if err != nil {
		teamsFailure(w, err)
		return
	}
	h.teamsChanged(a)
	h.GetTeamsActivity(w, r)
}
func (h *Handler) ClaimTeamsRole(w http.ResponseWriter, r *http.Request) {
	if _, err := h.teamsModule(r); err != nil {
		teamsFailure(w, err)
		return
	}
	var input struct {
		RoleID         string `json:"roleId"`
		TargetModuleID string `json:"targetModuleId"`
		Action         string `json:"action"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	e, m := teamsIDs(r)
	id := r.Header.Get("X-Teams-Player")
	if id == "" {
		http.Error(w, "Device identity required", 403)
		return
	}
	action := strings.TrimSpace(input.Action)
	if action == "" {
		action = "claim"
	}
	if action != "claim" && action != "release" {
		teamsFailure(w, &services.TeamsError{Message: "Unknown role action"})
		return
	}
	roleID := strings.TrimSpace(input.RoleID)
	targetModuleID := strings.TrimSpace(input.TargetModuleID)
	if targetModuleID != "" && roleID == "" {
		targetMod, err := h.deps.Modules.Get(r.Context(), e, targetModuleID)
		if err != nil {
			teamsFailure(w, err)
			return
		}
		teamCfg, enabled := services.ParseTeamMode(targetMod.Data)
		if !enabled || teamCfg.SourceModuleID != m {
			teamsFailure(w, &services.TeamsError{Message: "Target module is not linked to this Teams module"})
			return
		}
	}
	a, err := h.teamsService().Mutate(r.Context(), e, m, func(a *models.TeamsActivity) error {
		if roleID == models.DefaultResponderRoleID {
			if action == "release" {
				return services.ReleaseDefaultResponder(a, id)
			}
			return services.ClaimDefaultResponder(a, id)
		}
		if targetModuleID != "" && roleID == "" {
			if action == "release" {
				return services.ReleaseModuleResponder(a, targetModuleID, id)
			}
			return services.ClaimModuleResponder(a, targetModuleID, id)
		}
		if action == "release" {
			return services.ReleaseTeamRole(a, id, roleID)
		}
		return services.ClaimTeamRole(a, id, roleID)
	})
	if err != nil {
		teamsFailure(w, err)
		return
	}
	h.teamsChanged(a)
	total := 0.0
	if targetModuleID == "" && r.URL.Query().Get("lite") != "1" {
		if scores, err := database.LoadEventScores(r.Context(), h.deps.DB, e); err == nil {
			total = scores.PlayerTotal(id)
		}
	}
	writeJSON(w, publicTeamsStateForModule(a, id, total, targetModuleID))
}

type teamsAction struct {
	Action        string              `json:"action"`
	Config        *models.TeamsConfig `json:"config"`
	Team          models.ActivityTeam `json:"team"`
	TeamID        string              `json:"teamId"`
	ParticipantID string              `json:"participantId"`
	Roles         []models.TeamRole   `json:"roles"`
	RoleID        string              `json:"roleId"`
	Reshuffle     bool                `json:"reshuffle"`
	Points        *float64            `json:"points"`
	Reason        string              `json:"reason"`
	RequestID     string              `json:"requestId"`
	AwardID       string              `json:"awardId"`
	View          string              `json:"view"`
	QuestionIndex *int                `json:"questionIndex"`
}

func (h *Handler) TeamsActivityAction(w http.ResponseWriter, r *http.Request) {
	module, err := h.teamsModule(r)
	if err != nil {
		teamsFailure(w, err)
		return
	}
	var input teamsAction
	if err := decodeJSON(w, r, &input); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	e, m := teamsIDs(r)
	actorID := ""
	if h.deps.Auth == nil {
		http.Error(w, "Authentication unavailable", 503)
		return
	}
	_, actor, ok := h.deps.Auth.AuthorizeRole(w, r, auth.RoleHost)
	if !ok {
		return
	}
	actorID = actor.ID
	if input.Action == "initialize" {
		h.initializeTeams(w, r, module, input)
		return
	}
	var entrant models.TeamsEntrant
	if input.Action == "add_participant" {
		entrant, err = h.resolveTeamsParticipant(r.Context(), e, input.ParticipantID, "", false)
		if err != nil {
			teamsFailure(w, err)
			return
		}
	}
	if input.Team.ID == "" {
		input.Team.ID = utils.NewID()
	}
	awardID := utils.NewID()
	a, err := h.teamsService().Mutate(r.Context(), e, m, func(a *models.TeamsActivity) error {
		switch input.Action {
		case "configure":
			if a.Status != "setup" {
				return &services.TeamsError{Message: "Configuration can change only during setup"}
			}
			if input.Config == nil {
				return &services.TeamsError{Message: "Configuration is required"}
			}
			if err := services.ValidateTeamsConfig(input.Config); err != nil {
				return err
			}
			if input.Config.SourceModuleID != a.Config.SourceModuleID {
				return &services.TeamsError{Message: "Choose the team source when initializing the activity"}
			}
			a.Config = *input.Config
			for _, t := range a.Teams {
				if err := services.SaveActivityTeam(a, t); err != nil {
					return err
				}
			}
			services.PruneRoleAssignments(a)
		case "save_roles":
			return services.SaveTeamsRoles(a, input.Roles)
		case "assign_role":
			return services.AdminAssignTeamRole(a, input.TeamID, input.RoleID, input.ParticipantID)
		case "reset_roles":
			return services.ResetTeamRoles(a, input.TeamID)
		case "save_team":
			return services.SaveActivityTeam(a, input.Team)
		case "delete_team":
			return services.DeleteActivityTeam(a, input.TeamID)
		case "add_participant":
			return services.AddTeamsEntrant(a, entrant)
		case "assign":
			return services.AssignTeamsEntrant(a, input.ParticipantID, input.TeamID, false)
		case "distribute":
			return services.DistributeTeams(a, input.Reshuffle)
		case "start", "complete", "reopen":
			return services.TransitionTeams(a, input.Action)
		case "award":
			points, err := services.WholeTeamsPoints(input.Points)
			if err != nil {
				return err
			}
			return services.AwardTeam(a, models.TeamAward{ID: awardID, RequestID: input.RequestID, TeamID: input.TeamID, Points: points, Reason: input.Reason, ActorID: actorID})
		case "undo":
			return services.UndoTeamAward(a, input.AwardID, input.RequestID, actorID, awardID)
		case "presentation":
			qp := quizPresentationFromModule(module)
			total := 0
			if qp != nil {
				total = len(qp.Questions)
			}
			qIdx := 0
			if a.Presentation != nil {
				qIdx = a.Presentation.QuestionIndex
			}
			if input.QuestionIndex != nil {
				qIdx = *input.QuestionIndex
			}
			return services.SetTeamsPresentation(a, input.View, qIdx, total)
		default:
			return &services.TeamsError{Message: "Unknown teams action"}
		}
		return nil
	})
	if err != nil {
		teamsFailure(w, err)
		return
	}
	if input.Action == "save_roles" || input.Action == "configure" {
		_ = h.deps.Modules.UpdateData(r.Context(), e, m, map[string]any{"teamsConfig": a.Config})
	}
	if input.Action == "start" || input.Action == "reopen" || input.Action == "complete" {
		active := input.Action != "complete"
		if err := h.setTeamsModuleActive(r.Context(), e, m, active); err != nil {
			teamsFailure(w, err)
			return
		}
	}
	if input.Action == "presentation" {
		h.teamsChangedScoped(a, "presentation")
	} else {
		h.teamsChanged(a)
	}
	writeJSON(w, a)
}
func (h *Handler) initializeTeams(w http.ResponseWriter, r *http.Request, module *models.Module, input teamsAction) {
	e, m := teamsIDs(r)
	repo := database.NewTeamsActivityRepository(h.deps.DB)
	existing, err := repo.Get(r.Context(), e, m)
	if err == nil {
		if err = h.setTeamsModuleActive(r.Context(), e, m, true); err != nil {
			teamsFailure(w, err)
			return
		}
		writeJSON(w, existing)
		return
	}
	if !errors.Is(err, database.ErrNotFound) {
		teamsFailure(w, err)
		return
	}
	config := models.TeamsConfig{}
	if input.Config != nil {
		config = *input.Config
	} else if raw, ok := module.Data["teamsConfig"]; ok {
		data, _ := json.Marshal(raw)
		if err = json.Unmarshal(data, &config); err != nil {
			http.Error(w, "Invalid teams configuration", 400)
			return
		}
	}
	if err = services.ValidateTeamsConfig(&config); err != nil {
		teamsFailure(w, err)
		return
	}
	a := services.NewTeamsActivity(e, m, module.Name, config)
	if config.SourceModuleID != "" {
		event, err := h.deps.Events.Get(r.Context(), e)
		if err != nil {
			teamsFailure(w, err)
			return
		}
		currentIndex, sourceIndex := -1, -1
		for i, mod := range event.Modules {
			if mod.ID == m {
				currentIndex = i
			}
			if mod.ID == config.SourceModuleID && mod.Type == models.ModuleTypeTeams {
				sourceIndex = i
			}
		}
		if sourceIndex < 0 || sourceIndex >= currentIndex {
			http.Error(w, "Reuse an earlier Teams activity in this event", 400)
			return
		}
		source, err := repo.Get(r.Context(), e, config.SourceModuleID)
		if err != nil {
			teamsFailure(w, err)
			return
		}
		a.Teams = append(a.Teams, source.Teams...)
		a.SourceMembers = append(a.SourceMembers, source.Entrants...)
	}
	if err = repo.Create(r.Context(), a); err != nil {
		if errors.Is(err, database.ErrConflict) {
			existing, err = repo.Get(r.Context(), e, m)
			if err == nil {
				if err = h.setTeamsModuleActive(r.Context(), e, m, true); err != nil {
					teamsFailure(w, err)
					return
				}
				writeJSON(w, existing)
				return
			}
		}
		teamsFailure(w, err)
		return
	}
	if err = h.setTeamsModuleActive(r.Context(), e, m, true); err != nil {
		teamsFailure(w, err)
		return
	}
	h.teamsChanged(a)
	writeJSON(w, a)
}
