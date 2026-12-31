package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/services"
	"github.com/user/go-expo-sample/backend/utils"
)

const maxTemplatesPerImport = 50

func (h *Handler) resolveTemplatesForImport(r *http.Request, templateIDs []string) ([]*models.Template, int, string) {
	if len(templateIDs) > maxTemplatesPerImport {
		return nil, http.StatusBadRequest, fmt.Sprintf("At most %d templates can be imported at once", maxTemplatesPerImport)
	}
	if len(templateIDs) == 0 {
		return nil, 0, ""
	}
	if h.deps.Templates == nil {
		return nil, http.StatusInternalServerError, "Template service unavailable"
	}

	user, hasUser := h.currentUser(r)
	resolved := make([]*models.Template, 0, len(templateIDs))
	for _, rawID := range templateIDs {
		id := strings.TrimSpace(rawID)
		if id == "" {
			return nil, http.StatusBadRequest, "Template ID cannot be empty"
		}
		tpl, err := h.deps.Templates.GetByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return nil, http.StatusNotFound, "Template not found"
			}
			return nil, http.StatusInternalServerError, "Failed to load template"
		}
		if hasUser && !canUserReadTemplate(user, tpl) {
			return nil, http.StatusForbidden, "Forbidden"
		}
		if !services.IsImportableTemplateType(tpl.ModuleType) {
			return nil, http.StatusBadRequest, "Template type cannot be imported into an event"
		}
		if err := validateQuizRangesData(tpl.Data); err != nil {
			return nil, http.StatusBadRequest, err.Error()
		}
		resolved = append(resolved, tpl)
	}
	return resolved, 0, ""
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		models.Event
		TemplateIDs []string `json:"templateIds"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}

	event := req.Event
	if strings.HasPrefix(strings.TrimSpace(event.Name), BenchmarkEventPrefix) {
		http.Error(w, "Event name prefix [LOADTEST] is reserved for benchmark sandboxes", http.StatusBadRequest)
		return
	}
	var userID string
	if user, ok := h.currentUser(r); ok {
		event.OwnerUserID = user.ID
		userID = user.ID
	}
	if !enforceUserCreationRateLimit(w, r, userID, "event_create", 20, time.Minute) {
		return
	}
	event.Kind = models.EventKindEvent

	var templates []*models.Template
	if len(req.TemplateIDs) > 0 {
		var status int
		var msg string
		templates, status, msg = h.resolveTemplatesForImport(r, req.TemplateIDs)
		if status != 0 {
			http.Error(w, msg, status)
			return
		}
	}

	var err error
	if len(templates) > 0 {
		err = h.deps.Events.CreateWithTemplates(r.Context(), &event, templates)
	} else {
		err = h.deps.Events.Create(r.Context(), &event)
	}
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	eventsListCache.Delete(eventsListCacheKey)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	utils.DebugLog("CreateEvent: Created event %s with %d modules", event.ID, len(event.Modules))
	json.NewEncoder(w).Encode(event)
}

func (h *Handler) GetEvents(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		kind = models.EventKindEvent
	} else if kind == "all" {
		kind = ""
	}
	activeOnly := r.URL.Query().Get("activeOnly") == "true"

	filter := postgres.EventListFilter{
		Kind:       kind,
		ActiveOnly: activeOnly,
	}

	if user, ok := h.currentUser(r); ok {
		scope := r.URL.Query().Get("scope")
		if !auth.HasRole(user.Role, auth.RoleAdmin) || scope == "mine" {
			filter.OwnerUserID = user.ID
		}
	}

	events, err := h.deps.Events.ListFiltered(r.Context(), filter)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(events)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Write(data)
}

func (h *Handler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("eventID")
	if id == "" {
		http.Error(w, "ID required", http.StatusBadRequest)
		return
	}

	userID := r.URL.Query().Get("userId")
	if len(userID) > 120 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	eventService := h.deps.Events
	event, err := eventService.Get(r.Context(), id)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	// Only admins or the event's owner receive the full event payload
	// (questions and secrets included); everyone else gets the public projection.
	privileged := h.canManageEvent(r, event)
	cacheResponse := !privileged
	w.Header().Set("Cache-Control", "private, no-store")
	cacheKey := eventCacheKey(id, userID)
	if cached, ok := eventResponseCache.Get(cacheKey); ok && !privileged {
		w.Header().Set("Content-Type", "application/json")
		w.Write(cached)
		return
	}

	response := EventWithStatus{
		Event: *event,
	}
	if !privileged {
		response.Event = publicEvent(*event)
	}

	if userID != "" {
		participant, points, err := eventService.ParticipantStatus(r.Context(), id, userID)
		if err == nil {
			status := &ParticipantStatusResponse{
				DisplayName: participant.DisplayName, TotalPoints: points,
			}
			if team, teamCacheable, teamErr := h.resolveParticipantTeam(r.Context(), event, userID); teamErr == nil {
				status.Team = team
				if !teamCacheable {
					cacheResponse = false
				}
			} else {
				log.Printf("GetEvent: failed to resolve team status for event %s: %v", id, teamErr)
				cacheResponse = false
			}
			if h.deps.DB != nil {
				if relink, relinkErr := h.deps.DB.GetPendingParticipantRelink(r.Context(), id, userID); relinkErr == nil && relink != nil {
					status.Relink = &ParticipantRelinkHint{
						RelinkID:          relink.RelinkID,
						TargetDisplayName: relink.TargetDisplayName,
					}
					cacheResponse = false
				} else if relinkErr != nil && !errors.Is(relinkErr, database.ErrNotFound) {
					log.Printf("GetEvent: failed to check pending relink for event %s: %v", id, relinkErr)
					cacheResponse = false
				}
			}
			response.ParticipantStatus = status
		} else {
			cacheResponse = false
		}
	}

	data, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
	if cacheResponse {
		eventResponseCache.Set(cacheKey, data)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (h *Handler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("eventID")
	if id == "" {
		http.Error(w, "ID required", http.StatusBadRequest)
		return
	}

	var event models.Event
	if err := decodeJSON(w, r, &event); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if strings.HasPrefix(strings.TrimSpace(event.Name), BenchmarkEventPrefix) {
		http.Error(w, "Event name prefix [LOADTEST] is reserved for benchmark sandboxes", http.StatusBadRequest)
		return
	}
	if !h.isAdmin(r) {
		event.OwnerUserID = ""
	}

	if err := h.deps.Events.Update(r.Context(), id, &event); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	invalidateEventCache(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Event updated"})
}

func (h *Handler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("eventID")
	if id == "" {
		http.Error(w, "ID required", http.StatusBadRequest)
		return
	}

	mediaAccessMu.Lock()
	defer mediaAccessMu.Unlock()
	var moduleIDs []string
	if h.deps.QuizHub != nil {
		event, err := h.deps.Events.Get(r.Context(), id)
		if err != nil {
			writeRequestError(w, err, http.StatusInternalServerError)
			return
		}
		for _, module := range event.Modules {
			moduleIDs = append(moduleIDs, module.ID)
		}
	}
	if err := h.deps.Events.Delete(r.Context(), id); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if h.deps.QuizHub != nil {
		h.deps.QuizHub.ForgetEventSessions(id, moduleIDs)
	}
	mediaMemoryCache.Clear()
	invalidateEventCache(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Event deleted"})
}

func (h *Handler) ConnectToEvent(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Pin string `json:"pin"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}

	event, err := h.deps.Events.FindByPIN(r.Context(), input.Pin)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	if !event.IsActive {
		http.Error(w, "Event is not active", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(publicEvent(*event))
}

func (h *Handler) UpdateEventStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("eventID")
	if id == "" {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	var input struct {
		IsActive bool `json:"isActive"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}

	if err := h.deps.Events.SetStatus(r.Context(), id, input.IsActive); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	invalidateEventCache(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Event status updated"})
}
