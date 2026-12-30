package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/utils"
)

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var event models.Event
	if err := decodeJSON(w, r, &event); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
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

	if err := h.deps.Events.Create(r.Context(), &event); err != nil {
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
