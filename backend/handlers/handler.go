package handlers

import (
	"context"
	"net/http"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/filestore"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/loadguard"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/services"
	"github.com/user/go-expo-sample/backend/soloengine"
)

type Dependencies struct {
	DB           *postgres.Store
	Files        *filestore.Store
	Auth         *auth.Service
	QuizHub      *hub.QuizHub
	Events       *services.EventService
	Modules      *services.ModuleService
	Participants *services.ParticipantService
	Templates    *services.TemplateService
	Teams        *database.TeamRepository
	Solo         *services.SoloService
	BuiltinSolo  *soloengine.Registry
	LoadGuard    *loadguard.Guard
}

type Handler struct {
	deps                  Dependencies
	checkParticipantProof func(ctx context.Context, eventID, participantID, secret string) (bool, bool, error)
	lookupParticipantName func(ctx context.Context, eventID, teamSourceModuleID, participantID string) string
	getEvent              func(ctx context.Context, id string) (*models.Event, error)
	resolveUser           func(r *http.Request) (auth.User, bool)
}

func New(deps Dependencies) *Handler {
	return &Handler{deps: deps}
}

func (h *Handler) ServeWs(w http.ResponseWriter, r *http.Request) {
	hub.ServeWs(h.deps.QuizHub, w, r)
}

func (h *Handler) enforceGameStartCapacity(w http.ResponseWriter) bool {
	if h == nil || h.deps.LoadGuard == nil {
		return true
	}
	if ok, _, retryAfter := h.deps.LoadGuard.AllowGameStart(); !ok {
		loadguard.WriteBusyResponse(w, retryAfter)
		return false
	}
	return true
}
