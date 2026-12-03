package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/scoring"
	"github.com/user/go-expo-sample/backend/soloengine"
)

type SoloStore interface {
	CreateSoloPlayer(ctx context.Context, displayName string) (*models.SoloPlayer, error)
	AuthenticateSoloPlayer(ctx context.Context, playerID, token string) (*models.SoloPlayer, error)
	UpdateSoloPlayerName(ctx context.Context, playerID, token, displayName string) (*models.SoloPlayer, error)
	UpsertBuiltinSoloGame(ctx context.Context, slug, gameType, title, description string, sortOrder int, config map[string]any) error
	ListPublishedSoloGames(ctx context.Context) ([]models.SoloGame, error)
	ListAllSoloGamesAdmin(ctx context.Context) ([]models.SoloGame, error)
	GetSoloGameBySlugOrID(ctx context.Context, slugOrID string) (*models.SoloGame, error)
	UpdateSoloGameAdmin(ctx context.Context, gameID string, req models.UpdateSoloGameAdminRequest) (*models.SoloGame, error)
	TemplateByID(ctx context.Context, id string) (*models.Template, error)
	Media(ctx context.Context, id string) (postgres.MediaRecord, error)
	CreateSoloRun(ctx context.Context, run *models.SoloRun) (string, error)
	GetSoloRun(ctx context.Context, runID, runToken string) (*models.SoloRun, error)
	UpdateSoloRunSnapshot(ctx context.Context, runID string, snapshot models.SoloRunSnapshot, primaryValue, secondaryValue int64, stats map[string]any) error
	CompleteSoloRun(ctx context.Context, runID, status string, snapshot models.SoloRunSnapshot, primaryValue, secondaryValue int64, stats map[string]any) (bool, *int64, error)
	RecordBuiltinSoloRun(ctx context.Context, gameID, playerID, boardKey string, seed, primaryValue, secondaryValue int64, stats map[string]any) (bool, *int64, error)
	GetSoloLeaderboard(ctx context.Context, gameID, boardKey string, limit, offset int, callerPlayerID string) (*models.SoloLeaderboardResponse, error)
	ResetSoloLeaderboard(ctx context.Context, gameID, boardKey string) error
	DeleteSoloLeaderboardEntry(ctx context.Context, gameID, boardKey, playerID string) error
}

type SoloService struct {
	Store    SoloStore
	Builtin  *soloengine.Registry
	runLocks sync.Map
}

func (s *SoloService) lockRun(runID string) func() {
	val, _ := s.runLocks.LoadOrStore(runID, &sync.Mutex{})
	mu := val.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func NewSoloService(store SoloStore) *SoloService {
	return &SoloService{Store: store}
}

func (s *SoloService) SyncBuiltinGames(ctx context.Context, reg *soloengine.Registry) error {
	s.Builtin = reg
	if reg == nil {
		return nil
	}
	for _, g := range reg.List() {
		def := g.Definition()
		cfg := map[string]any{
			"boards":    def.DefaultBoards,
			"itemCount": def.ItemCount,
		}
		if err := s.Store.UpsertBuiltinSoloGame(ctx, def.Slug, def.GameType, def.DefaultTitle, def.DefaultDescription, def.SortOrder, cfg); err != nil {
			return err
		}
	}
	return nil
}

func (s *SoloService) CreatePlayer(ctx context.Context, displayName string) (*models.SoloPlayer, error) {
	return s.Store.CreateSoloPlayer(ctx, displayName)
}

func (s *SoloService) AuthenticatePlayer(ctx context.Context, playerID, token string) (*models.SoloPlayer, error) {
	return s.Store.AuthenticateSoloPlayer(ctx, playerID, token)
}

func (s *SoloService) UpdatePlayerName(ctx context.Context, playerID, token, displayName string) (*models.SoloPlayer, error) {
	return s.Store.UpdateSoloPlayerName(ctx, playerID, token, displayName)
}

func (s *SoloService) hydrateGame(g *models.SoloGame) {
	if g == nil || g.Kind != models.SoloGameKindBuiltin {
		return
	}
	if s.Builtin != nil {
		if bg, ok := s.Builtin.Get(g.Slug); ok {
			def := bg.Definition()
			if def.ItemCount > 0 {
				g.QuestionCount = def.ItemCount
			}
			if g.Config == nil {
				g.Config = map[string]any{}
			}
			if _, ok := g.Config["boards"]; !ok && len(def.DefaultBoards) > 0 {
				g.Config["boards"] = def.DefaultBoards
			}
		}
	}
	if g.QuestionCount == 0 && g.Config != nil {
		if raw, ok := g.Config["itemCount"]; ok {
			switch v := raw.(type) {
			case int:
				g.QuestionCount = v
			case float64:
				g.QuestionCount = int(v)
			}
		}
	}
}

func (s *SoloService) ListPublishedGames(ctx context.Context) ([]models.SoloGame, error) {
	games, err := s.Store.ListPublishedSoloGames(ctx)
	if err != nil {
		return nil, err
	}
	for i := range games {
		s.hydrateGame(&games[i])
	}
	return games, nil
}

func (s *SoloService) ListAllGamesAdmin(ctx context.Context) ([]models.SoloGame, error) {
	games, err := s.Store.ListAllSoloGamesAdmin(ctx)
	if err != nil {
		return nil, err
	}
	for i := range games {
		s.hydrateGame(&games[i])
	}
	return games, nil
}

func (s *SoloService) GetPublishedGame(ctx context.Context, slugOrID string) (*models.SoloGame, error) {
	game, err := s.Store.GetSoloGameBySlugOrID(ctx, slugOrID)
	if err != nil {
		return nil, err
	}
	if !game.IsPublished {
		return nil, postgres.ErrNotFound
	}
	s.hydrateGame(game)
	return game, nil
}

func (s *SoloService) UpdateGameAdmin(ctx context.Context, gameID string, req models.UpdateSoloGameAdminRequest) (*models.SoloGame, error) {
	game, err := s.Store.UpdateSoloGameAdmin(ctx, gameID, req)
	if err != nil {
		return nil, err
	}
	s.hydrateGame(game)
	return game, nil
}

func gameBoards(game *models.SoloGame) []string {
	if game == nil || game.Config == nil {
		return nil
	}
	raw, ok := game.Config["boards"]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if str, ok := item.(string); ok && strings.TrimSpace(str) != "" {
				out = append(out, str)
			}
		}
		return out
	}
	return nil
}

func (s *SoloService) GetLeaderboard(ctx context.Context, slugOrID, boardKey string, limit, offset int, callerPlayerID string) (*models.SoloLeaderboardResponse, error) {
	game, err := s.Store.GetSoloGameBySlugOrID(ctx, slugOrID)
	if err != nil {
		return nil, err
	}
	if !game.IsPublished {
		return nil, postgres.ErrNotFound
	}
	return s.getLeaderboardForGame(ctx, game, boardKey, limit, offset, callerPlayerID)
}

func (s *SoloService) GetLeaderboardAdmin(ctx context.Context, slugOrID, boardKey string, limit, offset int) (*models.SoloLeaderboardResponse, error) {
	game, err := s.Store.GetSoloGameBySlugOrID(ctx, slugOrID)
	if err != nil {
		return nil, err
	}
	return s.getLeaderboardForGame(ctx, game, boardKey, limit, offset, "")
}

func (s *SoloService) getLeaderboardForGame(ctx context.Context, game *models.SoloGame, boardKey string, limit, offset int, callerPlayerID string) (*models.SoloLeaderboardResponse, error) {
	s.hydrateGame(game)
	boards := gameBoards(game)
	resolvedBoard := strings.TrimSpace(boardKey)
	if resolvedBoard == "" {
		if len(boards) > 0 {
			resolvedBoard = boards[0]
		} else {
			resolvedBoard = "default"
		}
	}
	resp, err := s.Store.GetSoloLeaderboard(ctx, game.ID, resolvedBoard, limit, offset, callerPlayerID)
	if err != nil {
		return nil, err
	}
	if len(boards) > 0 {
		resp.Boards = boards
	}
	return resp, nil
}

func (s *SoloService) RecordBuiltinRun(ctx context.Context, slug, playerID string, claim *soloengine.ClaimPayload) (*models.ClaimSoloBuiltinResponse, error) {
	if claim == nil {
		return nil, fmt.Errorf("%w: claim payload is required", postgres.ErrInvalidValue)
	}
	game, err := s.Store.GetSoloGameBySlugOrID(ctx, slug)
	if err != nil {
		return nil, err
	}
	boardKey := strings.TrimSpace(claim.BoardKey)
	if boardKey == "" {
		boards := gameBoards(game)
		if len(boards) > 0 {
			boardKey = boards[0]
		} else {
			boardKey = "default"
		}
	}
	isNewBest, rank, err := s.Store.RecordBuiltinSoloRun(ctx, game.ID, playerID, boardKey, claim.Seed, claim.PrimaryValue, claim.SecondaryValue, claim.Stats)
	if err != nil {
		return nil, err
	}
	resp := &models.ClaimSoloBuiltinResponse{
		IsNewBest: isNewBest,
		Rank:      rank,
		BoardKey:  boardKey,
	}
	if game.LeaderboardEnabled {
		if lb, lbErr := s.Store.GetSoloLeaderboard(ctx, game.ID, boardKey, 10, 0, playerID); lbErr == nil {
			resp.LeaderboardTop = lb.Entries
		}
	}
	return resp, nil
}

func (s *SoloService) ResetLeaderboard(ctx context.Context, gameID, boardKey string) error {
	game, err := s.Store.GetSoloGameBySlugOrID(ctx, gameID)
	if err != nil {
		return err
	}
	return s.Store.ResetSoloLeaderboard(ctx, game.ID, boardKey)
}

func (s *SoloService) DeleteLeaderboardEntry(ctx context.Context, gameID, boardKey, playerID string) error {
	game, err := s.Store.GetSoloGameBySlugOrID(ctx, gameID)
	if err != nil {
		return err
	}
	return s.Store.DeleteSoloLeaderboardEntry(ctx, game.ID, boardKey, playerID)
}

func (s *SoloService) StartRun(ctx context.Context, slugOrID, playerID string) (*models.StartSoloRunResponse, error) {
	game, err := s.GetPublishedGame(ctx, slugOrID)
	if err != nil {
		return nil, err
	}
	if game.TemplateID == nil || *game.TemplateID == "" {
		return nil, fmt.Errorf("%w: game has no template", postgres.ErrInvalidValue)
	}
	tmpl, err := s.Store.TemplateByID(ctx, *game.TemplateID)
	if err != nil {
		return nil, err
	}
	questions, err := extractQuizQuestions(tmpl.Data)
	if err != nil {
		return nil, err
	}
	if len(questions) == 0 {
		return nil, fmt.Errorf("%w: game has no questions", postgres.ErrInvalidValue)
	}

	var seed int64
	if configBool(game.Config, "shuffleQuestions", false) {
		seed = time.Now().UTC().UnixNano()
		rng := rand.New(rand.NewSource(seed))
		rng.Shuffle(len(questions), func(i, j int) {
			questions[i], questions[j] = questions[j], questions[i]
		})
	}

	aspects, err := s.computeWrongPictureAspects(ctx, questions)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	nowMs := now.UnixMilli()
	snapshot := models.SoloRunSnapshot{
		Questions:         questions,
		Aspects:           aspects,
		CurrentIndex:      0,
		Streak:            0,
		Score:             0,
		CorrectCount:      0,
		TotalTimeMs:       0,
		QuestionStartedAt: nowMs,
		Answers:           []models.SoloRunAnswerRecord{},
	}
	run := &models.SoloRun{
		GameID:    game.ID,
		PlayerID:  playerID,
		Status:    models.SoloRunStatusInProgress,
		Seed:      seed,
		Snapshot:  snapshot,
		Stats:     buildRunStats(snapshot),
		StartedAt: now,
	}
	runToken, err := s.Store.CreateSoloRun(ctx, run)
	if err != nil {
		return nil, err
	}
	game.QuestionCount = len(questions)

	return &models.StartSoloRunResponse{
		RunID:             run.ID,
		RunToken:          runToken,
		Game:              *game,
		TotalQuestions:    len(questions),
		CurrentIndex:      0,
		Score:             0,
		Streak:            0,
		QuestionStartedAt: nowMs,
		ServerNowMs:       nowMs,
		CurrentQuestion:   models.PublicQuizQuestion(questions[0]),
	}, nil
}

func (s *SoloService) GetRun(ctx context.Context, runID, runToken string) (*models.GetSoloRunResponse, error) {
	run, err := s.Store.GetSoloRun(ctx, runID, runToken)
	if err != nil {
		return nil, err
	}
	game, err := s.Store.GetSoloGameBySlugOrID(ctx, run.GameID)
	if err != nil {
		return nil, err
	}
	resp := &models.GetSoloRunResponse{
		RunID:          run.ID,
		Status:         run.Status,
		Game:           *game,
		TotalQuestions: len(run.Snapshot.Questions),
		CurrentIndex:   run.Snapshot.CurrentIndex,
		Score:          run.Snapshot.Score,
		Streak:         run.Snapshot.Streak,
		CorrectCount:   run.Snapshot.CorrectCount,
		TotalTimeMs:    run.Snapshot.TotalTimeMs,
		ServerNowMs:    time.Now().UTC().UnixMilli(),
	}
	if run.Status == models.SoloRunStatusInProgress && run.Snapshot.CurrentIndex < len(run.Snapshot.Questions) {
		resp.QuestionStartedAt = run.Snapshot.QuestionStartedAt
		resp.CurrentQuestion = models.PublicQuizQuestion(run.Snapshot.Questions[run.Snapshot.CurrentIndex])
	} else {
		summary := buildRunSummary(run.Snapshot)
		resp.Summary = &summary
	}
	return resp, nil
}

func (s *SoloService) SubmitAnswer(ctx context.Context, runID, runToken string, req models.SubmitSoloAnswerRequest) (*models.SubmitSoloAnswerResponse, error) {
	unlock := s.lockRun(runID)
	defer unlock()

	run, err := s.Store.GetSoloRun(ctx, runID, runToken)
	if err != nil {
		return nil, err
	}
	if run.Status != models.SoloRunStatusInProgress {
		return nil, postgres.ErrConflict
	}
	snap := run.Snapshot
	if req.QuestionIndex != snap.CurrentIndex || snap.CurrentIndex < 0 || snap.CurrentIndex >= len(snap.Questions) {
		return nil, postgres.ErrConflict
	}
	game, err := s.Store.GetSoloGameBySlugOrID(ctx, run.GameID)
	if err != nil {
		return nil, err
	}

	q := snap.Questions[snap.CurrentIndex]
	now := time.Now().UTC()
	var (
		points  int
		indices []int
		val     float64
		guesses []models.PlayerGuess
	)
	if !req.TimedOut {
		data := buildScoringData(req)
		aspect := snap.Aspects[snap.CurrentIndex]
		if aspect <= 0 {
			aspect = 1
		}
		window := models.QuestionWindow{
			QuestionIndex: int64(snap.CurrentIndex),
			StartTime:     snap.QuestionStartedAt / 1000,
		}
		useTimers := configBool(game.Config, "useQuestionTimers", true)
		var valid bool
		points, indices, val, guesses, valid = scoring.ScoreQuizAnswerWithOptions(
			q, data, window, now, snap.Streak, aspect, scoring.QuizScoreOptions{Untimed: !useTimers},
		)
		if !valid {
			return nil, fmt.Errorf("%w: invalid answer payload", postgres.ErrInvalidValue)
		}
	}

	correct := points > 0
	elapsedMs := now.UnixMilli() - snap.QuestionStartedAt
	if elapsedMs < 0 {
		elapsedMs = 0
	}

	snap.Score += points
	snap.TotalTimeMs += elapsedMs
	if correct {
		snap.Streak++
		snap.CorrectCount++
	} else {
		snap.Streak = 0
	}

	record := models.SoloRunAnswerRecord{
		QuestionIndex: snap.CurrentIndex,
		QuestionID:    q.ID,
		Correct:       correct,
		PointsEarned:  points,
		TimeMs:        elapsedMs,
		AnswerIndices: indices,
		Guesses:       guesses,
	}
	if req.AnswerValue != nil {
		v := val
		record.AnswerValue = &v
	}
	snap.Answers = append(snap.Answers, record)
	snap.CurrentIndex++

	finished := snap.CurrentIndex >= len(snap.Questions)
	primaryValue, secondaryValue := computeRunValues(snap)
	stats := buildRunStats(snap)

	resp := &models.SubmitSoloAnswerResponse{
		Correct:      correct,
		PointsEarned: points,
		TotalScore:   snap.Score,
		Streak:       snap.Streak,
		Finished:     finished,
		CurrentIndex: snap.CurrentIndex,
	}
	if configBool(game.Config, "showCorrectAnswer", true) {
		resp.CorrectAnswer = extractCorrectAnswer(q)
	}

	if !finished {
		nextStart := now.UnixMilli()
		snap.QuestionStartedAt = nextStart
		if err := s.Store.UpdateSoloRunSnapshot(ctx, run.ID, snap, primaryValue, secondaryValue, stats); err != nil {
			return nil, err
		}
		resp.NextQuestion = models.PublicQuizQuestion(snap.Questions[snap.CurrentIndex])
		resp.QuestionStartedAt = nextStart
		resp.ServerNowMs = nextStart
		return resp, nil
	}

	isNewBest, rank, err := s.Store.CompleteSoloRun(ctx, run.ID, models.SoloRunStatusCompleted, snap, primaryValue, secondaryValue, stats)
	if err != nil {
		return nil, err
	}
	summary := buildRunSummary(snap)
	resp.Summary = &summary
	resp.IsNewBest = isNewBest
	resp.Rank = rank
	resp.ServerNowMs = now.UnixMilli()
	if game.LeaderboardEnabled {
		if lb, lbErr := s.Store.GetSoloLeaderboard(ctx, game.ID, "default", 10, 0, run.PlayerID); lbErr == nil {
			resp.LeaderboardTop = lb.Entries
		}
	}
	return resp, nil
}

// AdvanceRun resets QuestionStartedAt for the current question when the player advances past feedback.
func (s *SoloService) AdvanceRun(ctx context.Context, runID, runToken string) (*models.AdvanceSoloRunResponse, error) {
	unlock := s.lockRun(runID)
	defer unlock()

	run, err := s.Store.GetSoloRun(ctx, runID, runToken)
	if err != nil {
		return nil, err
	}
	if run.Status != models.SoloRunStatusInProgress {
		return nil, postgres.ErrConflict
	}
	snap := run.Snapshot
	if snap.CurrentIndex < 0 || snap.CurrentIndex >= len(snap.Questions) {
		return nil, postgres.ErrConflict
	}
	nowMs := time.Now().UTC().UnixMilli()
	snap.QuestionStartedAt = nowMs
	primaryValue, secondaryValue := computeRunValues(snap)
	stats := buildRunStats(snap)
	if err := s.Store.UpdateSoloRunSnapshot(ctx, run.ID, snap, primaryValue, secondaryValue, stats); err != nil {
		return nil, err
	}
	return &models.AdvanceSoloRunResponse{
		CurrentIndex:      snap.CurrentIndex,
		QuestionStartedAt: nowMs,
		ServerNowMs:       nowMs,
	}, nil
}

func (s *SoloService) FinishRun(ctx context.Context, runID, runToken string) (*models.FinishSoloRunResponse, error) {
	unlock := s.lockRun(runID)
	defer unlock()

	run, err := s.Store.GetSoloRun(ctx, runID, runToken)
	if err != nil {
		return nil, err
	}
	if run.Status != models.SoloRunStatusInProgress {
		return nil, postgres.ErrConflict
	}
	snap := run.Snapshot
	primaryValue, secondaryValue := computeRunValues(snap)
	stats := buildRunStats(snap)
	isNewBest, rank, err := s.Store.CompleteSoloRun(ctx, run.ID, models.SoloRunStatusAbandoned, snap, primaryValue, secondaryValue, stats)
	if err != nil {
		return nil, err
	}
	return &models.FinishSoloRunResponse{
		RunID:     run.ID,
		Status:    models.SoloRunStatusAbandoned,
		Summary:   buildRunSummary(snap),
		IsNewBest: isNewBest,
		Rank:      rank,
	}, nil
}

func (s *SoloService) computeWrongPictureAspects(ctx context.Context, questions []models.QuizQuestion) (map[int]float64, error) {
	aspects := make(map[int]float64)
	for i, q := range questions {
		if q.Type != models.QuestionTypeWrongPictures {
			continue
		}
		if q.ImageID == nil || strings.TrimSpace(*q.ImageID) == "" {
			aspects[i] = 1
			continue
		}
		media, err := s.Store.Media(ctx, *q.ImageID)
		if err != nil || media.Width <= 0 || media.Height <= 0 {
			aspects[i] = 1
			continue
		}
		aspects[i] = float64(media.Width) / float64(media.Height)
	}
	return aspects, nil
}

func extractQuizQuestions(data map[string]any) ([]models.QuizQuestion, error) {
	if data == nil {
		return nil, nil
	}
	raw, ok := data["questions"]
	if !ok || raw == nil {
		return nil, nil
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var questions []models.QuizQuestion
	if err := json.Unmarshal(b, &questions); err != nil {
		return nil, err
	}
	return questions, nil
}

func buildScoringData(req models.SubmitSoloAnswerRequest) map[string]any {
	data := map[string]any{}
	if req.AnswerIndex != nil {
		data["answerIndex"] = float64(*req.AnswerIndex)
	}
	if req.AnswerIndices != nil {
		items := make([]any, len(req.AnswerIndices))
		for i, idx := range req.AnswerIndices {
			items[i] = float64(idx)
		}
		data["answerIndices"] = items
	}
	if req.AnswerValue != nil {
		data["answerValue"] = *req.AnswerValue
	}
	if req.Guesses != nil {
		items := make([]any, len(req.Guesses))
		for i, g := range req.Guesses {
			items[i] = g
		}
		data["guesses"] = items
	}
	return data
}

func extractCorrectAnswer(q models.QuizQuestion) any {
	switch q.Type {
	case models.QuestionTypeMultiSelect:
		return q.CorrectIndices
	case models.QuestionTypeNumber:
		return q.CorrectNumber
	case models.QuestionTypeRange:
		return q.CorrectValue
	case models.QuestionTypeWrongPictures:
		if q.WrongPictureConfig != nil {
			return q.WrongPictureConfig.Targets
		}
		return nil
	default:
		return q.CorrectIndex
	}
}

func computeRunValues(snap models.SoloRunSnapshot) (primary int64, secondary int64) {
	primary = int64(snap.Score)
	// Higher secondary_value wins tie-breakers: more correct answers, then faster total time.
	secondary = int64(snap.CorrectCount)*10_000_000_000 - snap.TotalTimeMs
	return primary, secondary
}

func accuracyPercent(correct, total int) float64 {
	if total <= 0 {
		return 0
	}
	return float64(int(float64(correct)/float64(total)*1000+0.5)) / 10
}

func buildRunStats(snap models.SoloRunSnapshot) map[string]any {
	total := len(snap.Questions)
	return map[string]any{
		"correctCount":    snap.CorrectCount,
		"totalQuestions":  total,
		"totalTimeMs":     snap.TotalTimeMs,
		"accuracyPercent": accuracyPercent(snap.CorrectCount, total),
	}
}

func buildRunSummary(snap models.SoloRunSnapshot) models.SoloRunSummary {
	total := len(snap.Questions)
	return models.SoloRunSummary{
		Score:           snap.Score,
		CorrectCount:    snap.CorrectCount,
		TotalQuestions:  total,
		TotalTimeMs:     snap.TotalTimeMs,
		AccuracyPercent: accuracyPercent(snap.CorrectCount, total),
	}
}

func configBool(cfg map[string]any, key string, fallback bool) bool {
	if cfg == nil {
		return fallback
	}
	val, ok := cfg[key].(bool)
	if !ok {
		return fallback
	}
	return val
}
