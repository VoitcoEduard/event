package handlers

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/user/go-expo-sample/backend/models"
)

func TestPublicEventFiltersQuizSecretsWithoutChangingOriginal(t *testing.T) {
	quiz := models.Module{Type: models.ModuleTypeSimpleQuiz, Data: map[string]any{
		"judgeToken": "private-token", "allowAnswerReveal": true,
		"questions": []models.QuizQuestion{{Text: "secret question", JudgeNotes: "private note", CorrectAnswerText: "private answer"}},
	}}
	regular := models.Module{Type: models.ModuleTypeQuiz, Data: map[string]any{
		"judgeToken": "other-token", "questions": []models.QuizQuestion{{Text: "regular", CorrectIndex: 2, JudgeNotes: "private note", CorrectAnswerText: "private answer"}},
	}}
	teams := models.Module{Type: models.ModuleTypeTeams, Data: map[string]any{
		"teamsConfig": map[string]any{"method": "choice", "presets": []int{1, 5}},
		"quizPresentation": map[string]any{
			"title": "Teams Trivia",
			"questions": []map[string]any{{
				"id": "tq1", "type": "classic", "text": "presentation-secret-question",
				"answers": []string{"Alpha", "Beta"}, "correctIndex": 1,
			}},
		},
	}}
	event := models.Event{
		ID:               "evt-1",
		Pin:              "123456",
		OwnerUserID:      "secret-owner-id",
		SourceTemplateID: "secret-template-id",
		Modules:          []models.Module{quiz, regular, teams},
	}
	public, err := json.Marshal(publicEvent(event))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"private-token", "other-token", "secret question", "private note", "private answer", "secret-owner-id", "secret-template-id", "quizPresentation", "presentation-secret-question"} {
		if strings.Contains(string(public), secret) {
			t.Fatalf("public event contains %q: %s", secret, public)
		}
	}
	if !strings.Contains(string(public), `"teamsConfig"`) {
		t.Fatalf("public teams module lost teamsConfig: %s", public)
	}
	if strings.Contains(string(public), `"correctIndex"`) || strings.Contains(string(public), `"regular"`) {
		t.Fatalf("regular quiz questions leaked before start: %s", public)
	}
	original, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"private-token", "secret question", "private note", "private answer", "presentation-secret-question"} {
		if !strings.Contains(string(original), value) {
			t.Fatalf("projection changed administrator data: %s", original)
		}
	}
}
