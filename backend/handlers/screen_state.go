package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
)

const screenSubscriberBuffer = 16

var (
	screenSubscribers = make(map[string][]chan models.ScreenStateEnvelope)
	screenSubMutex    = sync.Mutex{}
)

func wrapScreenState(state models.ScreenState, now time.Time) models.ScreenStateEnvelope {
	return models.ScreenStateEnvelope{
		ScreenState: state,
		ServerNow:   now.UTC().Format(time.RFC3339Nano),
	}
}

func notifyScreenSubscribers(eventID string, env models.ScreenStateEnvelope) {
	var evicted []chan models.ScreenStateEnvelope
	screenSubMutex.Lock()
	subs := screenSubscribers[eventID]
	kept := subs[:0]
	for _, ch := range subs {
		select {
		case ch <- env:
			kept = append(kept, ch)
		default:
			// Remove slow subscriber from the list BEFORE closing so
			// removeScreenSubscriber cannot double-close it.
			evicted = append(evicted, ch)
		}
	}
	if len(kept) == 0 {
		delete(screenSubscribers, eventID)
	} else {
		screenSubscribers[eventID] = kept
	}
	screenSubMutex.Unlock()

	for _, ch := range evicted {
		close(ch)
	}
}

func addScreenSubscriber(eventID string) chan models.ScreenStateEnvelope {
	ch := make(chan models.ScreenStateEnvelope, screenSubscriberBuffer)
	screenSubMutex.Lock()
	screenSubscribers[eventID] = append(screenSubscribers[eventID], ch)
	screenSubMutex.Unlock()
	return ch
}

func removeScreenSubscriber(eventID string, ch chan models.ScreenStateEnvelope) {
	screenSubMutex.Lock()
	subs := screenSubscribers[eventID]
	found := false
	for i, sub := range subs {
		if sub == ch {
			subs = append(subs[:i], subs[i+1:]...)
			if len(subs) == 0 {
				delete(screenSubscribers, eventID)
			} else {
				screenSubscribers[eventID] = subs
			}
			found = true
			break
		}
	}
	screenSubMutex.Unlock()
	if found {
		close(ch)
	}
}

func extractEventID(r *http.Request) (string, error) {
	id := r.PathValue("eventID")
	if id == "" {
		return "", errors.New("Invalid URL")
	}
	if _, err := uuid.Parse(id); err != nil {
		return "", errors.New("Invalid event ID")
	}
	return id, nil
}

func isValidScreenView(view string) bool {
	switch view {
	case "", "screensaver", "slide", "slides", "module", "timer", "welcome":
		return true
	default:
		return false
	}
}

type updateScreenStateRequest struct {
	models.ScreenState
	ExpectedVersion *int64 `json:"expectedVersion,omitempty"`
	DismissTimer    bool   `json:"dismissTimer,omitempty"`
}

func (h *Handler) broadcastScreenState(eventID string, state models.ScreenState, now time.Time) {
	env := wrapScreenState(state, now)
	notifyScreenSubscribers(eventID, env)
	if h.deps.QuizHub != nil {
		h.deps.QuizHub.BroadcastScreenState(eventID, env)
	}
}

func (h *Handler) GetScreenState(w http.ResponseWriter, r *http.Request) {
	id, err := extractEventID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	lookupEvent := h.getEvent
	if lookupEvent == nil {
		if h.deps.DB == nil {
			http.Error(w, "Storage unavailable", http.StatusServiceUnavailable)
			return
		}
		lookupEvent = h.deps.DB.GetEvent
	}

	event, err := lookupEvent(r.Context(), id)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	state := models.ScreenState{CurrentView: "screensaver"}
	if event.ScreenState != nil {
		state = *event.ScreenState
		if state.CurrentView == "" {
			state.CurrentView = "screensaver"
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(wrapScreenState(state, time.Now()))
}

func (h *Handler) UpdateScreenState(w http.ResponseWriter, r *http.Request) {
	id, err := extractEventID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req updateScreenStateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if !isValidScreenView(req.CurrentView) {
		http.Error(w, "Invalid currentView", http.StatusBadRequest)
		return
	}

	now := time.Now().UTC()
	var versionConflict bool
	next, err := h.deps.DB.MutateScreenState(r.Context(), id, func(current models.ScreenState) (models.ScreenState, error) {
		if req.ExpectedVersion != nil && current.Version != *req.ExpectedVersion {
			versionConflict = true
			return current, postgres.ErrConflict
		}

		// Preserve activeTimer when legacy callers (e.g., ScreenManagerScreen)
		// push a slide without explicitly dismissing the timer.
		if current.CurrentView == "timer" && current.ActiveTimer != nil && req.CurrentView != "timer" && !req.DismissTimer {
			updated := current
			updated.PreviousState = &models.ScreenSnapshot{
				CurrentView:    req.CurrentView,
				CustomText:     req.CustomText,
				ShowWelcomeQR:  req.ShowWelcomeQR,
				ActiveModuleID: req.ActiveModuleID,
				ActiveSlide:    req.ActiveSlide,
			}
			updated.Version = current.Version + 1
			return updated, nil
		}

		out := req.ScreenState
		if out.CurrentView == "" {
			out.CurrentView = "screensaver"
		}
		if req.DismissTimer {
			out.ActiveTimer = nil
			out.PreviousState = nil
		}
		out.Version = current.Version + 1
		return out, nil
	})
	if versionConflict {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(wrapScreenState(next, now))
		return
	}
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	invalidateEventCache(id)
	h.broadcastScreenState(id, next, now)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(wrapScreenState(next, now))
}

func (h *Handler) ScreenStream(w http.ResponseWriter, r *http.Request) {
	eventID, err := extractEventID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	lookupEvent := h.getEvent
	if lookupEvent == nil {
		if h.deps.DB == nil {
			http.Error(w, "Storage unavailable", http.StatusServiceUnavailable)
			return
		}
		lookupEvent = h.deps.DB.GetEvent
	}
	event, err := lookupEvent(r.Context(), eventID)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported!", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch := addScreenSubscriber(eventID)
	defer removeScreenSubscriber(eventID, ch)

	state := models.ScreenState{CurrentView: "screensaver"}
	if event.ScreenState != nil {
		state = *event.ScreenState
		if state.CurrentView == "" {
			state.CurrentView = "screensaver"
		}
	}
	data, _ := json.Marshal(wrapScreenState(state, time.Now()))
	fmt.Fprintf(w, "data: %s\n\n", data)
	flusher.Flush()

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case env, ok := <-ch:
			if !ok {
				return
			}
			data, _ := json.Marshal(env)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}
