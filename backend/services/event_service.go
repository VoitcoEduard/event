package services

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/utils"
)

var ErrPINUnavailable = errors.New("could not allocate a unique event PIN")
var ErrTemplateEmpty = errors.New("template has no questions")

type EventStore interface {
	Create(ctx context.Context, e *models.Event) error
	PINExists(ctx context.Context, pin string) (bool, error)
	FindByPIN(ctx context.Context, pin string) (*models.Event, error)
	Get(ctx context.Context, id string) (*models.Event, error)
	GetByModule(ctx context.Context, id string) (*models.Event, error)
	List(ctx context.Context) ([]models.Event, error)
	ListFiltered(ctx context.Context, filter postgres.EventListFilter) ([]models.Event, error)
	Update(ctx context.Context, id string, e *models.Event) error
	Delete(ctx context.Context, id string) error
	SetStatus(ctx context.Context, id string, active bool) error
	SetScreensaver(ctx context.Context, id string, c models.ScreensaverConfig) error
	SetSlides(ctx context.Context, id string, v []models.Slide) error
	ParticipantStatus(ctx context.Context, eventID, id string) (*models.Participant, float64, error)
}

type EventService struct {
	Repo  *database.EventRepository
	store EventStore
}

func NewEventService(db *postgres.Store) *EventService {
	repo := database.NewEventRepository(db)
	return &EventService{Repo: repo, store: repo}
}

func NewEventServiceWithStore(store EventStore) *EventService {
	return &EventService{store: store}
}

func (s *EventService) db() EventStore {
	if s.store != nil {
		return s.store
	}
	return s.Repo
}

func (s *EventService) Create(ctx context.Context, event *models.Event) error {
	return s.CreateWithTemplates(ctx, event, nil)
}

func (s *EventService) CreateWithTemplates(ctx context.Context, event *models.Event, templates []*models.Template) error {
	event.ID = utils.NewID()
	if event.Kind == "" {
		event.Kind = models.EventKindEvent
	}
	event.IsActive = false
	event.CreatedAt = time.Now()
	welcomeLabel := "What is your name?"
	switch event.Language {
	case "ru":
		welcomeLabel = "Как вас зовут?"
	case "ro":
		welcomeLabel = "Cum te numești?"
	}
	modules := make([]models.Module, 0, 1+len(templates))
	modules = append(modules, models.Module{
		ID: utils.NewID(), Type: "form", Name: "Welcome", IsActive: true,
		Data: map[string]any{
			"mandatoryOnEntry": true, "hideAfterCompletion": true,
			"timeline": []map[string]any{{
				"id": "step_welcome_name", "type": "field",
				"data": map[string]any{"label": welcomeLabel, "fieldType": "text", "compactLabel": "name"},
			}},
		},
	})
	for _, tpl := range templates {
		mod, err := ModuleFromTemplate(tpl, "")
		if err != nil {
			return err
		}
		modules = append(modules, mod)
	}
	event.Modules = modules
	return s.createWithUniquePIN(ctx, event)
}

func cloneMapData(src map[string]any) map[string]any {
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

func templateHasQuestions(data map[string]any) bool {
	if len(data) == 0 {
		return false
	}
	raw, ok := data["questions"]
	if !ok || raw == nil {
		return false
	}
	switch q := raw.(type) {
	case []any:
		return len(q) > 0
	case []map[string]any:
		return len(q) > 0
	case []models.QuizQuestion:
		return len(q) > 0
	default:
		b, err := json.Marshal(q)
		if err != nil {
			return false
		}
		var list []json.RawMessage
		return json.Unmarshal(b, &list) == nil && len(list) > 0
	}
}

// CreateQuickGame creates an immediately active single-module quick game
// backed by an event of kind "quick_game", without a mandatory Welcome form.
func (s *EventService) CreateQuickGame(ctx context.Context, ownerUserID string, tpl *models.Template) (*models.Event, error) {
	if tpl == nil {
		return nil, errors.New("template is required")
	}
	if !templateHasQuestions(tpl.Data) {
		return nil, ErrTemplateEmpty
	}
	moduleID := utils.NewID()
	event := &models.Event{
		ID:               utils.NewID(),
		Kind:             models.EventKindQuickGame,
		OwnerUserID:      ownerUserID,
		SourceTemplateID: tpl.ID,
		Name:             tpl.Name,
		Description:      tpl.Description,
		IsActive:         true,
		CreatedAt:        time.Now(),
		Modules: []models.Module{{
			ID:       moduleID,
			Type:     tpl.ModuleType,
			Name:     tpl.Name,
			IsActive: true,
			Data:     cloneMapData(tpl.Data),
		}},
	}
	if err := s.createWithUniquePIN(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

func (s *EventService) createWithUniquePIN(ctx context.Context, event *models.Event) error {
	for i := 0; i < 10; i++ {
		pin, err := utils.NewEventPIN()
		if err != nil {
			return err
		}
		exists, err := s.db().PINExists(ctx, pin)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		event.Pin = pin
		if event.Slides == nil {
			event.Slides = defaultSlidesForEvent(event)
		}
		if err := s.db().Create(ctx, event); err != nil {
			if errors.Is(err, database.ErrConflict) {
				continue
			}
			return err
		}
		return nil
	}
	return ErrPINUnavailable
}

func (s *EventService) List(ctx context.Context) ([]models.Event, error) {
	return s.db().List(ctx)
}

func (s *EventService) ListFiltered(ctx context.Context, filter postgres.EventListFilter) ([]models.Event, error) {
	return s.db().ListFiltered(ctx, filter)
}

func (s *EventService) Get(ctx context.Context, id string) (*models.Event, error) {
	return s.db().Get(ctx, id)
}

func (s *EventService) GetByModule(ctx context.Context, moduleID string) (*models.Event, error) {
	return s.db().GetByModule(ctx, moduleID)
}

func (s *EventService) FindByPIN(ctx context.Context, pin string) (*models.Event, error) {
	return s.db().FindByPIN(ctx, pin)
}

func (s *EventService) Update(ctx context.Context, id string, event *models.Event) error {
	return s.db().Update(ctx, id, event)
}

func (s *EventService) Delete(ctx context.Context, id string) error {
	return s.db().Delete(ctx, id)
}

func (s *EventService) SetStatus(ctx context.Context, id string, active bool) error {
	return s.db().SetStatus(ctx, id, active)
}

func (s *EventService) GetScreensaver(ctx context.Context, id string) (models.ScreensaverConfig, error) {
	event, err := s.db().Get(ctx, id)
	if err != nil {
		return models.ScreensaverConfig{}, err
	}
	if event.ScreensaverConfig == nil {
		return models.ScreensaverConfig{}, nil
	}
	return *event.ScreensaverConfig, nil
}

func (s *EventService) SetScreensaver(ctx context.Context, id string, config models.ScreensaverConfig) error {
	return s.db().SetScreensaver(ctx, id, config)
}

func defaultSlidesForEvent(event *models.Event) []models.Slide {
	pin := event.Pin
	if pin == "" {
		pin = event.ID
	}
	baseURL := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	joinURL := baseURL + "/?pin=" + pin
	return []models.Slide{{
		ID: "default-welcome-" + event.ID, Type: "welcome", Name: "Welcome", BackgroundColor: "#1A1A1D",
		Elements: []models.CanvasElement{
			{ID: "default-welcome-qr-" + event.ID, Type: "qr", X: 15, Y: 25, Width: 25, Height: 45, Content: joinURL},
			{ID: "default-welcome-title-" + event.ID, Type: "text", X: 45, Y: 25, Width: 45, Height: 20, Content: "Join the Game!", FontSize: 70, Color: "#FFFFFF", TextAlign: "left"},
			{ID: "default-welcome-url-" + event.ID, Type: "text", X: 45, Y: 50, Width: 45, Height: 10, Content: joinURL, FontSize: 45, Color: "#3b82f6", TextAlign: "left"},
			{ID: "default-welcome-pin-" + event.ID, Type: "text", X: 45, Y: 65, Width: 45, Height: 10, Content: "PIN: " + pin, FontSize: 60, Color: "#FFD700", TextAlign: "left"},
		},
	}, {ID: "default-screensaver-" + event.ID, Type: "screensaver", Name: "Screensaver", BackgroundColor: "#000000"}}
}

func (s *EventService) GetSlides(ctx context.Context, id string) ([]models.Slide, error) {
	event, err := s.db().Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if event.Slides != nil {
		return normalizeDefaultWelcomeSlides(event, event.Slides), nil
	}
	return defaultSlidesForEvent(event), nil
}

func normalizeDefaultWelcomeSlides(event *models.Event, slides []models.Slide) []models.Slide {
	baseURL := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	if baseURL == "" || len(slides) == 0 {
		return slides
	}
	pin := event.Pin
	if pin == "" {
		pin = event.ID
	}
	joinURL := baseURL + "/?pin=" + pin
	pinSuffix := "/?pin=" + pin

	out := make([]models.Slide, len(slides))
	copy(out, slides)
	for i := range out {
		if out[i].Type != "welcome" && out[i].ID != "default-welcome-"+event.ID {
			continue
		}
		if len(out[i].Elements) == 0 {
			continue
		}
		elems := make([]models.CanvasElement, len(out[i].Elements))
		copy(elems, out[i].Elements)
		for j := range elems {
			el := &elems[j]
			isDefaultQR := el.ID == "default-welcome-qr-"+event.ID
			isDefaultURL := el.ID == "default-welcome-url-"+event.ID
			isPinQR := el.Type == "qr" && (el.Content == "" || strings.HasSuffix(el.Content, pinSuffix))
			isPinURLText := el.Type == "text" && strings.HasPrefix(strings.TrimSpace(el.Content), "http") && strings.HasSuffix(strings.TrimSpace(el.Content), pinSuffix)
			if isDefaultQR || isDefaultURL || isPinQR || isPinURLText {
				el.Content = joinURL
			}
		}
		out[i].Elements = elems
	}
	return out
}

func (s *EventService) SaveSlides(ctx context.Context, id string, slides []models.Slide) error {
	if slides == nil {
		slides = []models.Slide{}
	}
	for i := range slides {
		if slides[i].ID == "" {
			slides[i].ID = utils.NewID()
		}
	}
	return s.db().SetSlides(ctx, id, slides)
}

func (s *EventService) ParticipantStatus(ctx context.Context, eventID, userID string) (*models.Participant, float64, error) {
	return s.db().ParticipantStatus(ctx, eventID, userID)
}
