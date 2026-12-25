package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/services"
)

type fakeSoloStore struct {
	players     map[string]*models.SoloPlayer
	playerToken map[string]string
	games       map[string]*models.SoloGame
	templates   map[string]*models.Template
	media       map[string]postgres.MediaRecord
	runs        map[string]*models.SoloRun
	runTokens   map[string]string
	leaderboard map[string][]models.SoloLeaderboardEntry
}

func newFakeSoloStore() *fakeSoloStore {
	tmplID := "tmpl-1"
	imgID := "img-1"
	return &fakeSoloStore{
		players:     map[string]*models.SoloPlayer{},
		playerToken: map[string]string{},
		games: map[string]*models.SoloGame{
			"game-1": {
				ID:                 "game-1",
				Slug:               "sample-solo",
				Kind:               models.SoloGameKindTemplate,
				GameType:           string(models.ModuleTypeQuiz),
				TemplateID:         &tmplID,
				Title:              "Sample Solo",
				Description:        "Test solo quiz",
				IsPublished:        true,
				LeaderboardEnabled: true,
				RankingMetric:      "score",
				RankingDirection:   "desc",
				SortOrder:          10,
				Config: map[string]any{
					"useQuestionTimers": false,
					"shuffleQuestions":  false,
					"showCorrectAnswer": true,
				},
			},
		},
		templates: map[string]*models.Template{
			tmplID: {
				ID:         tmplID,
				Name:       "Sample Solo",
				ModuleType: models.ModuleTypeQuiz,
				Data: map[string]any{
					"questions": []models.QuizQuestion{
						{
							ID:            "q1",
							Type:          models.QuestionTypeClassic,
							Text:          "2+2?",
							Answers:       []string{"3", "4"},
							CorrectIndex:  1,
							ScoringConfig: models.ScoringConfig{MaxPoints: 100},
						},
						{
							ID:      "q2",
							Type:    models.QuestionTypeWrongPictures,
							Text:    "Spot the bug",
							ImageID: &imgID,
							WrongPictureConfig: &models.WrongPictureConfig{
								MaxPoints: 100,
								Targets: []models.WrongPictureTarget{
									{ID: "t1", XPercent: 50, YPercent: 50, Radius: 5},
								},
							},
						},
					},
				},
			},
		},
		media: map[string]postgres.MediaRecord{
			imgID: {ID: imgID, Width: 200, Height: 100},
		},
		runs:        map[string]*models.SoloRun{},
		runTokens:   map[string]string{},
		leaderboard: map[string][]models.SoloLeaderboardEntry{},
	}
}

func (f *fakeSoloStore) CreateSoloPlayer(_ context.Context, displayName string) (*models.SoloPlayer, error) {
	p := &models.SoloPlayer{
		ID:          "player-1",
		DisplayName: displayName,
		PlayerToken: "ptok-1",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	f.players[p.ID] = p
	f.playerToken[p.ID] = p.PlayerToken
	return p, nil
}

func (f *fakeSoloStore) AuthenticateSoloPlayer(_ context.Context, playerID, token string) (*models.SoloPlayer, error) {
	p, ok := f.players[playerID]
	if !ok || f.playerToken[playerID] != token {
		return nil, postgres.ErrUnauthorized
	}
	return p, nil
}

func (f *fakeSoloStore) UpdateSoloPlayerName(_ context.Context, playerID, token, displayName string) (*models.SoloPlayer, error) {
	p, err := f.AuthenticateSoloPlayer(context.Background(), playerID, token)
	if err != nil {
		return nil, err
	}
	p.DisplayName = displayName
	return p, nil
}

func (f *fakeSoloStore) ListPublishedSoloGames(_ context.Context) ([]models.SoloGame, error) {
	var out []models.SoloGame
	for _, g := range f.games {
		if g.IsPublished {
			out = append(out, *g)
		}
	}
	return out, nil
}

func (f *fakeSoloStore) ListAllSoloGamesAdmin(_ context.Context) ([]models.SoloGame, error) {
	var out []models.SoloGame
	for _, g := range f.games {
		out = append(out, *g)
	}
	return out, nil
}

func (f *fakeSoloStore) GetSoloGameBySlugOrID(_ context.Context, slugOrID string) (*models.SoloGame, error) {
	for _, g := range f.games {
		if g.ID == slugOrID || g.Slug == slugOrID {
			copyGame := *g
			return &copyGame, nil
		}
	}
	return nil, postgres.ErrNotFound
}

func (f *fakeSoloStore) UpdateSoloGameAdmin(_ context.Context, gameID string, req models.UpdateSoloGameAdminRequest) (*models.SoloGame, error) {
	g, ok := f.games[gameID]
	if !ok {
		return nil, postgres.ErrNotFound
	}
	if req.Title != nil {
		g.Title = *req.Title
	}
	if req.IsPublished != nil {
		g.IsPublished = *req.IsPublished
	}
	return g, nil
}

func (f *fakeSoloStore) TemplateByID(_ context.Context, id string) (*models.Template, error) {
	t, ok := f.templates[id]
	if !ok {
		return nil, postgres.ErrNotFound
	}
	return t, nil
}

func (f *fakeSoloStore) Media(_ context.Context, id string) (postgres.MediaRecord, error) {
	m, ok := f.media[id]
	if !ok {
		return postgres.MediaRecord{}, postgres.ErrNotFound
	}
	return m, nil
}

func (f *fakeSoloStore) CreateSoloRun(_ context.Context, run *models.SoloRun) (string, error) {
	run.ID = "run-1"
	run.RunToken = "rtok-1"
	f.runs[run.ID] = run
	f.runTokens[run.ID] = run.RunToken
	return run.RunToken, nil
}

func (f *fakeSoloStore) GetSoloRun(_ context.Context, runID, runToken string) (*models.SoloRun, error) {
	r, ok := f.runs[runID]
	if !ok {
		return nil, postgres.ErrNotFound
	}
	if f.runTokens[runID] != runToken {
		return nil, postgres.ErrUnauthorized
	}
	return r, nil
}

func (f *fakeSoloStore) UpdateSoloRunSnapshot(_ context.Context, runID string, snapshot models.SoloRunSnapshot, primaryValue, secondaryValue int64, stats map[string]any) error {
	r := f.runs[runID]
	r.Snapshot = snapshot
	r.PrimaryValue = primaryValue
	r.SecondaryValue = secondaryValue
	r.Stats = stats
	return nil
}

func (f *fakeSoloStore) CompleteSoloRun(_ context.Context, runID, status string, snapshot models.SoloRunSnapshot, primaryValue, secondaryValue int64, stats map[string]any) (bool, *int64, error) {
	r := f.runs[runID]
	r.Status = status
	r.Snapshot = snapshot
	r.PrimaryValue = primaryValue
	r.SecondaryValue = secondaryValue
	r.Stats = stats
	if status == models.SoloRunStatusCompleted {
		rank := int64(1)
		f.leaderboard[r.GameID] = []models.SoloLeaderboardEntry{{
			Rank:           1,
			GameID:         r.GameID,
			PlayerID:       r.PlayerID,
			BestRunID:      r.ID,
			DisplayName:    f.players[r.PlayerID].DisplayName,
			PrimaryValue:   primaryValue,
			SecondaryValue: secondaryValue,
			Stats:          stats,
			AchievedAt:     time.Now().UTC(),
		}}
		return true, &rank, nil
	}
	return false, nil, nil
}

func (f *fakeSoloStore) UpsertBuiltinSoloGame(_ context.Context, slug, gameType, title, description string, sortOrder int, config map[string]any) error {
	f.games[slug] = &models.SoloGame{
		ID:                 slug,
		Slug:               slug,
		Kind:               models.SoloGameKindBuiltin,
		GameType:           gameType,
		Title:              title,
		Description:        description,
		IsPublished:        true,
		LeaderboardEnabled: true,
		SortOrder:          sortOrder,
		Config:             config,
	}
	return nil
}

func (f *fakeSoloStore) RecordBuiltinSoloRun(_ context.Context, gameID, playerID, boardKey string, seed, primaryValue, secondaryValue int64, stats map[string]any) (bool, *int64, error) {
	rank := int64(1)
	if boardKey == "" {
		boardKey = "default"
	}
	f.leaderboard[gameID] = []models.SoloLeaderboardEntry{{
		Rank:           1,
		GameID:         gameID,
		BoardKey:       boardKey,
		PlayerID:       playerID,
		BestRunID:      "builtin-run-1",
		DisplayName:    f.players[playerID].DisplayName,
		PrimaryValue:   primaryValue,
		SecondaryValue: secondaryValue,
		Stats:          stats,
		AchievedAt:     time.Now().UTC(),
	}}
	return true, &rank, nil
}

func (f *fakeSoloStore) GetSoloLeaderboard(_ context.Context, gameID, boardKey string, limit, offset int, callerPlayerID string) (*models.SoloLeaderboardResponse, error) {
	entries := f.leaderboard[gameID]
	return &models.SoloLeaderboardResponse{
		BoardKey: boardKey,
		Entries:  entries,
		Total:    int64(len(entries)),
		Limit:    limit,
		Offset:   offset,
	}, nil
}

func (f *fakeSoloStore) ResetSoloLeaderboard(_ context.Context, gameID, _ string) error {
	delete(f.leaderboard, gameID)
	return nil
}

func (f *fakeSoloStore) DeleteSoloLeaderboardEntry(_ context.Context, gameID, _, playerID string) error {
	return nil
}

func TestSoloHandlersFlow(t *testing.T) {
	store := newFakeSoloStore()
	h := New(Dependencies{
		Solo: services.NewSoloService(store),
	})

	// 1. Create player
	req := httptest.NewRequest(http.MethodPost, "/solo/players", bytes.NewBufferString(`{"displayName":"Ada"}`))
	w := httptest.NewRecorder()
	h.CreateSoloPlayer(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateSoloPlayer status=%d body=%s", w.Code, w.Body.String())
	}
	var player models.SoloPlayer
	if err := json.Unmarshal(w.Body.Bytes(), &player); err != nil {
		t.Fatal(err)
	}
	if player.PlayerToken == "" || player.DisplayName != "Ada" {
		t.Fatalf("unexpected player: %+v", player)
	}

	// 2. Start run (must sanitize correctIndex)
	req = httptest.NewRequest(http.MethodPost, "/solo/games/sample-solo/runs", nil)
	req.SetPathValue("gameID", "sample-solo")
	req.Header.Set("X-Solo-Player-ID", player.ID)
	req.Header.Set("X-Solo-Player-Token", player.PlayerToken)
	w = httptest.NewRecorder()
	h.StartSoloRun(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("StartSoloRun status=%d body=%s", w.Code, w.Body.String())
	}
	var startResp models.StartSoloRunResponse
	if err := json.Unmarshal(w.Body.Bytes(), &startResp); err != nil {
		t.Fatal(err)
	}
	if _, leaked := startResp.CurrentQuestion["correctIndex"]; leaked {
		t.Fatalf("StartSoloRun leaked correctIndex")
	}

	// 3. Submit out-of-order questionIndex -> 409 Conflict
	req = httptest.NewRequest(http.MethodPost, "/solo/runs/"+startResp.RunID+"/answer", bytes.NewBufferString(`{"questionIndex":1,"answerIndex":0}`))
	req.SetPathValue("runID", startResp.RunID)
	req.Header.Set("X-Solo-Run-Token", startResp.RunToken)
	w = httptest.NewRecorder()
	h.SubmitSoloAnswer(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("out-of-order status=%d, want 409", w.Code)
	}

	// 4. Submit Q0 (untimed -> full 100 points)
	req = httptest.NewRequest(http.MethodPost, "/solo/runs/"+startResp.RunID+"/answer", bytes.NewBufferString(`{"questionIndex":0,"answerIndex":1}`))
	req.SetPathValue("runID", startResp.RunID)
	req.Header.Set("X-Solo-Run-Token", startResp.RunToken)
	w = httptest.NewRecorder()
	h.SubmitSoloAnswer(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("SubmitSoloAnswer Q0 status=%d body=%s", w.Code, w.Body.String())
	}
	var ans0 models.SubmitSoloAnswerResponse
	if err := json.Unmarshal(w.Body.Bytes(), &ans0); err != nil {
		t.Fatal(err)
	}
	if !ans0.Correct || ans0.PointsEarned != 100 || ans0.Finished {
		t.Fatalf("unexpected Q0 response: %+v", ans0)
	}

	// 5. Submit Q1 (wrong_pictures with aspect=2.0: yPercent=58 -> dy/2 = 4 <= radius 5 -> hit!)
	req = httptest.NewRequest(http.MethodPost, "/solo/runs/"+startResp.RunID+"/answer", bytes.NewBufferString(`{"questionIndex":1,"guesses":[{"xPercent":50,"yPercent":58}]}`))
	req.SetPathValue("runID", startResp.RunID)
	req.Header.Set("X-Solo-Run-Token", startResp.RunToken)
	w = httptest.NewRecorder()
	h.SubmitSoloAnswer(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("SubmitSoloAnswer Q1 status=%d body=%s", w.Code, w.Body.String())
	}
	var ans1 models.SubmitSoloAnswerResponse
	if err := json.Unmarshal(w.Body.Bytes(), &ans1); err != nil {
		t.Fatal(err)
	}
	if !ans1.Correct || !ans1.Finished || ans1.TotalScore != 200 || !ans1.IsNewBest || ans1.Rank == nil || *ans1.Rank != 1 {
		t.Fatalf("unexpected Q1 response: %+v", ans1)
	}

	// 6. Admin route without Auth -> RequireRole returns 503/401
	protected := h.RequireRole(auth.RoleAdmin, h.ListSoloGamesAdmin)
	req = httptest.NewRequest(http.MethodGet, "/solo/admin/games", nil)
	w = httptest.NewRecorder()
	protected(w, req)
	if w.Code == http.StatusOK {
		t.Fatalf("admin route unexpectedly succeeded without auth")
	}
}
