package handlers

import (
	"errors"
	"net/http"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/models"
)

func (h *Handler) currentUser(r *http.Request) (auth.User, bool) {
	if h.resolveUser != nil {
		return h.resolveUser(r)
	}
	if h.deps.Auth == nil || h.deps.Auth.Token(r) == "" {
		return auth.User{}, false
	}
	_, user, err := h.deps.Auth.Current(r)
	if err != nil || user.Status != "active" {
		return auth.User{}, false
	}
	return user, true
}

// hasRole reports whether the request's session holder is an active user with
// at least minRole in the global hierarchy. An empty minRole is a public route
// and always passes.
func (h *Handler) hasRole(r *http.Request, minRole string) bool {
	if minRole == "" {
		return true
	}
	user, ok := h.currentUser(r)
	return ok && auth.HasRole(user.Role, minRole)
}

func (h *Handler) isAdmin(r *http.Request) bool {
	return h.hasRole(r, auth.RoleAdmin)
}

func (h *Handler) isHost(r *http.Request) bool {
	return h.hasRole(r, auth.RoleHost)
}

func canUserManageEvent(user auth.User, event *models.Event) bool {
	if auth.HasRole(user.Role, auth.RoleAdmin) {
		return true
	}
	return user.ID != "" && event != nil && event.OwnerUserID != "" && event.OwnerUserID == user.ID
}

func (h *Handler) canManageEvent(r *http.Request, event *models.Event) bool {
	user, ok := h.currentUser(r)
	if !ok {
		return false
	}
	return canUserManageEvent(user, event)
}

func (h *Handler) canManageEventByID(r *http.Request, eventID string) bool {
	user, ok := h.currentUser(r)
	if !ok {
		return false
	}
	if auth.HasRole(user.Role, auth.RoleAdmin) {
		return true
	}
	if eventID == "" || h.deps.Events == nil {
		return false
	}
	event, err := h.deps.Events.Get(r.Context(), eventID)
	if err != nil {
		return false
	}
	return canUserManageEvent(user, event)
}

// RequireRole wraps next so only active users holding minRole reach it.
func (h *Handler) RequireRole(minRole string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.deps.Auth == nil {
			http.Error(w, "Authentication unavailable", http.StatusServiceUnavailable)
			return
		}
		if _, _, ok := h.deps.Auth.AuthorizeRole(w, r, minRole); !ok {
			return
		}
		next(w, r)
	}
}

// RequireEventAccess enforces that non-admin users may only manage events they own.
func (h *Handler) RequireEventAccess(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := h.currentUser(r)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if auth.HasRole(user.Role, auth.RoleAdmin) {
			next(w, r)
			return
		}
		eventID := r.PathValue("eventID")
		if eventID == "" {
			http.Error(w, "Event ID required", http.StatusBadRequest)
			return
		}
		if h.deps.Events == nil {
			http.Error(w, "Event service unavailable", http.StatusServiceUnavailable)
			return
		}
		event, err := h.deps.Events.Get(r.Context(), eventID)
		if err != nil {
			if errors.Is(err, database.ErrNotFound) {
				http.Error(w, "Event not found", http.StatusNotFound)
			} else {
				writeRequestError(w, err, http.StatusInternalServerError)
			}
			return
		}
		if !canUserManageEvent(user, event) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// RequireSessionAccess enforces that non-admin users may only access sessions of events they own.
func (h *Handler) RequireSessionAccess(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := h.currentUser(r)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if auth.HasRole(user.Role, auth.RoleAdmin) {
			next(w, r)
			return
		}
		sessionID := r.PathValue("sessionID")
		if sessionID == "" {
			http.Error(w, "Session ID required", http.StatusBadRequest)
			return
		}
		if h.deps.Sessions == nil || h.deps.Events == nil {
			http.Error(w, "Session service unavailable", http.StatusServiceUnavailable)
			return
		}
		sess, err := h.deps.Sessions.GetSession(r.Context(), sessionID)
		if err != nil {
			if errors.Is(err, database.ErrNotFound) {
				http.Error(w, "Session not found", http.StatusNotFound)
			} else {
				writeRequestError(w, err, http.StatusInternalServerError)
			}
			return
		}
		event, err := h.deps.Events.Get(r.Context(), sess.EventID)
		if err != nil {
			if errors.Is(err, database.ErrNotFound) {
				http.Error(w, "Event not found", http.StatusNotFound)
			} else {
				writeRequestError(w, err, http.StatusInternalServerError)
			}
			return
		}
		if !canUserManageEvent(user, event) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// VerifyAuth keeps the legacy admin-or-above gate for external callers.
func (h *Handler) VerifyAuth(next http.HandlerFunc) http.HandlerFunc {
	return h.RequireRole(auth.RoleAdmin, next)
}
