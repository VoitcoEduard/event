package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/services"
)

type QuickGameSummary struct {
	EventID          string            `json:"eventId"`
	ModuleID         string            `json:"moduleId"`
	ModuleType       models.ModuleType `json:"moduleType"`
	Name             string            `json:"name"`
	Pin              string            `json:"pin"`
	SourceTemplateID string            `json:"sourceTemplateId,omitempty"`
	CreatedAt        time.Time         `json:"createdAt"`
	HostURL          string            `json:"hostUrl"`
	ProjectorURL     string            `json:"projectorUrl"`
	JoinURL          string            `json:"joinUrl"`
}

func isPlayableQuickGameType(moduleType models.ModuleType) bool {
	return moduleType == models.ModuleTypeQuiz || moduleType == models.ModuleTypeWrongPictures
}

func quickGameSummaryFromEvent(event *models.Event) QuickGameSummary {
	if event == nil {
		return QuickGameSummary{}
	}
	var moduleID string
	var moduleType models.ModuleType
	if len(event.Modules) > 0 {
		moduleID = event.Modules[0].ID
		moduleType = event.Modules[0].Type
	}
	return QuickGameSummary{
		EventID:          event.ID,
		ModuleID:         moduleID,
		ModuleType:       moduleType,
		Name:             event.Name,
		Pin:              event.Pin,
		SourceTemplateID: event.SourceTemplateID,
		CreatedAt:        event.CreatedAt,
		HostURL:          "/games/live/" + event.ID + "/" + moduleID + "/host",
		ProjectorURL:     "/projector/" + event.ID,
		JoinURL:          "/?pin=" + event.Pin,
	}
}

func (h *Handler) LaunchQuickGame(w http.ResponseWriter, r *http.Request) {
	templateID := r.PathValue("templateID")
	if templateID == "" {
		http.Error(w, "Template ID required", http.StatusBadRequest)
		return
	}
	user, ok := h.currentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	tpl, err := h.deps.Templates.GetByID(r.Context(), templateID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Template not found", http.StatusNotFound)
		} else {
			writeRequestError(w, err, http.StatusInternalServerError)
		}
		return
	}
	if !canUserReadTemplate(user, tpl) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if !isPlayableQuickGameType(tpl.ModuleType) {
		http.Error(w, "Template type cannot be launched as a quick game", http.StatusBadRequest)
		return
	}
	if !enforceUserCreationRateLimit(w, r, user.ID, "quick_game_launch", 20, time.Minute) {
		return
	}
	if !h.enforceGameStartCapacity(w) {
		return
	}

	event, err := h.deps.Events.CreateQuickGame(r.Context(), user.ID, tpl)
	if err != nil {
		if errors.Is(err, services.ErrTemplateEmpty) {
			http.Error(w, "Template has no questions", http.StatusBadRequest)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(quickGameSummaryFromEvent(event))
}

func (h *Handler) ListActiveQuickGames(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	filter := postgres.EventListFilter{
		Kind:       models.EventKindQuickGame,
		ActiveOnly: true,
	}
	scope := r.URL.Query().Get("scope")
	if !auth.HasRole(user.Role, auth.RoleAdmin) || scope == "mine" {
		filter.OwnerUserID = user.ID
	}

	events, err := h.deps.Events.ListFiltered(r.Context(), filter)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	out := make([]QuickGameSummary, 0, len(events))
	for i := range events {
		if len(events[i].Modules) == 0 {
			continue
		}
		out = append(out, quickGameSummaryFromEvent(&events[i]))
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	_ = json.NewEncoder(w).Encode(out)
}

func (h *Handler) EndQuickGame(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("eventID")
	if eventID == "" {
		http.Error(w, "Event ID required", http.StatusBadRequest)
		return
	}
	user, ok := h.currentUser(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	event, err := h.deps.Events.Get(r.Context(), eventID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Game not found", http.StatusNotFound)
		} else {
			writeRequestError(w, err, http.StatusInternalServerError)
		}
		return
	}
	if event.Kind != models.EventKindQuickGame {
		http.Error(w, "Not a quick game", http.StatusBadRequest)
		return
	}
	if !canUserManageEvent(user, event) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if err := h.deps.Events.SetStatus(r.Context(), event.ID, false); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if h.deps.QuizHub != nil {
		moduleIDs := make([]string, 0, len(event.Modules))
		for _, m := range event.Modules {
			moduleIDs = append(moduleIDs, m.ID)
		}
		h.deps.QuizHub.ForgetEventSessions(event.ID, moduleIDs)
	}
	invalidateEventCache(event.ID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Quick game ended"})
}
