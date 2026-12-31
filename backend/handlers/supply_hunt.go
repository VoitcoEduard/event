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
	supplyhunt.StripRemovedRoles(&parsed)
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

func (h *Handler) supplyHuntTeams(ctx context.Context, eventID string, st models.SupplyHuntState, sourceModuleID string) []models.SupplyHuntTeam {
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
			// When team mode points at a specific source Teams module, list its
			// enabled teams first so team summaries match the linked roster.
			if sourceModuleID != "" {
				for _, a := range activities {
					if a.ModuleID != sourceModuleID {
						continue
					}
					for _, t := range a.Teams {
						if t.Disabled {
							continue
						}
						add(models.SupplyHuntTeam{ID: t.ID, Name: t.Name, Color: t.Color})
					}
				}
			}
			for _, a := range activities {
				if sourceModuleID != "" && a.ModuleID == sourceModuleID {
					continue
				}
				for _, t := range a.Teams {
					if t.Disabled {
						continue
					}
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

func (h *Handler) supplyHuntAvailableTeamSources(ctx context.Context, eventID, moduleID string) []map[string]string {
	out := []map[string]string{}
	if h.deps.Events == nil {
		return out
	}
	event, err := h.deps.Events.Get(ctx, eventID)
	if err != nil || event == nil {
		return out
	}
	for _, mod := range event.Modules {
		if mod.ID == moduleID {
			break
		}
		if mod.Type == models.ModuleTypeTeams {
			out = append(out, map[string]string{
				"id":   mod.ID,
				"name": mod.Name,
			})
		}
	}
	return out
}

func publicSupplyHuntScan(scan models.SupplyHuntScan) models.SupplyHuntScan {
	scan.Recipients = nil
	return scan
}

func teamPublicSupplyHuntScans(scans []models.SupplyHuntScan, teamID string) []models.SupplyHuntScan {
	out := make([]models.SupplyHuntScan, 0)
	for _, s := range scans {
		if s.TeamID == teamID {
			out = append(out, publicSupplyHuntScan(s))
		}
	}
	return out
}

func teamSummaryForID(summaries []models.SupplyHuntTeamSummary, teamID, teamName, teamColor string) models.SupplyHuntTeamSummary {
	for _, row := range summaries {
		if row.TeamID == teamID {
			return row
		}
	}
	return models.SupplyHuntTeamSummary{
		TeamID:    teamID,
		TeamName:  teamName,
		TeamColor: teamColor,
	}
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

func (h *Handler) buildSupplyHuntPublicPayload(eventID, moduleID string, st models.SupplyHuntState, teams []models.SupplyHuntTeam, teamCfg services.TeamModeConfig) map[string]any {
	currentIdx, paused := h.supplyHuntCurrentIndex(moduleID)
	activeRole := st.ResolveActiveRole(currentIdx)
	summaries := st.ComputeSummaries(teams)
	payload := map[string]any{
		"eventId":            eventID,
		"moduleId":           moduleID,
		"projectorMode":      st.ProjectorMode,
		"scoring":            st.Scoring,
		"roleSchedule":       st.RoleSchedule,
		"roleOverride":       st.RoleOverride,
		"activeRole":         activeRole,
		"currentIndex":       currentIdx,
		"paused":             paused,
		"summaries":          summaries,
		"scanCount":          len(st.Scans),
		"scoresPublished":    st.ScoresPublished,
		"scoresPublishedAt":  st.ScoresPublishedAt,
		"teamSourceModuleId": teamCfg.SourceModuleID,
		"teamRoleId":         teamCfg.RoleID,
	}
	return payload
}

func (h *Handler) broadcastSupplyHuntState(eventID, moduleID string, st models.SupplyHuntState, teams []models.SupplyHuntTeam, teamCfg services.TeamModeConfig) {
	invalidateEventCache(eventID)
	if h.deps.QuizHub == nil {
		return
	}
	msg := hub.ServerMessage{
		Type:    "supply_hunt:state",
		Payload: h.buildSupplyHuntPublicPayload(eventID, moduleID, st, teams, teamCfg),
	}
	h.deps.QuizHub.BroadcastToSessionOrEvent(moduleID, eventID, msg)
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
	teamCfg, _ := services.ParseTeamMode(module.Data)
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)
	payload := h.buildSupplyHuntPublicPayload(eventID, moduleID, st, teams, teamCfg)
	writeJSON(w, payload)
}

func (h *Handler) GetSupplyHuntPlayerScans(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	playerID := strings.TrimSpace(r.Header.Get("X-Teams-Player"))
	if playerID == "" || len(playerID) > 120 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "identity_required"})
		return
	}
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
	teamCfg, enabled := services.ParseTeamMode(module.Data)
	if !enabled || h.deps.DB == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "team_mode_disabled"})
		return
	}
	activity, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), eventID, teamCfg.SourceModuleID)
	if err != nil || activity == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "no_team"})
		return
	}
	rights, ok := services.ResolveTeamAnswerRightsForModule(activity, moduleID, playerID, teamCfg.RoleID)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "no_team"})
		return
	}
	st := decodeSupplyHuntState(module)
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)
	summaries := st.ComputeSummaries(teams)
	writeJSON(w, map[string]any{
		"teamId":        rights.TeamID,
		"teamName":      rights.TeamName,
		"teamColor":     rights.TeamColor,
		"isResponder":   rights.IsResponder,
		"responderName": rights.ResponderName,
		"summary":       teamSummaryForID(summaries, rights.TeamID, rights.TeamName, rights.TeamColor),
		"scans":         teamPublicSupplyHuntScans(st.Scans, rights.TeamID),
	})
}

func (h *Handler) PlayerScanSupplyHuntCard(w http.ResponseWriter, r *http.Request) {
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	playerID := strings.TrimSpace(r.Header.Get("X-Teams-Player"))
	if playerID == "" || len(playerID) > 120 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "identity_required", "message": "Не удалось определить участника"})
		return
	}
	var input struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	code := supplyhunt.NormalizeCode(input.Code)
	if len(code) != 3 {
		http.Error(w, "Card code must be 3 characters", http.StatusBadRequest)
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
	teamCfg, enabled := services.ParseTeamMode(module.Data)
	if !enabled || h.deps.DB == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "team_mode_disabled", "message": "Командный режим не включён"})
		return
	}
	activity, err := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), eventID, teamCfg.SourceModuleID)
	if err != nil || activity == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "no_team", "message": "Вы не состоите в команде"})
		return
	}
	rights, ok := services.ResolveTeamAnswerRightsForModule(activity, moduleID, playerID, teamCfg.RoleID)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "no_team", "message": "Вы не состоите в команде"})
		return
	}
	if rights.IsResponder {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error":   "is_responder",
			"message": "Вы отвечаете на викторину — карточки проверяют другие участники команды",
		})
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

	st := decodeSupplyHuntState(module)
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)

	for _, existing := range st.Scans {
		if existing.Code == code {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":     "duplicate_code",
				"code":      code,
				"isOwnTeam": existing.TeamID == rights.TeamID,
			})
			return
		}
	}

	scan := models.SupplyHuntScan{
		ID:           utils.NewID(),
		TeamID:       rights.TeamID,
		Recipients:   append([]string(nil), rights.MemberIDs...),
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
		ScannedBy:    rights.ParticipantName,
		CreatedAt:    time.Now().UTC(),
	}
	st.Scans = append(st.Scans, scan)
	if err := h.deps.Modules.UpdateData(r.Context(), eventID, moduleID, map[string]any{"supplyHunt": st}); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams, teamCfg)
	summaries := st.ComputeSummaries(teams)
	writeJSON(w, map[string]any{
		"scan":    publicSupplyHuntScan(scan),
		"summary": teamSummaryForID(summaries, rights.TeamID, rights.TeamName, rights.TeamColor),
		"scans":   teamPublicSupplyHuntScans(st.Scans, rights.TeamID),
	})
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
	teamCfg, _ := services.ParseTeamMode(module.Data)
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)
	meta, _ := supplyhunt.Meta()
	payload := h.buildSupplyHuntPublicPayload(eventID, moduleID, st, teams, teamCfg)
	payload["teams"] = teams
	payload["customTeams"] = st.CustomTeams
	payload["scans"] = st.Scans
	payload["catalog"] = meta
	payload["garrisonRoles"] = supplyhunt.GarrisonRoles
	payload["teamMode"] = map[string]string{
		"sourceModuleId": teamCfg.SourceModuleID,
		"roleId":         teamCfg.RoleID,
	}
	payload["availableTeamSources"] = h.supplyHuntAvailableTeamSources(r.Context(), eventID, moduleID)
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
	teamCfg, enabled := services.ParseTeamMode(module.Data)
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)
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
	if enabled && h.deps.DB != nil {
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
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams, teamCfg)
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
	teamCfg, _ := services.ParseTeamMode(module.Data)
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)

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
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams, teamCfg)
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
	teamCfg, _ := services.ParseTeamMode(module.Data)
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)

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
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams, teamCfg)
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
		TeamMode      *services.TeamModeConfig       `json:"teamMode"`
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

	supplyhunt.StripRemovedRoles(&st)
	patch := map[string]any{"supplyHunt": st}
	teamCfg, _ := services.ParseTeamMode(module.Data)
	if input.TeamMode != nil {
		nextCfg := services.TeamModeConfig{
			SourceModuleID: strings.TrimSpace(input.TeamMode.SourceModuleID),
			RoleID:         strings.TrimSpace(input.TeamMode.RoleID),
		}
		if nextCfg.Enabled() {
			event, evErr := h.deps.Events.Get(r.Context(), eventID)
			if evErr != nil || event == nil {
				http.Error(w, "Event not found", http.StatusNotFound)
				return
			}
			var extraRoles []models.TeamRole
			if nextCfg.RoleID != "" && h.deps.DB != nil {
				if act, actErr := database.NewTeamsActivityRepository(h.deps.DB).Get(r.Context(), eventID, nextCfg.SourceModuleID); actErr == nil && act != nil {
					extraRoles = act.Config.Roles
				}
			}
			if valErr := services.ValidateTeamModeWithRoles(event, moduleID, nextCfg, extraRoles); valErr != nil {
				http.Error(w, valErr.Error(), http.StatusBadRequest)
				return
			}
			patch["teamMode"] = nextCfg
		} else {
			patch["teamMode"] = nil
		}
		teamCfg = nextCfg
	}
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
	if input.TeamMode != nil && h.deps.QuizHub != nil {
		h.deps.QuizHub.SetSessionTeamMode(moduleID, teamCfg)
	}
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams, teamCfg)
	payload := h.buildSupplyHuntPublicPayload(eventID, moduleID, st, teams, teamCfg)
	payload["teams"] = teams
	payload["customTeams"] = st.CustomTeams
	payload["scans"] = st.Scans
	payload["teamMode"] = map[string]string{
		"sourceModuleId": teamCfg.SourceModuleID,
		"roleId":         teamCfg.RoleID,
	}
	payload["availableTeamSources"] = h.supplyHuntAvailableTeamSources(r.Context(), eventID, moduleID)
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
	teamCfg, enabled := services.ParseTeamMode(module.Data)
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)
	summaries := st.ComputeSummaries(teams)

	if h.deps.DB == nil {
		http.Error(w, "Score storage unavailable", http.StatusServiceUnavailable)
		return
	}
	now := time.Now().UTC()
	entries := make([]models.ScoreEntry, 0, len(summaries))
	for _, row := range summaries {
		category := models.ScoreCategoryBase
		if row.Score < 0 {
			category = models.ScoreCategoryPenalty
		}
		entries = append(entries, models.ScoreEntry{
			ID:        fmt.Sprintf("supply_hunt:%s:%s:team:%s", eventID, moduleID, row.TeamID),
			EventID:   eventID,
			ModuleID:  moduleID,
			TeamID:    row.TeamID,
			Category:  category,
			Points:    float64(row.Score),
			Reason:    fmt.Sprintf("Охота за припасами (%d верных, %d искажённых, %d цитат)", row.ValidCount, row.DistortedCount, row.QuoteCount),
			CreatedAt: now,
		})
	}
	// Team mode: also credit each team member (union of scan-time recipient
	// snapshots, falling back to the source roster at publish time).
	if enabled && h.deps.DB != nil {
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
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams, teamCfg)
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
	teamCfg, _ := services.ParseTeamMode(module.Data)
	teams := h.supplyHuntTeams(r.Context(), eventID, st, teamCfg.SourceModuleID)
	h.broadcastSupplyHuntState(eventID, moduleID, st, teams, teamCfg)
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
