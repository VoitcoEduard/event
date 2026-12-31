package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/filestore"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/loadguard"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
)

// BenchmarkEventPrefix marks disposable benchmark sandbox events created by the
// admin benchmark screen. Sandbox mutations and auto-confirmed CLI runs refuse
// to touch events without this prefix.
const BenchmarkEventPrefix = "[LOADTEST] "

var benchmarkServerStartTime = time.Now()

var memStatsCache = struct {
	mu       sync.Mutex
	cachedAt time.Time
	stats    runtime.MemStats
}{}

const memStatsCacheTTL = 5 * time.Second

func readCachedMemStats() runtime.MemStats {
	now := time.Now()
	memStatsCache.mu.Lock()
	defer memStatsCache.mu.Unlock()
	if now.Sub(memStatsCache.cachedAt) >= memStatsCacheTTL || memStatsCache.cachedAt.IsZero() {
		runtime.ReadMemStats(&memStatsCache.stats)
		memStatsCache.cachedAt = now
	}
	return memStatsCache.stats
}

type benchmarkDBMetrics struct {
	Available          bool    `json:"available"`
	AcquiredConns      int32   `json:"acquiredConns"`
	IdleConns          int32   `json:"idleConns"`
	TotalConns         int32   `json:"totalConns"`
	MaxConns           int32   `json:"maxConns"`
	PoolUtilPct        int     `json:"poolUtilPct"`
	AcquireCount       int64   `json:"acquireCount"`
	EmptyAcquireCount  int64   `json:"emptyAcquireCount"`
	EmptyAcquireWaitMs float64 `json:"emptyAcquireWaitMs"`
}

type benchmarkMetricsResponse struct {
	Timestamp      time.Time            `json:"timestamp"`
	UptimeSec      int64                `json:"uptimeSec"`
	GoVersion      string               `json:"goVersion"`
	GOOS           string               `json:"goos"`
	GOARCH         string               `json:"goarch"`
	NumCPU         int                  `json:"numCPU"`
	GOMAXPROCS     int                  `json:"gomaxprocs"`
	Goroutines     int                  `json:"goroutines"`
	HeapAllocBytes uint64               `json:"heapAllocBytes"`
	HeapSysBytes   uint64               `json:"heapSysBytes"`
	GCCycles       uint32               `json:"gcCycles"`
	LastGCPauseMs  float64              `json:"lastGcPauseMs"`
	System         processSystemMetrics `json:"system"`
	DB             benchmarkDBMetrics   `json:"db"`
	LoadGuard      loadguard.Snapshot   `json:"loadGuard"`
}

type benchmarkQuizSnapshot struct {
	State              string `json:"state"`
	CurrentIndex       int    `json:"currentIndex"`
	TotalQuestions     int    `json:"totalQuestions"`
	RunID              string `json:"runId"`
	PlayerCount        int    `json:"playerCount"`
	AnsweredCount      int    `json:"answeredCount"`
	TotalSignals       int    `json:"totalSignals"`
	WindowRemainingSec int64  `json:"windowRemainingSec"`
}

type benchmarkSandboxResponse struct {
	EventID      string                 `json:"eventId"`
	EventName    string                 `json:"eventName"`
	EventPIN     string                 `json:"eventPin"`
	ModuleID     string                 `json:"moduleId"`
	ModuleName   string                 `json:"moduleName"`
	MediaID      string                 `json:"mediaId,omitempty"`
	MediaBytes   int64                  `json:"mediaBytes,omitempty"`
	PublicOrigin string                 `json:"publicOrigin"`
	BenchmarkURL string                 `json:"benchmarkUrl"`
	Quiz         *benchmarkQuizSnapshot `json:"quiz"`
}

// GetBenchmarkMetrics returns lightweight live server metrics for the admin
// benchmark dashboard (Go runtime, DB pool, LoadGuard, Linux container CPU/RAM).
func (h *Handler) GetBenchmarkMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")

	mem := readCachedMemStats()
	var lastPauseMs float64
	if mem.NumGC > 0 {
		idx := (mem.NumGC + 255) % 256
		lastPauseMs = float64(mem.PauseNs[idx]) / float64(time.Millisecond)
	}

	resp := benchmarkMetricsResponse{
		Timestamp:      time.Now().UTC(),
		UptimeSec:      int64(time.Since(benchmarkServerStartTime).Seconds()),
		GoVersion:      runtime.Version(),
		GOOS:           runtime.GOOS,
		GOARCH:         runtime.GOARCH,
		NumCPU:         runtime.NumCPU(),
		GOMAXPROCS:     runtime.GOMAXPROCS(0),
		Goroutines:     runtime.NumGoroutine(),
		HeapAllocBytes: mem.HeapAlloc,
		HeapSysBytes:   mem.HeapSys,
		GCCycles:       mem.NumGC,
		LastGCPauseMs:  lastPauseMs,
		System:         collectProcessSystemMetrics(),
	}

	if h.deps.LoadGuard != nil {
		resp.LoadGuard = h.deps.LoadGuard.Snapshot()
	} else if h.deps.QuizHub != nil {
		stats := h.deps.QuizHub.Stats()
		resp.LoadGuard = loadguard.Snapshot{
			WSClients:                stats.Clients,
			ActiveQuizSessions:       stats.ActiveQuizSessions,
			ActiveSimpleQuizSessions: stats.ActiveSimpleQuizSessions,
			ActiveSessions:           stats.ActiveQuizSessions + stats.ActiveSimpleQuizSessions,
			Goroutines:               resp.Goroutines,
		}
	}

	if h.deps.DB != nil && h.deps.DB.Pool != nil {
		stats := h.deps.DB.Pool.Stat()
		maxConns := stats.MaxConns()
		utilPct := 0
		if maxConns > 0 {
			utilPct = int((int64(stats.AcquiredConns()) * 100) / int64(maxConns))
		}

		resp.DB = benchmarkDBMetrics{
			Available:          maxConns > 0,
			AcquiredConns:      stats.AcquiredConns(),
			IdleConns:          stats.IdleConns(),
			TotalConns:         stats.TotalConns(),
			MaxConns:           maxConns,
			PoolUtilPct:        utilPct,
			AcquireCount:       stats.AcquireCount(),
			EmptyAcquireCount:  stats.EmptyAcquireCount(),
			EmptyAcquireWaitMs: float64(stats.EmptyAcquireWaitTime()) / float64(time.Millisecond),
		}
	}

	writeJSON(w, resp)
}

// GetBenchmarkSandbox returns the active disposable [LOADTEST] sandbox event
// (if one exists) along with its current live quiz session state.
func (h *Handler) GetBenchmarkSandbox(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.deps.Events == nil {
		http.Error(w, "Event service unavailable", http.StatusInternalServerError)
		return
	}

	eventID := strings.TrimSpace(r.URL.Query().Get("eventId"))
	var event *models.Event
	var err error

	if eventID != "" {
		event, err = h.deps.Events.Get(r.Context(), eventID)
		if err != nil {
			if errors.Is(err, database.ErrNotFound) {
				writeJSON(w, map[string]any{"sandbox": nil})
				return
			}
			writeRequestError(w, err, http.StatusInternalServerError)
			return
		}
		if event == nil || !strings.HasPrefix(event.Name, BenchmarkEventPrefix) {
			writeJSON(w, map[string]any{"sandbox": nil})
			return
		}
	} else {
		events, listErr := h.deps.Events.ListFiltered(r.Context(), postgres.EventListFilter{Kind: models.EventKindEvent})
		if listErr != nil {
			writeRequestError(w, listErr, http.StatusInternalServerError)
			return
		}
		for i := range events {
			if strings.HasPrefix(events[i].Name, BenchmarkEventPrefix) {
				candidate := events[i]
				event = &candidate
				break
			}
		}
	}

	if event == nil {
		writeJSON(w, map[string]any{"sandbox": nil})
		return
	}

	resp := h.buildBenchmarkSandboxResponse(r, event, 0)
	writeJSON(w, map[string]any{"sandbox": resp})
}

// CreateBenchmarkSandbox creates an isolated disposable [LOADTEST] event with a
// ready-to-run quiz and synthetic test image, and starts Question 0 immediately
// in question-active state so benchmarks can start right away.
func (h *Handler) CreateBenchmarkSandbox(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.deps.Events == nil || h.deps.Modules == nil || h.deps.QuizHub == nil {
		http.Error(w, "Benchmark services unavailable", http.StatusInternalServerError)
		return
	}

	var req struct {
		QuestionCount int   `json:"questionCount"`
		TimeLimitSec  int   `json:"timeLimitSec"`
		IncludeMedia  *bool `json:"includeMedia"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := decodeJSON(w, r, &req); err != nil {
			writeRequestError(w, err, http.StatusBadRequest)
			return
		}
	}

	questionCount := req.QuestionCount
	if questionCount <= 0 {
		questionCount = 10
	}
	if questionCount < 3 {
		questionCount = 3
	}
	if questionCount > 25 {
		questionCount = 25
	}

	timeLimitSec := req.TimeLimitSec
	if timeLimitSec <= 0 {
		timeLimitSec = 900
	}
	if timeLimitSec < 60 {
		timeLimitSec = 60
	}
	if timeLimitSec > 3600 {
		timeLimitSec = 3600
	}

	includeMedia := true
	if req.IncludeMedia != nil {
		includeMedia = *req.IncludeMedia
	}

	var userID string
	if user, ok := h.currentUser(r); ok {
		userID = user.ID
	}
	if !enforceUserCreationRateLimit(w, r, userID, "benchmark_sandbox_create", 20, time.Minute) {
		return
	}

	existingEvents, listErr := h.deps.Events.ListFiltered(r.Context(), postgres.EventListFilter{Kind: models.EventKindEvent})
	if listErr != nil {
		writeRequestError(w, listErr, http.StatusInternalServerError)
		return
	}
	for _, ev := range existingEvents {
		if strings.HasPrefix(ev.Name, BenchmarkEventPrefix) {
			http.Error(w, "A benchmark sandbox already exists — reuse or delete it first", http.StatusConflict)
			return
		}
	}

	event := models.Event{
		Name:        fmt.Sprintf("%sBenchmark %s", BenchmarkEventPrefix, time.Now().UTC().Format("2006-01-02 15:04")),
		Description: "Disposable load-test sandbox created from Admin Benchmark. Safe to delete after testing.",
		Kind:        models.EventKindEvent,
		OwnerUserID: userID,
		IsActive:    true,
		Language:    "en",
	}
	if err := h.deps.Events.Create(r.Context(), &event); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	var mediaID string
	var mediaBytes int64
	var moduleID string
	succeeded := false
	defer func() {
		if succeeded {
			return
		}
		if moduleID != "" && h.deps.QuizHub != nil {
			h.deps.QuizHub.ForgetEventSessions(event.ID, []string{moduleID})
		}
		_ = h.deps.Events.Delete(r.Context(), event.ID)
		if mediaID != "" && h.deps.Files != nil {
			_ = h.deps.Files.Delete(r.Context(), mediaID)
		}
		eventsListCache.Delete(eventsListCacheKey)
		invalidateEventCache(event.ID)
	}()

	if err := h.deps.Events.SetStatus(r.Context(), event.ID, true); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	event.IsActive = true

	if includeMedia && h.deps.Files != nil {
		pngBytes, err := generateBenchmarkPNG(640, 360)
		if err != nil {
			writeRequestError(w, err, http.StatusInternalServerError)
			return
		}
		saved, saveErr := h.deps.Files.Save(r.Context(), filestore.Upload{
			OriginalName: "benchmark-sample.png",
			Filename:     "benchmark-sample.png",
			MimeType:     "image/png",
			EventID:      event.ID,
			Width:        640,
			Height:       360,
			Data:         pngBytes,
		})
		if saveErr != nil {
			writeRequestError(w, saveErr, http.StatusInternalServerError)
			return
		}
		mediaID = saved.Media.ID
		mediaBytes = saved.Media.Size
	}

	questions := buildBenchmarkQuestions(questionCount, timeLimitSec, mediaID)
	module := models.Module{
		Type:     models.ModuleTypeQuiz,
		Name:     "Benchmark Quiz",
		IsActive: true,
		Data: map[string]any{
			"autoAdvance": true,
			"questions":   questions,
		},
	}
	if err := h.deps.Modules.Add(r.Context(), event.ID, &module); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	moduleID = module.ID
	if _, err := h.deps.Modules.SetActive(r.Context(), event.ID, module.ID, true); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	module.IsActive = true
	event.Modules = []models.Module{module}

	if _, err := h.deps.QuizHub.StartQuizSessionWithMode(module.ID, event.ID, questions, map[int]float64{}, true); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	succeeded = true

	eventsListCache.Delete(eventsListCacheKey)
	invalidateEventCache(event.ID)

	resp := h.buildBenchmarkSandboxResponse(r, &event, mediaBytes)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"sandbox": resp})
}

// BenchmarkSandboxAction controls the live quiz inside a disposable [LOADTEST]
// sandbox event: advance to next question, reset & restart Q0, or finish & save.
func (h *Handler) BenchmarkSandboxAction(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.deps.Events == nil || h.deps.QuizHub == nil {
		http.Error(w, "Benchmark services unavailable", http.StatusInternalServerError)
		return
	}

	eventID := r.PathValue("eventID")
	if eventID == "" {
		http.Error(w, "Event ID required", http.StatusBadRequest)
		return
	}

	var req struct {
		Action string `json:"action"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}

	event, err := h.deps.Events.Get(r.Context(), eventID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if !strings.HasPrefix(event.Name, BenchmarkEventPrefix) {
		http.Error(w, "Target event is not a benchmark sandbox", http.StatusForbidden)
		return
	}

	mod, quizData, ok := findBenchmarkQuizModule(event)
	if !ok {
		http.Error(w, "Benchmark quiz module not found", http.StatusNotFound)
		return
	}

	switch req.Action {
	case "next":
		if _, err := h.deps.QuizHub.NextQuizQuestion(mod.ID, event.ID); err != nil {
			switch {
			case errors.Is(err, hub.ErrQuizNoMoreQuestions):
				http.Error(w, "No more questions — use Reset & Restart to run again", http.StatusConflict)
			case errors.Is(err, hub.ErrQuizFinished):
				http.Error(w, "Quiz already finished — use Reset & Restart", http.StatusConflict)
			case errors.Is(err, hub.ErrQuizFinishing):
				http.Error(w, "Quiz results are being saved", http.StatusConflict)
			default:
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
			return
		}
	case "reset_restart":
		if !h.deps.QuizHub.ResetSession(mod.ID) {
			http.Error(w, "Quiz results are being saved", http.StatusConflict)
			return
		}
		if _, err := h.deps.QuizHub.StartQuizSessionWithMode(mod.ID, event.ID, quizData.Questions, map[int]float64{}, true); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	case "finish":
		if _, err := h.deps.QuizHub.FinishQuizSession(mod.ID, event.ID); err != nil {
			switch {
			case errors.Is(err, hub.ErrQuizNotActive):
				http.Error(w, "Quiz session is not active", http.StatusBadRequest)
			case errors.Is(err, hub.ErrQuizFinishing):
				http.Error(w, "Quiz results are already being saved", http.StatusConflict)
			default:
				http.Error(w, "Failed to save quiz results: "+err.Error(), http.StatusInternalServerError)
			}
			return
		}
	default:
		http.Error(w, "Unknown action (expected next, reset_restart, or finish)", http.StatusBadRequest)
		return
	}

	resp := h.buildBenchmarkSandboxResponse(r, event, 0)
	writeJSON(w, map[string]any{"sandbox": resp})
}

// DeleteBenchmarkSandbox deletes a disposable [LOADTEST] sandbox event, clears
// its hub session, and marks its synthetic media for cleanup.
func (h *Handler) DeleteBenchmarkSandbox(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.deps.Events == nil {
		http.Error(w, "Event service unavailable", http.StatusInternalServerError)
		return
	}

	eventID := r.PathValue("eventID")
	if eventID == "" {
		http.Error(w, "Event ID required", http.StatusBadRequest)
		return
	}

	mediaAccessMu.Lock()
	defer mediaAccessMu.Unlock()

	event, err := h.deps.Events.Get(r.Context(), eventID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if !strings.HasPrefix(event.Name, BenchmarkEventPrefix) {
		http.Error(w, "Refusing to delete a non-benchmark event", http.StatusForbidden)
		return
	}

	moduleIDs := make([]string, 0, len(event.Modules))
	mediaIDs := make(map[string]struct{})
	for _, mod := range event.Modules {
		moduleIDs = append(moduleIDs, mod.ID)
		if mod.Type == models.ModuleTypeQuiz {
			if dataBytes, mErr := json.Marshal(mod.Data); mErr == nil {
				var qd models.QuizModuleData
				if json.Unmarshal(dataBytes, &qd) == nil {
					for _, q := range qd.Questions {
						if q.ImageID != nil && *q.ImageID != "" {
							mediaIDs[*q.ImageID] = struct{}{}
						}
					}
				}
			}
		}
	}

	if err := h.deps.Events.Delete(r.Context(), event.ID); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if h.deps.QuizHub != nil {
		h.deps.QuizHub.ForgetEventSessions(event.ID, moduleIDs)
	}
	if h.deps.Files != nil {
		for mediaID := range mediaIDs {
			_ = h.deps.Files.Delete(r.Context(), mediaID)
		}
	}
	mediaMemoryCache.Clear()
	eventsListCache.Delete(eventsListCacheKey)
	invalidateEventCache(event.ID)

	writeJSON(w, map[string]any{"deleted": true, "eventId": event.ID})
}

func (h *Handler) buildBenchmarkSandboxResponse(r *http.Request, event *models.Event, mediaBytes int64) benchmarkSandboxResponse {
	mod, quizData, hasQuiz := findBenchmarkQuizModule(event)
	origin := h.benchmarkBaseURL(r)

	var mediaID string
	if hasQuiz {
		for _, q := range quizData.Questions {
			if q.ImageID != nil && *q.ImageID != "" {
				mediaID = *q.ImageID
				break
			}
		}
	}

	q := url.Values{}
	q.Set("event", event.ID)
	if hasQuiz {
		q.Set("module", mod.ID)
	}
	if mediaID != "" {
		q.Set("media", mediaID)
	}
	benchmarkURL := origin + "/admin/benchmark?" + q.Encode()

	resp := benchmarkSandboxResponse{
		EventID:      event.ID,
		EventName:    event.Name,
		EventPIN:     event.Pin,
		ModuleID:     mod.ID,
		ModuleName:   mod.Name,
		MediaID:      mediaID,
		MediaBytes:   mediaBytes,
		PublicOrigin: origin,
		BenchmarkURL: benchmarkURL,
	}

	if hasQuiz && h.deps.QuizHub != nil {
		if session := h.deps.QuizHub.GetSession(mod.ID); session != nil {
			var remaining int64
			if session.CurrentIndex >= 0 && session.CurrentIndex < len(session.QuestionWindows) {
				rem := session.QuestionWindows[session.CurrentIndex].EndTime - time.Now().Unix()
				if rem > 0 {
					remaining = rem
				}
			}
			resp.Quiz = &benchmarkQuizSnapshot{
				State:              session.State,
				CurrentIndex:       session.CurrentIndex,
				TotalQuestions:     len(session.Questions),
				RunID:              session.RunID,
				PlayerCount:        len(session.Players),
				AnsweredCount:      len(session.AnsweredPlayerIDs),
				TotalSignals:       len(session.PlayerSignals),
				WindowRemainingSec: remaining,
			}
		} else {
			resp.Quiz = &benchmarkQuizSnapshot{
				State:          "inactive",
				TotalQuestions: len(quizData.Questions),
			}
		}
	}

	return resp
}

func (h *Handler) benchmarkBaseURL(r *http.Request) string {
	if h.deps.Auth != nil && strings.TrimSpace(h.deps.Auth.Config.BaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(h.deps.Auth.Config.BaseURL), "/")
	}
	if envURL := strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")); envURL != "" {
		return strings.TrimRight(envURL, "/")
	}
	scheme := "http"
	if proto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); proto != "" {
		if first, _, ok := strings.Cut(proto, ","); ok {
			proto = strings.TrimSpace(first)
		}
		if strings.EqualFold(proto, "https") {
			scheme = "https"
		}
	} else if r.TLS != nil {
		scheme = "https"
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		host = "localhost:8080"
	}
	return scheme + "://" + host
}

func findBenchmarkQuizModule(event *models.Event) (models.Module, models.QuizModuleData, bool) {
	if event == nil {
		return models.Module{}, models.QuizModuleData{}, false
	}
	for _, mod := range event.Modules {
		if mod.Type != models.ModuleTypeQuiz {
			continue
		}
		var qd models.QuizModuleData
		if raw, err := json.Marshal(mod.Data); err == nil {
			_ = json.Unmarshal(raw, &qd)
		}
		return mod, qd, true
	}
	return models.Module{}, models.QuizModuleData{}, false
}

func buildBenchmarkQuestions(count, timeLimitSec int, mediaID string) []models.QuizQuestion {
	questions := make([]models.QuizQuestion, 0, count)
	for i := 0; i < count; i++ {
		q := models.QuizQuestion{
			Type:         models.QuestionTypeClassic,
			Text:         fmt.Sprintf("Benchmark Question %d: Select an answer to measure server latency", i+1),
			Answers:      []string{"Option A", "Option B", "Option C", "Option D"},
			CorrectIndex: i % 4,
			TimeLimit:    timeLimitSec,
			ExplainTime:  1,
		}
		if mediaID != "" {
			idCopy := mediaID
			q.ImageID = &idCopy
		}
		questions = append(questions, q)
	}
	return questions
}

// generateBenchmarkPNG builds a deterministic pseudo-random textured PNG (~120-200 KB)
// so media download load tests transfer a realistic image payload size over the network.
func generateBenchmarkPNG(width, height int) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	var state uint32 = 0x5EED1234
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// xorshift32 for fast deterministic texture mixed with a smooth gradient
			state ^= state << 13
			state ^= state >> 17
			state ^= state << 5
			n := uint8(state & 0x3F)
			r := uint8((x*255/width)&0xC0) | n
			g := uint8((y*255/height)&0xC0) | uint8((state>>8)&0x3F)
			b := uint8(((x+y)*255/(width+height))&0xC0) | uint8((state>>16)&0x3F)
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
