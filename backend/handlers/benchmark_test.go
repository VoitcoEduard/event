package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/loadguard"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/services"
)

type stubBenchmarkEventStore struct {
	events  map[string]*models.Event
	deleted []string
}

func (s *stubBenchmarkEventStore) Create(_ context.Context, e *models.Event) error {
	cp := *e
	s.events[e.ID] = &cp
	return nil
}
func (s *stubBenchmarkEventStore) PINExists(_ context.Context, _ string) (bool, error) {
	return false, nil
}
func (s *stubBenchmarkEventStore) FindByPIN(_ context.Context, _ string) (*models.Event, error) {
	return nil, database.ErrNotFound
}
func (s *stubBenchmarkEventStore) Get(_ context.Context, id string) (*models.Event, error) {
	ev, ok := s.events[id]
	if !ok {
		return nil, database.ErrNotFound
	}
	cp := *ev
	return &cp, nil
}
func (s *stubBenchmarkEventStore) GetByModule(_ context.Context, _ string) (*models.Event, error) {
	return nil, database.ErrNotFound
}
func (s *stubBenchmarkEventStore) List(_ context.Context) ([]models.Event, error) {
	return s.ListFiltered(context.Background(), postgres.EventListFilter{})
}
func (s *stubBenchmarkEventStore) ListFiltered(_ context.Context, _ postgres.EventListFilter) ([]models.Event, error) {
	out := make([]models.Event, 0, len(s.events))
	for _, ev := range s.events {
		out = append(out, *ev)
	}
	return out, nil
}
func (s *stubBenchmarkEventStore) Update(_ context.Context, id string, e *models.Event) error {
	cp := *e
	s.events[id] = &cp
	return nil
}
func (s *stubBenchmarkEventStore) Delete(_ context.Context, id string) error {
	s.deleted = append(s.deleted, id)
	delete(s.events, id)
	return nil
}
func (s *stubBenchmarkEventStore) SetStatus(_ context.Context, id string, active bool) error {
	if ev, ok := s.events[id]; ok {
		ev.IsActive = active
	}
	return nil
}
func (s *stubBenchmarkEventStore) SetScreensaver(_ context.Context, _ string, _ models.ScreensaverConfig) error {
	return nil
}
func (s *stubBenchmarkEventStore) SetSlides(_ context.Context, _ string, _ []models.Slide) error {
	return nil
}
func (s *stubBenchmarkEventStore) ParticipantStatus(_ context.Context, _, _ string) (*models.Participant, float64, error) {
	return nil, 0, nil
}

func TestGetBenchmarkMetrics(t *testing.T) {
	qh := hub.NewQuizHub(hub.Dependencies{})
	t.Cleanup(qh.Shutdown)
	lg := loadguard.New(loadguard.DefaultConfig(), func() loadguard.HubStats {
		return loadguard.HubStats{WSClients: 42, ActiveQuizSessions: 1}
	}, func() loadguard.DBPoolStats {
		return loadguard.DBPoolStats{AcquiredConns: 2, MaxConns: 10}
	})

	h := New(Dependencies{QuizHub: qh, LoadGuard: lg})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/benchmark/metrics", nil)
	h.GetBenchmarkMetrics(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Fatalf("Cache-Control = %q, want private, no-store", cc)
	}

	var resp benchmarkMetricsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.GoVersion == "" || resp.NumCPU <= 0 || resp.Goroutines <= 0 {
		t.Fatalf("unexpected runtime fields: %+v", resp)
	}
	if resp.LoadGuard.WSClients != 42 || resp.LoadGuard.ActiveSessions != 1 {
		t.Fatalf("unexpected loadGuard snapshot: %+v", resp.LoadGuard)
	}
}

func TestGenerateBenchmarkPNGProducesRealisticImage(t *testing.T) {
	data, err := generateBenchmarkPNG(640, 360)
	if err != nil {
		t.Fatalf("generateBenchmarkPNG: %v", err)
	}
	if len(data) < 30*1024 {
		t.Fatalf("expected realistic PNG payload >= 30KB, got %d bytes", len(data))
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("invalid PNG: %v", err)
	}
	if cfg.Width != 640 || cfg.Height != 360 {
		t.Fatalf("dimensions = %dx%d, want 640x360", cfg.Width, cfg.Height)
	}
}

func TestBuildBenchmarkQuestionsAndSandboxURL(t *testing.T) {
	questions := buildBenchmarkQuestions(5, 600, "media-123")
	if len(questions) != 5 {
		t.Fatalf("len = %d, want 5", len(questions))
	}
	for i, q := range questions {
		if q.Type != models.QuestionTypeClassic || len(q.Answers) != 4 || q.TimeLimit != 600 {
			t.Fatalf("question %d unexpected: %+v", i, q)
		}
		if q.ImageID == nil || *q.ImageID != "media-123" {
			t.Fatalf("question %d missing imageId", i)
		}
	}

	qh := hub.NewQuizHub(hub.Dependencies{})
	t.Cleanup(qh.Shutdown)
	h := New(Dependencies{
		QuizHub: qh,
		Auth:    &auth.Service{Config: auth.Config{BaseURL: "https://quiz.example.com"}},
	})
	event := &models.Event{
		ID:   "evt-1",
		Name: BenchmarkEventPrefix + "Benchmark",
		Pin:  "1234",
		Modules: []models.Module{{
			ID:   "mod-1",
			Type: models.ModuleTypeQuiz,
			Name: "Benchmark Quiz",
			Data: map[string]any{"questions": questions},
		}},
	}
	req := httptest.NewRequest(http.MethodGet, "/benchmark/sandbox", nil)
	resp := h.buildBenchmarkSandboxResponse(req, event, 123456)
	if !strings.HasPrefix(resp.BenchmarkURL, "https://quiz.example.com/admin/benchmark?") {
		t.Fatalf("unexpected benchmarkUrl: %q", resp.BenchmarkURL)
	}
	if !strings.Contains(resp.BenchmarkURL, "event=evt-1") || !strings.Contains(resp.BenchmarkURL, "module=mod-1") || !strings.Contains(resp.BenchmarkURL, "media=media-123") {
		t.Fatalf("benchmarkUrl missing params: %q", resp.BenchmarkURL)
	}
}

func TestBenchmarkRefusesNonSandboxEventsAndReservesPrefix(t *testing.T) {
	store := &stubBenchmarkEventStore{
		events: map[string]*models.Event{
			"live-1": {ID: "live-1", Name: "Sunday Live Event", Kind: models.EventKindEvent, IsActive: true},
		},
	}
	qh := hub.NewQuizHub(hub.Dependencies{})
	t.Cleanup(qh.Shutdown)
	h := New(Dependencies{
		Events:  services.NewEventServiceWithStore(store),
		QuizHub: qh,
	})

	// Action on real event -> 403 Forbidden
	actionReq := httptest.NewRequest(http.MethodPost, "/benchmark/sandbox/live-1/action", strings.NewReader(`{"action":"next"}`))
	actionReq.SetPathValue("eventID", "live-1")
	actionRec := httptest.NewRecorder()
	h.BenchmarkSandboxAction(actionRec, actionReq)
	if actionRec.Code != http.StatusForbidden {
		t.Fatalf("BenchmarkSandboxAction on non-sandbox status = %d, want 403", actionRec.Code)
	}

	// Delete on real event -> 403 Forbidden, event preserved
	delReq := httptest.NewRequest(http.MethodDelete, "/benchmark/sandbox/live-1", nil)
	delReq.SetPathValue("eventID", "live-1")
	delRec := httptest.NewRecorder()
	h.DeleteBenchmarkSandbox(delRec, delReq)
	if delRec.Code != http.StatusForbidden {
		t.Fatalf("DeleteBenchmarkSandbox on non-sandbox status = %d, want 403", delRec.Code)
	}
	if _, ok := store.events["live-1"]; !ok {
		t.Fatal("real event was deleted despite non-sandbox check")
	}

	// CreateEvent / UpdateEvent refuse reserved [LOADTEST] prefix
	createReq := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(`{"name":"[LOADTEST] Fake"}`))
	createRec := httptest.NewRecorder()
	h.CreateEvent(createRec, createReq)
	if createRec.Code != http.StatusBadRequest {
		t.Fatalf("CreateEvent with reserved prefix status = %d, want 400", createRec.Code)
	}

	updateReq := httptest.NewRequest(http.MethodPut, "/events/live-1", strings.NewReader(`{"name":"[LOADTEST] Renamed"}`))
	updateReq.SetPathValue("eventID", "live-1")
	updateRec := httptest.NewRecorder()
	h.UpdateEvent(updateRec, updateReq)
	if updateRec.Code != http.StatusBadRequest {
		t.Fatalf("UpdateEvent with reserved prefix status = %d, want 400", updateRec.Code)
	}
}

func TestBenchmarkCreateDeduplicatesAndFinishPropagatesSaveError(t *testing.T) {
	questions := buildBenchmarkQuestions(3, 600, "")
	store := &stubBenchmarkEventStore{
		events: map[string]*models.Event{
			"sb-1": {
				ID:       "sb-1",
				Name:     BenchmarkEventPrefix + "Existing",
				Kind:     models.EventKindEvent,
				IsActive: true,
				Modules: []models.Module{{
					ID:   "mod-sb-1",
					Type: models.ModuleTypeQuiz,
					Name: "Benchmark Quiz",
					Data: map[string]any{"questions": questions},
				}},
			},
		},
	}
	qh := hub.NewQuizHub(hub.Dependencies{})
	t.Cleanup(qh.Shutdown)
	if _, err := qh.StartQuizSessionWithMode("mod-sb-1", "sb-1", questions, map[int]float64{}, true); err != nil {
		t.Fatal(err)
	}
	h := New(Dependencies{
		Events:  services.NewEventServiceWithStore(store),
		Modules: &services.ModuleService{},
		QuizHub: qh,
	})

	// Second create returns 409 Conflict
	createReq := httptest.NewRequest(http.MethodPost, "/benchmark/sandbox", strings.NewReader(`{"includeMedia":false}`))
	createRec := httptest.NewRecorder()
	h.CreateBenchmarkSandbox(createRec, createReq)
	if createRec.Code != http.StatusConflict {
		t.Fatalf("duplicate sandbox status = %d, want 409", createRec.Code)
	}

	// Finish without a configured QuizResultService fails save and returns 500 (not 200!)
	finReq := httptest.NewRequest(http.MethodPost, "/benchmark/sandbox/sb-1/action", strings.NewReader(`{"action":"finish"}`))
	finReq.SetPathValue("eventID", "sb-1")
	finRec := httptest.NewRecorder()
	h.BenchmarkSandboxAction(finRec, finReq)
	if finRec.Code != http.StatusInternalServerError {
		t.Fatalf("finish with save failure status = %d, want 500", finRec.Code)
	}
}

func TestBenchmarkBaseURLClampsForwardedProto(t *testing.T) {
	h := New(Dependencies{})
	req := httptest.NewRequest(http.MethodGet, "/benchmark/sandbox", nil)
	req.Host = "quiz.local"
	req.Header.Set("X-Forwarded-Proto", "javascript")
	if got := h.benchmarkBaseURL(req); got != "http://quiz.local" {
		t.Fatalf("benchmarkBaseURL = %q, want http://quiz.local", got)
	}
	req.Header.Set("X-Forwarded-Proto", "https, http")
	if got := h.benchmarkBaseURL(req); got != "https://quiz.local" {
		t.Fatalf("benchmarkBaseURL = %q, want https://quiz.local", got)
	}
}

