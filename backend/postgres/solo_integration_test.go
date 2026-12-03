//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/user/go-expo-sample/backend/models"
)

func TestSoloGamesLifecycleAndLeaderboard(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	ctx, store := startDB(t)
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	tmpl := &models.Template{
		ID:          uuid.NewString(),
		Name:        "Solo Quiz Template",
		Description: "Test template",
		ModuleType:  models.ModuleTypeQuiz,
		Data: map[string]any{
			"questions": []models.QuizQuestion{
				{ID: "q1", Type: models.QuestionTypeClassic, Text: "Q1", Answers: []string{"A", "B"}, CorrectIndex: 0},
			},
		},
		SoloConfig: &models.TemplateSoloConfig{
			Enabled: true,
			Title:   "Solo Quiz Title",
		},
		CreatedAt: time.Now().UTC(),
	}
	if err := store.CreateTemplate(ctx, tmpl); err != nil {
		t.Fatalf("CreateTemplate: %v", err)
	}

	games, err := store.ListPublishedSoloGames(ctx)
	if err != nil || len(games) != 1 {
		t.Fatalf("ListPublishedSoloGames = %d, err=%v", len(games), err)
	}
	game := games[0]

	p, err := store.CreateSoloPlayer(ctx, "Player One")
	if err != nil {
		t.Fatalf("CreateSoloPlayer: %v", err)
	}

	run := &models.SoloRun{
		GameID:   game.ID,
		PlayerID: p.ID,
		Status:   models.SoloRunStatusInProgress,
		Snapshot: models.SoloRunSnapshot{CurrentIndex: 1},
	}
	if _, err := store.CreateSoloRun(ctx, run); err != nil {
		t.Fatalf("CreateSoloRun: %v", err)
	}
	isNewBest, rank, err := store.CompleteSoloRun(ctx, run.ID, models.SoloRunStatusCompleted, run.Snapshot, 100, 10, map[string]any{"correctCount": 1})
	if err != nil || !isNewBest || rank == nil || *rank != 1 {
		t.Fatalf("CompleteSoloRun isNewBest=%v rank=%v err=%v", isNewBest, rank, err)
	}

	// Updating player name also updates leaderboard display_name
	if _, err := store.UpdateSoloPlayerName(ctx, p.ID, p.PlayerToken, "Renamed One"); err != nil {
		t.Fatalf("UpdateSoloPlayerName: %v", err)
	}
	lb, err := store.GetSoloLeaderboard(ctx, game.ID, "default", 10, 0, p.ID)
	if err != nil || len(lb.Entries) != 1 || lb.Entries[0].DisplayName != "Renamed One" {
		t.Fatalf("GetSoloLeaderboard = %+v, err=%v", lb, err)
	}
}
