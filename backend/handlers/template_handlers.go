package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/models"
)

func canUserReadTemplate(user auth.User, tpl *models.Template) bool {
	if tpl == nil {
		return false
	}
	if auth.HasRole(user.Role, auth.RoleAdmin) {
		return true
	}
	if tpl.Visibility == "" || tpl.Visibility == models.TemplateVisibilityPublic {
		return true
	}
	return user.ID != "" && tpl.OwnerUserID != "" && tpl.OwnerUserID == user.ID
}

func canUserModifyTemplate(user auth.User, tpl *models.Template) bool {
	if tpl == nil {
		return false
	}
	if auth.HasRole(user.Role, auth.RoleAdmin) {
		return true
	}
	return user.ID != "" &&
		tpl.Visibility == models.TemplateVisibilityPrivate &&
		tpl.OwnerUserID != "" &&
		tpl.OwnerUserID == user.ID &&
		isPlayableQuickGameType(tpl.ModuleType)
}

func cloneTemplateData(src map[string]any) map[string]any {
	if src == nil {
		return map[string]any{}
	}
	raw, err := json.Marshal(src)
	if err != nil {
		return map[string]any{}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil || out == nil {
		return map[string]any{}
	}
	return out
}

func (h *Handler) SaveTemplate(w http.ResponseWriter, r *http.Request) {
	var template models.Template
	if err := decodeJSON(w, r, &template); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}

	template.Name = strings.TrimSpace(template.Name)
	if template.Name == "" {
		http.Error(w, "Template name is required", http.StatusBadRequest)
		return
	}

	user, hasUser := h.currentUser(r)
	isAdmin := hasUser && auth.HasRole(user.Role, auth.RoleAdmin)
	if hasUser {
		template.OwnerUserID = user.ID
	}
	if isAdmin {
		if template.Visibility != models.TemplateVisibilityPrivate {
			template.Visibility = models.TemplateVisibilityPublic
		}
	} else {
		if !isPlayableQuickGameType(template.ModuleType) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		template.Visibility = models.TemplateVisibilityPrivate
		template.SoloConfig = nil
	}

	err := h.deps.Templates.Create(r.Context(), &template)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(template)
}

func (h *Handler) GetTemplates(w http.ResponseWriter, r *http.Request) {
	user, hasUser := h.currentUser(r)
	if !hasUser {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	isAdmin := auth.HasRole(user.Role, auth.RoleAdmin)

	templates, err := h.deps.Templates.ListForUser(r.Context(), user.ID, isAdmin)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	if !isAdmin {
		for i := range templates {
			templates[i].SoloConfig = nil
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	json.NewEncoder(w).Encode(templates)
}

func (h *Handler) DuplicateTemplate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("templateID")
	if id == "" {
		http.Error(w, "ID required", http.StatusBadRequest)
		return
	}
	user, hasUser := h.currentUser(r)
	if !hasUser {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	source, err := h.deps.Templates.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Template not found", http.StatusNotFound)
		} else {
			writeRequestError(w, err, http.StatusInternalServerError)
		}
		return
	}
	if !canUserReadTemplate(user, source) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if !auth.HasRole(user.Role, auth.RoleAdmin) && !isPlayableQuickGameType(source.ModuleType) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	var input struct {
		Name string `json:"name"`
	}
	if r.Body != nil {
		if err := decodeJSON(w, r, &input); err != nil && !errors.Is(err, io.EOF) {
			writeRequestError(w, err, http.StatusBadRequest)
			return
		}
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = source.Name
	}

	copyTpl := models.Template{
		Name:        name,
		Description: source.Description,
		ModuleType:  source.ModuleType,
		Data:        cloneTemplateData(source.Data),
		OwnerUserID: user.ID,
		Visibility:  models.TemplateVisibilityPrivate,
		SoloConfig:  nil,
	}
	if err := h.deps.Templates.Create(r.Context(), &copyTpl); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(copyTpl)
}

func (h *Handler) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("templateID")
	if id == "" {
		path := r.URL.Path
		prefix := "/templates/"
		if len(path) <= len(prefix) {
			http.Error(w, "ID required", http.StatusBadRequest)
			return
		}
		id = path[len(prefix):]
	}

	if user, hasUser := h.currentUser(r); hasUser && !auth.HasRole(user.Role, auth.RoleAdmin) {
		existing, err := h.deps.Templates.GetByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, database.ErrNotFound) {
				http.Error(w, "Template not found", http.StatusNotFound)
			} else {
				writeRequestError(w, err, http.StatusInternalServerError)
			}
			return
		}
		if !canUserModifyTemplate(user, existing) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
	}

	err := h.deps.Templates.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Template not found", http.StatusNotFound)
		} else {
			writeRequestError(w, err, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Template deleted"})
}

func (h *Handler) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("templateID")
	if id == "" {
		path := r.URL.Path
		prefix := "/templates/"
		if len(path) <= len(prefix) {
			http.Error(w, "ID required", http.StatusBadRequest)
			return
		}
		id = path[len(prefix):]
	}

	var template models.Template
	if err := decodeJSON(w, r, &template); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}

	user, hasUser := h.currentUser(r)
	isAdmin := hasUser && auth.HasRole(user.Role, auth.RoleAdmin)
	if !isAdmin {
		template.OwnerUserID = ""
	}
	if hasUser && !isAdmin {
		existing, err := h.deps.Templates.GetByID(r.Context(), id)
		if err != nil {
			if errors.Is(err, database.ErrNotFound) {
				http.Error(w, "Template not found", http.StatusNotFound)
			} else {
				writeRequestError(w, err, http.StatusInternalServerError)
			}
			return
		}
		if !canUserModifyTemplate(user, existing) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if template.ModuleType == "" {
			template.ModuleType = existing.ModuleType
		} else if !isPlayableQuickGameType(template.ModuleType) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		template.Visibility = existing.Visibility
		template.SoloConfig = nil
	} else if isAdmin && template.Visibility != "" && template.Visibility != models.TemplateVisibilityPublic && template.Visibility != models.TemplateVisibilityPrivate {
		http.Error(w, "Invalid template visibility", http.StatusBadRequest)
		return
	}

	err := h.deps.Templates.Update(r.Context(), id, &template)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Template not found", http.StatusNotFound)
		} else {
			writeRequestError(w, err, http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Template updated"})
}
