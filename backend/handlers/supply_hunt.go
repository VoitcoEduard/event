package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/services"
	"github.com/user/go-expo-sample/backend/supplyhunt"
	"github.com/user/go-expo-sample/backend/utils"
)

var supplyHuntLocks [64]sync.Mutex

func lockSupplyHunt(moduleID string) func() {
	h := fnv.New32a()
	_, _ = h.Write([]byte(moduleID))
	mu := &supplyHuntLocks[h.Sum32()%uint32(len(supplyHuntLocks))]
	mu.Lock()
	return mu.Unlock
}

func (h *Handler) supplyHuntModule(r *http.Request) (*models.Module, error) {
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	module, err := h.deps.Modules.Get(r.Context(), eventID, moduleID)
	if err == nil && module.Type != models.ModuleTypeSupplyHunt {
		return nil, services.ErrModuleNotFound
	}
	return module, err
}

func decodeSupplyHuntState(module *models.Module) models.SupplyHuntState {
	st := supplyhunt.DefaultState()
	if module == nil || module.Data == nil {
		return st
	}
	raw, ok := module.Data["supplyHunt"]
	if !ok || raw == nil {
		return st
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return st
	}
	var parsed models.SupplyHuntState
	if err := json.Unmarshal(b, &parsed); err != nil {
		return st
	}
	if parsed.ProjectorMode != models.SupplyHuntProjectorAudit {
		parsed.ProjectorMode = models.SupplyHuntProjectorQuiz
	}
	if parsed.RoleSchedule == nil {
		parsed.RoleSchedule = supplyhunt.DefaultRoleSchedule()
	}
	if parsed.Scans == nil {
		parsed.Scans = []models.SupplyHuntScan{}
	}
	if parsed.Scoring.ValidPoints == 0 && parsed.Scoring.DistortedPenalty == 0 && parsed.Scoring.QuotePenalty == 0 && !parsed.Scoring.AllowNegative {
		// Check whether scoring key was absent in raw payload; if absent use defaults.
		var rawMap map[string]any
		if json.Unmarshal(b, &rawMap) == nil {
			if _, hasScoring := rawMap["scoring"]; !hasScoring {
				parsed.Scoring = st.Scoring
			}
		}
	}
	return parsed
}

func (h *Handler) supplyHuntTeams(ctx context.Context, eventID string, st models.SupplyHuntState) []models.SupplyHuntTeam {
	seen := make(map[string]bool)
	teams := make([]models.SupplyHuntTeam, 0)
	add := func(t models.SupplyHuntTeam) {
		t.ID = strings.TrimSpace(t.ID)
		t.Name = strings.TrimSpace(t.Name)
		if t.ID == "" || t.Name == "" || seen[t.ID] {
			return
		}
		seen[t.ID] = true
		teams = append(teams, t)
	}
	if h.deps.DB != nil {
		if activities, err := h.deps.DB.TeamsActivities(ctx, eventID); err == nil {
			for _, a := range activities {
				for _, t := range a.Teams {
					add(models.SupplyHuntTeam{ID: t.ID, Name: t.Name, Color: t.Color})
				}
			}
		}
		if dbTeams, err := h.deps.DB.Teams(ctx, eventID); err == nil {
			for _, t := range dbTeams {
				add(models.SupplyHuntTeam{ID: t.ID, Name: t.Name, Color: t.Color})
			}
		}
	}
	for _, t := range st.CustomTeams {
		add(t)
	}
	return teams
}

func (h *Handler) supplyHuntCurrentIndex(moduleID string) (int, bool) {
	if h.deps.QuizHub == nil {
		return 0, false
	}
	session := h.deps.QuizHub.GetSession(moduleID)
	if session == nil {
		return 0, false
	}
	return session.CurrentIndex, session.Paused
}

func (h *Handler) buildSupplyHuntPublicPayload(eventID, moduleID string, st models.SupplyHuntState, teams []models.SupplyHuntTeam) map[string]any {
	currentIdx, paused := h.supplyHuntCurrentIndex(moduleID)
	activeRole := st.ResolveActiveRole(currentIdx)
	summaries := st.ComputeSummaries(teams)
	return map[string]any{
		"eventId":           eventID,
		"moduleId":          moduleID,
		"projectorMode":     st.ProjectorMode,
		"scoring":           st.Scoring,
		"roleSchedule":      st.RoleSchedule,
		"roleOverride":      st.RoleOverride,
		"activeRole":        activeRole,
		"currentIndex":      currentIdx,
		"paused":            paused,
		"summaries":         summaries,
		"scoresPublished":   st.ScoresPublished,
		"scoresPublishedAt": st.ScoresPublishedAt,
	}
}

func (h *Handler) broadcastSupplyHuntState(eventID, moduleID string, st models.SupplyHuntState, teams []models.SupplyHuntTeam) {
	invalidateEventCache(eventID)
	if h.deps.QuizHub == nil {
		return
	}
	msg := hub.ServerMessage{
		Type:    "supply_hunt:state",
		Payload: h.buildSupplyHuntPublicPayload(eventID, moduleID, st, teams),
	}
	h.deps.QuizHub.BroadcastToSession(moduleID, msg)
	h.deps.QuizHub.BroadcastToEvent(eventID, msg)
}

func (h *Handler) GetSupplyHuntState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	module, err := h.supplyHuntModule(r)
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	st := decodeSupplyHuntState(module)
	teams := h.supplyHuntTeams(r.Context(), eventID, st)
	payload := h.buildSupplyHuntPublicPayload(eventID, moduleID, st, teams)
	if teamCfg, enabled := services.ParseTeamMode(module.Data); enabled {
		payload["teamSourceModuleId"] = teamCfg.SourceModuleID
		payload["teamRoleId"] = teamCfg.RoleID
	}
	writeJSON(w, payload)
}

func (h *Handler) GetSupplyHuntAdmin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	module, err := h.supplyHuntModule(r)
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	st := decodeSupplyHuntState(module)
	teams := h.supplyHuntTeams(r.Context(), eventID, st)
	meta, _ := supplyhunt.Meta()
	payload := h.buildSupplyHuntPublicPayload(eventID, moduleID, st, teams)
	payload["teams"] = teams
	payload["customTeams"] = st.CustomTeams
	payload["scans"] = st.Scans
	payload["catalog"] = meta
	payload["garrisonRoles"] = supplyhunt.GarrisonRoles
	if qRaw, ok := module.Data["questions"]; ok {
		if b, err := json.Marshal(qRaw); err == nil {
			var qs []models.QuizQuestion
			if json.Unmarshal(b, &qs) == nil {
				payload["questionCount"] = len(qs)
			}
		}
	}
	writeJSON(w, payload)
}

func (h *Handler) ScanSupplyHuntCard(w http.ResponseWriter, r *http.Request) {
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	var input struct {
		TeamID string `json:"teamId"`
		Code   string `json:"code"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	teamID := strings.TrimSpace(input.TeamID)
	code := supplyhunt.NormalizeCode(input.Code)
	if teamID == "" {
		http.Error(w, "Team is required", http.StatusBadRequest)
		return
	}
	if len(code) != 3 {
		http.Error(w, "Card code must be 3 characters", http.StatusBadRequest)
		return
	}

	card, found, err := supplyhunt.Lookup(code)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if !found {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": "unknown_code",
			"code":  code,
		})
		return
	}

	unlock := lockSupplyHunt(moduleID)
	defer unlock()

	module, err := h.supplyHuntModule(r)
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	st := decodeSupplyHuntState(module)
	teams := h.supplyHuntTeams(r.Context(), eventID, st)
	teamNames := make(map[string]string, len(teams))
	for _, t := range teams {
		teamNames[t.ID] = t.Name
	}
	if _, ok := teamNames[teamID]; !ok {
		http.Error(w, "Team not found in this event", http.StatusBadRequest)
		return
	}

	for _, existing := range st.Scans {
		if existing.Code == code {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":        "duplicate_code",
				"code":         code,
				"existingTeam": existing.TeamID,
				"teamName":     teamNames[existing.TeamID],
				"scan":         existing,
			})
			return
		}
	}

	// Team mode: snapshot the team's members from the source Teams activity
	// so published points can credit every member. Scans are entered by the
	// host, so no player identity is involved here.
	var recipients []string
	if teamCfg, enabled := services.ParseTeamMode(module.Data); enabled && h.deps.DB != nil {
		if activity, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), eventID, teamCfg.SourceModuleID); err == nil && activity != nil {
			for _, entrant := range activity.Entrants {
				if entrant.TeamID == teamID {
					recipients = append(recipients, entrant.ParticipantID)
				}
			}
		}
	}

	scan := models.SupplyHuntScan{
		ID:           utils.NewID(),
		TeamID:       teamID,
		Recipients:   recipients,
		Code:         card.Code,
		Category:     card.Category,
		IsValid:      card.IsValid,
		Reference:    card.Reference,
		Text:         card.Text,
		OriginalText: card.OriginalText,
		FlawedWord:   card.FlawedWord,
		OriginalWord: card.OriginalWord,
		PrintPage:    card.PrintPage,
		PrintSlot:    card.PrintSlot,
		CreatedAt:    time.Now().UTC(),
	}
	st.Scans = append(st.Scans, scan)
	if err := h.deps.Modules.UpdateData(r.Context(), eventID, moduleID, map[string]any{"supplyHunt": st}); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams)
	writeJSON(w, map[string]any{
		"scan":      scan,
		"summaries": st.ComputeSummaries(teams),
		"scans":     st.Scans,
	})
}

func (h *Handler) DeleteSupplyHuntScan(w http.ResponseWriter, r *http.Request) {
	eventID, moduleID, scanID := r.PathValue("eventID"), r.PathValue("moduleID"), r.PathValue("scanID")
	unlock := lockSupplyHunt(moduleID)
	defer unlock()

	module, err := h.supplyHuntModule(r)
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	st := decodeSupplyHuntState(module)
	teams := h.supplyHuntTeams(r.Context(), eventID, st)

	removed := false
	next := make([]models.SupplyHuntScan, 0, len(st.Scans))
	for _, s := range st.Scans {
		if s.ID == scanID {
			removed = true
			continue
		}
		next = append(next, s)
	}
	if !removed {
		http.Error(w, "Scan not found", http.StatusNotFound)
		return
	}
	st.Scans = next
	if err := h.deps.Modules.UpdateData(r.Context(), eventID, moduleID, map[string]any{"supplyHunt": st}); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams)
	writeJSON(w, map[string]any{
		"summaries": st.ComputeSummaries(teams),
		"scans":     st.Scans,
	})
}

func (h *Handler) UndoSupplyHuntScan(w http.ResponseWriter, r *http.Request) {
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	var input struct {
		TeamID string `json:"teamId"`
	}
	_ = decodeJSON(w, r, &input)
	teamID := strings.TrimSpace(input.TeamID)

	unlock := lockSupplyHunt(moduleID)
	defer unlock()

	module, err := h.supplyHuntModule(r)
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	st := decodeSupplyHuntState(module)
	teams := h.supplyHuntTeams(r.Context(), eventID, st)

	removeIdx := -1
	for i := len(st.Scans) - 1; i >= 0; i-- {
		if teamID == "" || st.Scans[i].TeamID == teamID {
			removeIdx = i
			break
		}
	}
	if removeIdx < 0 {
		http.Error(w, "No scans to undo", http.StatusNotFound)
		return
	}
	removed := st.Scans[removeIdx]
	st.Scans = append(st.Scans[:removeIdx], st.Scans[removeIdx+1:]...)
	if err := h.deps.Modules.UpdateData(r.Context(), eventID, moduleID, map[string]any{"supplyHunt": st}); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams)
	writeJSON(w, map[string]any{
		"removed":   removed,
		"summaries": st.ComputeSummaries(teams),
		"scans":     st.Scans,
	})
}

func (h *Handler) UpdateSupplyHuntSettings(w http.ResponseWriter, r *http.Request) {
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	var input struct {
		Scoring       *models.SupplyHuntScoring      `json:"scoring"`
		RoleSchedule  *[]models.SupplyHuntRoleRule   `json:"roleSchedule"`
		RoleOverride  *models.SupplyHuntRoleOverride `json:"roleOverride"`
		ClearOverride bool                           `json:"clearOverride"`
		ProjectorMode *string                        `json:"projectorMode"`
		CustomTeams   *[]models.SupplyHuntTeam       `json:"customTeams"`
		LoadPreset    int                            `json:"loadPresetQuestions"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}

	unlock := lockSupplyHunt(moduleID)
	defer unlock()

	module, err := h.supplyHuntModule(r)
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	st := decodeSupplyHuntState(module)

	if input.Scoring != nil {
		if input.Scoring.ValidPoints < 0 || input.Scoring.DistortedPenalty < 0 || input.Scoring.QuotePenalty < 0 {
			http.Error(w, "Scoring values cannot be negative", http.StatusBadRequest)
			return
		}
		st.Scoring = *input.Scoring
	}
	if input.RoleSchedule != nil {
		clean := make([]models.SupplyHuntRoleRule, 0, len(*input.RoleSchedule))
		for i, rule := range *input.RoleSchedule {
			if rule.FromQuestion < 1 {
				rule.FromQuestion = 1
			}
			if rule.ID == "" {
				rule.ID = fmt.Sprintf("r%d", i+1)
			}
			roles := make([]string, 0, len(rule.Roles))
			for _, roleName := range rule.Roles {
				if trimmed := strings.TrimSpace(roleName); trimmed != "" {
					roles = append(roles, trimmed)
				}
			}
			rule.Roles = roles
			rule.Label = strings.TrimSpace(rule.Label)
			if len(rule.Roles) == 0 && rule.Label == "" {
				continue
			}
			clean = append(clean, rule)
		}
		st.RoleSchedule = clean
	}
	if input.ClearOverride {
		st.RoleOverride = nil
	} else if input.RoleOverride != nil {
		if !input.RoleOverride.Active {
			st.RoleOverride = nil
		} else {
			roles := make([]string, 0, len(input.RoleOverride.Roles))
			for _, rn := range input.RoleOverride.Roles {
				if trimmed := strings.TrimSpace(rn); trimmed != "" {
					roles = append(roles, trimmed)
				}
			}
			st.RoleOverride = &models.SupplyHuntRoleOverride{
				Active: true,
				Roles:  roles,
				Label:  strings.TrimSpace(input.RoleOverride.Label),
			}
		}
	}
	if input.ProjectorMode != nil {
		mode := strings.TrimSpace(*input.ProjectorMode)
		if mode != models.SupplyHuntProjectorQuiz && mode != models.SupplyHuntProjectorAudit {
			http.Error(w, "Invalid projectorMode", http.StatusBadRequest)
			return
		}
		st.ProjectorMode = mode
	}
	if input.CustomTeams != nil {
		cleanTeams := make([]models.SupplyHuntTeam, 0, len(*input.CustomTeams))
		for _, t := range *input.CustomTeams {
			name := strings.TrimSpace(t.Name)
			if name == "" {
				continue
			}
			id := strings.TrimSpace(t.ID)
			if id == "" {
				id = utils.NewID()
			}
			cleanTeams = append(cleanTeams, models.SupplyHuntTeam{
				ID:    id,
				Name:  name,
				Color: strings.TrimSpace(t.Color),
			})
		}
		st.CustomTeams = cleanTeams
	}

	patch := map[string]any{"supplyHunt": st}
	if input.LoadPreset == 60 || input.LoadPreset == 80 {
		qs, qErr := supplyhunt.DefaultQuestions(input.LoadPreset)
		if qErr != nil {
			writeRequestError(w, qErr, http.StatusInternalServerError)
			return
		}
		patch["questions"] = qs
		patch["autoAdvance"] = true
	}

	if err := h.deps.Modules.UpdateData(r.Context(), eventID, moduleID, patch); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	teams := h.supplyHuntTeams(r.Context(), eventID, st)
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams)
	payload := h.buildSupplyHuntPublicPayload(eventID, moduleID, st, teams)
	payload["teams"] = teams
	payload["customTeams"] = st.CustomTeams
	payload["scans"] = st.Scans
	writeJSON(w, payload)
}

func (h *Handler) PublishSupplyHuntScores(w http.ResponseWriter, r *http.Request) {
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	unlock := lockSupplyHunt(moduleID)
	defer unlock()

	module, err := h.supplyHuntModule(r)
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	st := decodeSupplyHuntState(module)
	teams := h.supplyHuntTeams(r.Context(), eventID, st)
	summaries := st.ComputeSummaries(teams)

	if h.deps.DB == nil {
		http.Error(w, "Score storage unavailable", http.StatusServiceUnavailable)
		return
	}
	now := time.Now().UTC()
	entries := make([]models.ScoreEntry, 0, len(summaries))
	for _, row := range summaries {
		entries = append(entries, models.ScoreEntry{
			ID:        fmt.Sprintf("supply_hunt:%s:%s:team:%s", eventID, moduleID, row.TeamID),
			EventID:   eventID,
			ModuleID:  moduleID,
			TeamID:    row.TeamID,
			Category:  models.ScoreCategoryBase,
			Points:    float64(row.Score),
			Reason:    fmt.Sprintf("Охота за припасами (%d верных, %d искажённых, %d цитат)", row.ValidCount, row.DistortedCount, row.QuoteCount),
			CreatedAt: now,
		})
	}
	// Team mode: also credit each team member (union of scan-time recipient
	// snapshots, falling back to the source roster at publish time).
	if teamCfg, enabled := services.ParseTeamMode(module.Data); enabled && h.deps.DB != nil {
		membersByTeam := map[string][]string{}
		seenByTeam := map[string]map[string]bool{}
		addMember := func(teamID, participantID string) {
			if participantID == "" {
				return
			}
			if seenByTeam[teamID] == nil {
				seenByTeam[teamID] = map[string]bool{}
			}
			if !seenByTeam[teamID][participantID] {
				seenByTeam[teamID][participantID] = true
				membersByTeam[teamID] = append(membersByTeam[teamID], participantID)
			}
		}
		for _, scan := range st.Scans {
			for _, pid := range scan.Recipients {
				addMember(scan.TeamID, pid)
			}
		}
		if activity, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), eventID, teamCfg.SourceModuleID); err == nil && activity != nil {
			for _, team := range activity.Teams {
				if len(membersByTeam[team.ID]) == 0 {
					for _, entrant := range activity.Entrants {
						if entrant.TeamID == team.ID {
							addMember(team.ID, entrant.ParticipantID)
						}
					}
				}
			}
		}
		for _, row := range summaries {
			category := models.ScoreCategoryBase
			if row.Score < 0 {
				category = models.ScoreCategoryPenalty
			}
			for _, pid := range membersByTeam[row.TeamID] {
				entries = append(entries, models.ScoreEntry{
					ID:            fmt.Sprintf("supply_hunt:%s:%s:member:%s", eventID, moduleID, pid),
					EventID:       eventID,
					ModuleID:      moduleID,
					ParticipantID: pid,
					TeamID:        row.TeamID,
					Category:      category,
					Points:        float64(row.Score),
					Reason:        "Охота за припасами: командный счёт",
					CreatedAt:     now,
				})
			}
		}
	}
	// Replace atomically so rows for teams/members removed since a previous
	// publish do not linger in event totals.
	prefix := fmt.Sprintf("supply_hunt:%s:%s:", eventID, moduleID)
	if err := h.deps.DB.ReplaceModuleScoreEntriesByPrefix(r.Context(), eventID, moduleID, prefix, entries); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	st.ScoresPublished = true
	st.ScoresPublishedAt = &now
	if err := h.deps.Modules.UpdateData(r.Context(), eventID, moduleID, map[string]any{"supplyHunt": st}); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams)
	writeJSON(w, map[string]any{
		"published":   true,
		"publishedAt": now,
		"summaries":   summaries,
	})
}

func (h *Handler) ResetSupplyHuntScans(w http.ResponseWriter, r *http.Request) {
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	unlock := lockSupplyHunt(moduleID)
	defer unlock()

	module, err := h.supplyHuntModule(r)
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	// Remove previously published score rows first so a reset cannot leave
	// stale points in event totals after the scans are gone.
	if h.deps.DB != nil {
		prefix := fmt.Sprintf("supply_hunt:%s:%s:", eventID, moduleID)
		if err := h.deps.DB.ReplaceModuleScoreEntriesByPrefix(r.Context(), eventID, moduleID, prefix, nil); err != nil {
			writeRequestError(w, err, http.StatusInternalServerError)
			return
		}
	}
	st := decodeSupplyHuntState(module)
	st.Scans = []models.SupplyHuntScan{}
	st.ScoresPublished = false
	st.ScoresPublishedAt = nil
	if err := h.deps.Modules.UpdateData(r.Context(), eventID, moduleID, map[string]any{"supplyHunt": st}); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	teams := h.supplyHuntTeams(r.Context(), eventID, st)
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams)
	writeJSON(w, map[string]any{
		"summaries": st.ComputeSummaries(teams),
		"scans":     st.Scans,
	})
}

func (h *Handler) PauseSupplyHuntQuiz(w http.ResponseWriter, r *http.Request) {
	if h.deps.QuizHub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	if _, err := h.supplyHuntModule(r); err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	paused, err := h.deps.QuizHub.PauseQuizSession(moduleID, eventID)
	if err != nil {
		if errors.Is(err, hub.ErrQuizNotActive) || errors.Is(err, hub.ErrQuizEventMismatch) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"paused": paused})
}

func (h *Handler) ResumeSupplyHuntQuiz(w http.ResponseWriter, r *http.Request) {
	if h.deps.QuizHub == nil {
		http.Error(w, "Quiz hub not initialized", http.StatusInternalServerError)
		return
	}
	if _, err := h.supplyHuntModule(r); err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Supply Hunt module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	resumed, err := h.deps.QuizHub.ResumeQuizSession(moduleID, eventID)
	if err != nil {
		if errors.Is(err, hub.ErrQuizNotActive) || errors.Is(err, hub.ErrQuizEventMismatch) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"resumed": resumed})
}
