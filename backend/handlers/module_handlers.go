package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/services"
	"github.com/user/go-expo-sample/backend/supplyhunt"
)

var errEmptyModuleName = errors.New("Module name cannot be empty")

func trimModuleName(name *string) (*string, error) {
	if name == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*name)
	if trimmed == "" {
		return nil, errEmptyModuleName
	}
	return &trimmed, nil
}

func (h *Handler) AddModule(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Type string         `json:"type"`
		Name string         `json:"name"`
		Data map[string]any `json:"data"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if err := validateQuizRangesData(input.Data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if models.ModuleType(input.Type) == models.ModuleTypeSupplyHunt {
		defaults, err := supplyhunt.DefaultModuleData()
		if err != nil {
			writeRequestError(w, err, http.StatusInternalServerError)
			return
		}
		if input.Data == nil {
			input.Data = defaults
		} else {
			for k, v := range defaults {
				if _, exists := input.Data[k]; !exists {
					input.Data[k] = v
				}
			}
		}
	}
	module := models.Module{Type: models.ModuleType(input.Type), Name: input.Name, Data: input.Data}
	eventID := r.PathValue("eventID")
	if err := h.deps.Modules.Add(r.Context(), eventID, &module); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	invalidateEventCache(eventID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(module)
}

func (h *Handler) ImportTemplatesToEvent(w http.ResponseWriter, r *http.Request) {
	var input struct {
		TemplateIDs []string `json:"templateIds"`
		Name        string   `json:"name"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if len(input.TemplateIDs) == 0 {
		http.Error(w, "At least one templateId is required", http.StatusBadRequest)
		return
	}

	templates, status, msg := h.resolveTemplatesForImport(r, input.TemplateIDs)
	if status != 0 {
		http.Error(w, msg, status)
		return
	}

	modules := make([]models.Module, 0, len(templates))
	for _, tpl := range templates {
		customName := ""
		if len(templates) == 1 {
			customName = input.Name
		}
		mod, err := services.ModuleFromTemplate(tpl, customName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		modules = append(modules, mod)
	}

	eventID := r.PathValue("eventID")
	created, err := h.deps.Modules.AddBatch(r.Context(), eventID, modules)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	invalidateEventCache(eventID)
	eventsListCache.Delete(eventsListCacheKey)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"modules": created})
}

func (h *Handler) UpdateModuleStatus(w http.ResponseWriter, r *http.Request) {
	var input struct {
		IsActive bool `json:"isActive"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	found, err := h.deps.Modules.SetActive(r.Context(), eventID, moduleID, input.IsActive)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Event or module not found", http.StatusNotFound)
		return
	}
	invalidateEventCache(eventID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Module status updated"})
}

func (h *Handler) PublishModule(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name *string        `json:"name"`
		Data map[string]any `json:"data"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	name, err := trimModuleName(input.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateQuizRangesData(input.Data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	found, err := h.deps.Modules.PublishWithName(r.Context(), eventID, moduleID, name, input.Data)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Event or module not found", http.StatusNotFound)
		return
	}
	invalidateEventCache(eventID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Module published/configured"})
}

func (h *Handler) SubmitModuleResponse(w http.ResponseWriter, r *http.Request) {
	var response models.Response
	if err := decodeJSON(w, r, &response); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if err := h.deps.Modules.SubmitResponse(r.Context(), r.PathValue("eventID"), r.PathValue("moduleID"), &response); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(response)
}

func (h *Handler) DeleteModule(w http.ResponseWriter, r *http.Request) {
	eventID, moduleID := r.PathValue("eventID"), r.PathValue("moduleID")
	mediaAccessMu.Lock()
	defer mediaAccessMu.Unlock()
	found, err := h.deps.Modules.Delete(r.Context(), eventID, moduleID)
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) {
			http.Error(w, "Module not found", http.StatusNotFound)
			return
		}
		var teamsErr *services.TeamsError
		if errors.As(err, &teamsErr) || errors.Is(err, services.ErrTeamsConflict) {
			teamsFailure(w, err)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Event or module not found", http.StatusNotFound)
		return
	}
	if h.deps.QuizHub != nil {
		h.deps.QuizHub.ForgetModuleSessions(moduleID)
	}
	mediaMemoryCache.Clear()
	invalidateEventCache(eventID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Module deleted"})
}

func (h *Handler) UpdateModule(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name *string        `json:"name"`
		Data map[string]any `json:"data"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	name, err := trimModuleName(input.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateQuizRangesData(input.Data); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	eventID := r.PathValue("eventID")
	moduleID := r.PathValue("moduleID")
	var prevTeamsPresentation []byte
	isTeamsModule := false
	isQuizHubModule := false
	if input.Data != nil {
		if existing, getErr := h.deps.Modules.Get(r.Context(), eventID, moduleID); getErr == nil && existing != nil {
			switch existing.Type {
			case models.ModuleTypeTeams:
				isTeamsModule = true
				if existing.Data != nil {
					prevTeamsPresentation, _ = json.Marshal(existing.Data["quizPresentation"])
				}
			case models.ModuleTypeQuiz, models.ModuleTypeWrongPictures, models.ModuleTypeSupplyHunt:
				isQuizHubModule = true
			}
		}
	}
	if err := h.deps.Modules.Update(r.Context(), eventID, moduleID, name, input.Data); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Event or module not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if input.Data != nil || name != nil {
		invalidateEventCache(eventID)
	}
	if input.Data != nil && h.deps.QuizHub != nil {
		if _, hasTeamMode := input.Data["teamMode"]; hasTeamMode || isQuizHubModule {
			teamCfg, _ := services.ParseTeamMode(input.Data)
			h.deps.QuizHub.SetSessionTeamMode(moduleID, teamCfg)
		}
	}
	if isTeamsModule && h.deps.DB != nil {
		nextTeamsPresentation, _ := json.Marshal(input.Data["quizPresentation"])
		if string(prevTeamsPresentation) != string(nextTeamsPresentation) {
			hasNext := quizPresentationFromModule(&models.Module{Type: models.ModuleTypeTeams, Data: input.Data}) != nil
			if updatedActivity, mutErr := h.teamsService().Mutate(r.Context(), eventID, moduleID, func(a *models.TeamsActivity) error {
				if !hasNext {
					a.Presentation = nil
				} else {
					a.Presentation = &models.TeamsPresentationState{View: "teams", QuestionIndex: 0}
				}
				return nil
			}); mutErr == nil && updatedActivity != nil {
				h.teamsChangedScoped(updatedActivity, "presentation")
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Module updated"})
}

func (h *Handler) GetModule(w http.ResponseWriter, r *http.Request) {
	module, err := h.deps.Modules.Get(r.Context(), r.PathValue("eventID"), r.PathValue("moduleID"))
	if err != nil {
		if errors.Is(err, services.ErrModuleNotFound) || errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Module not found", http.StatusNotFound)
		} else {
			writeRequestError(w, err, http.StatusInternalServerError)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	if h.canManageEventByID(r, r.PathValue("eventID")) {
		_ = json.NewEncoder(w).Encode(module)
	} else {
		_ = json.NewEncoder(w).Encode(publicModule(*module))
	}
}

func (h *Handler) GetModuleResponses(w http.ResponseWriter, r *http.Request) {
	results, err := h.deps.Modules.Responses(r.Context(), r.PathValue("eventID"), r.PathValue("moduleID"))
	if err != nil {
		if errors.Is(err, database.ErrNotFound) || errors.Is(err, services.ErrModuleNotFound) {
			http.Error(w, "Event or module not found", http.StatusNotFound)
		} else {
			writeRequestError(w, err, http.StatusInternalServerError)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"responses": results})
}

func (h *Handler) UpdateModuleResponse(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Data map[string]any `json:"data"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	found, err := h.deps.Modules.UpdateResponse(r.Context(), r.PathValue("eventID"), r.PathValue("moduleID"), r.PathValue("responseID"), input.Data)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Response updated"})
}

func (h *Handler) UpdateQuizScore(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Score *int `json:"score"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if input.Score == nil {
		http.Error(w, "Score is required", 400)
		return
	}
	found, err := h.deps.Modules.UpdateScore(r.Context(), r.PathValue("eventID"), r.PathValue("moduleID"), r.PathValue("userID"), *input.Score)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Quiz result or player not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Score updated"})
	invalidateEventCache(r.PathValue("eventID"))
}
