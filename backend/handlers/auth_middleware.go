package handlers

import (
	"net/http"

	"github.com/user/go-expo-sample/backend/auth"
)

// hasRole reports whether the request's session holder is an active user with
// at least minRole in the global hierarchy. An empty minRole is a public route
// and always passes.
func (h *Handler) hasRole(r *http.Request, minRole string) bool {
	if minRole == "" {
		return true
	}
	if h.deps.Auth == nil || h.deps.Auth.Token(r) == "" {
		return false
	}
	_, user, err := h.deps.Auth.Current(r)
	return err == nil && user.Status == "active" && auth.HasRole(user.Role, minRole)
}

func (h *Handler) isAdmin(r *http.Request) bool {
	return h.hasRole(r, auth.RoleAdmin)
}

func (h *Handler) isHost(r *http.Request) bool {
	return h.hasRole(r, auth.RoleHost)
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

// VerifyAuth keeps the legacy admin-or-above gate for external callers.
func (h *Handler) VerifyAuth(next http.HandlerFunc) http.HandlerFunc {
	return h.RequireRole(auth.RoleAdmin, next)
}
