package services

import (
	"context"
	"errors"
	"testing"

	"github.com/user/go-expo-sample/backend/models"
)

func TestModuleFromTemplateDeepCopiesAndRegeneratesIDs(t *testing.T) {
	quizTpl := &models.Template{
		ID:         "tpl-quiz",
		Name:       "Sunday Trivia",
		ModuleType: models.ModuleTypeQuiz,
		Data: map[string]any{
			"questions": []any{
				map[string]any{"id": "orig-q1", "text": "Question 1"},
				map[string]any{"id": "orig-q2", "text": "Question 2"},
			},
		},
	}

	mod, err := ModuleFromTemplate(quizTpl, "  Custom Round  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mod.ID == "" {
		t.Fatal("expected generated module ID")
	}
	if mod.IsActive {
		t.Fatal("imported module should start inactive")
	}
	if mod.Name != "Custom Round" {
		t.Fatalf("name = %q, want Custom Round", mod.Name)
	}
	if mod.Type != models.ModuleTypeQuiz {
		t.Fatalf("type = %q, want quiz", mod.Type)
	}

	qs := mod.Data["questions"].([]any)
	q1 := qs[0].(map[string]any)
	if q1["id"] == "orig-q1" || q1["id"] == "" {
		t.Fatalf("expected regenerated question id, got %v", q1["id"])
	}
	// Mutating imported copy must not mutate source template.
	q1["text"] = "Mutated"
	origQs := quizTpl.Data["questions"].([]any)
	if origQs[0].(map[string]any)["text"] != "Question 1" {
		t.Fatal("source template data was mutated")
	}

	wpTpl := &models.Template{
		ID:         "tpl-wp",
		Name:       "Spot Errors",
		ModuleType: models.ModuleTypeWrongPictures,
		Data: map[string]any{
			"questions": []any{
				map[string]any{
					"id": "orig-r1",
					"wrongPictureConfig": map[string]any{
						"targets": []any{
							map[string]any{"id": "orig-t1", "x": 10, "y": 20},
						},
					},
				},
			},
		},
	}
	wpMod, err := ModuleFromTemplate(wpTpl, "")
	if err != nil {
		t.Fatalf("unexpected wrong_pictures error: %v", err)
	}
	if wpMod.Name != "Spot Errors" {
		t.Fatalf("wp name = %q, want Spot Errors", wpMod.Name)
	}
	wpRound := wpMod.Data["questions"].([]any)[0].(map[string]any)
	if wpRound["id"] == "orig-r1" || wpRound["type"] != "wrong_pictures" {
		t.Fatalf("unexpected wp round: %+v", wpRound)
	}
	wpTarget := wpRound["wrongPictureConfig"].(map[string]any)["targets"].([]any)[0].(map[string]any)
	if wpTarget["id"] == "orig-t1" || wpTarget["id"] == "" {
		t.Fatalf("expected regenerated target id, got %v", wpTarget["id"])
	}

	formTpl := &models.Template{
		ID:         "tpl-form",
		Name:       "Feedback Form",
		ModuleType: models.ModuleTypeForm,
		Data: map[string]any{
			"timeline": []any{
				map[string]any{"id": "orig-step-1", "type": "field"},
			},
		},
	}
	formMod, err := ModuleFromTemplate(formTpl, "")
	if err != nil {
		t.Fatalf("unexpected form error: %v", err)
	}
	step := formMod.Data["timeline"].([]any)[0].(map[string]any)
	if step["id"] == "orig-step-1" || step["id"] == "" {
		t.Fatalf("expected regenerated form step id, got %v", step["id"])
	}

	simpleTpl := &models.Template{
		ID:         "tpl-simple",
		Name:       "Audio Riddles",
		ModuleType: models.ModuleTypeSimpleQuiz,
		Data: map[string]any{
			"allowReveal": true,
			"audioOutput": "projector",
			"questions": []any{
				map[string]any{
					"id":                "orig-sq1",
					"text":              "Guess the song",
					"points":            75,
					"answers":           []any{"stale"},
					"correctAnswerText": "Melody",
					"audioClips": []any{
						map[string]any{"id": "orig-clip-1", "mediaId": "m-1", "label": "Intro"},
						map[string]any{"mediaId": "m-2", "label": "Chorus"},
					},
				},
			},
		},
	}
	simpleMod, err := ModuleFromTemplate(simpleTpl, "")
	if err != nil {
		t.Fatalf("unexpected simple_quiz error: %v", err)
	}
	if simpleMod.Type != models.ModuleTypeSimpleQuiz {
		t.Fatalf("simple type = %q, want simple_quiz", simpleMod.Type)
	}
	sq := simpleMod.Data["questions"].([]any)[0].(map[string]any)
	if sq["id"] == "orig-sq1" || sq["type"] != models.QuestionTypeSimpleText {
		t.Fatalf("unexpected simple_quiz question: %+v", sq)
	}
	if answers, ok := sq["answers"].([]any); !ok || len(answers) != 0 {
		t.Fatalf("expected cleared answers, got %#v", sq["answers"])
	}
	if _, hasLegacy := sq["points"]; hasLegacy {
		t.Fatalf("expected legacy points field to be removed, got %+v", sq)
	}
	sc, ok := sq["scoringConfig"].(map[string]any)
	if !ok || (sc["maxPoints"] != 75 && sc["maxPoints"] != float64(75)) {
		t.Fatalf("expected scoringConfig.maxPoints=75, got %#v", sq["scoringConfig"])
	}
	clips := sq["audioClips"].([]any)
	sqClip := clips[0].(map[string]any)
	if sqClip["id"] == "orig-clip-1" || sqClip["id"] == "" || sqClip["mediaId"] != "m-1" {
		t.Fatalf("unexpected simple_quiz clip: %+v", sqClip)
	}
	sqClip2 := clips[1].(map[string]any)
	if sqClip2["id"] == "" || sqClip2["id"] == nil || sqClip2["mediaId"] != "m-2" {
		t.Fatalf("expected generated id for clip without id, got %+v", sqClip2)
	}

	unsupported := &models.Template{
		ID:         "tpl-teams",
		Name:       "Teams",
		ModuleType: models.ModuleTypeTeams,
	}
	if _, err := ModuleFromTemplate(unsupported, ""); !errors.Is(err, ErrUnsupportedTemplateType) {
		t.Fatalf("expected ErrUnsupportedTemplateType, got %v", err)
	}
}

func TestCreateWithTemplatesAppendsImportedModulesAfterWelcome(t *testing.T) {
	ctx := context.Background()
	store := &mockEventStore{events: map[string]*models.Event{}}
	svc := &EventService{store: store}

	templates := []*models.Template{
		{
			ID:         "t1",
			Name:       "Warmup Quiz",
			ModuleType: models.ModuleTypeQuiz,
			Data:       map[string]any{"questions": []any{map[string]any{"id": "q1", "text": "Hi"}}},
		},
		{
			ID:         "t2",
			Name:       "Survey",
			ModuleType: models.ModuleTypeForm,
			Data:       map[string]any{"timeline": []any{map[string]any{"id": "s1", "type": "field"}}},
		},
	}

	ev := &models.Event{Name: "Youth Night", Language: "ru"}
	if err := svc.CreateWithTemplates(ctx, ev, templates); err != nil {
		t.Fatalf("CreateWithTemplates failed: %v", err)
	}

	if len(ev.Modules) != 3 {
		t.Fatalf("modules count = %d, want 3", len(ev.Modules))
	}
	if ev.Modules[0].Name != "Welcome" || !ev.Modules[0].IsActive {
		t.Fatalf("first module should be active Welcome, got %+v", ev.Modules[0])
	}
	if ev.Modules[1].Name != "Warmup Quiz" || ev.Modules[1].Type != models.ModuleTypeQuiz || ev.Modules[1].IsActive {
		t.Fatalf("unexpected second module: %+v", ev.Modules[1])
	}
	if ev.Modules[2].Name != "Survey" || ev.Modules[2].Type != models.ModuleTypeForm || ev.Modules[2].IsActive {
		t.Fatalf("unexpected third module: %+v", ev.Modules[2])
	}
	if len(ev.Slides) != 2 {
		t.Fatalf("expected default slides, got %d", len(ev.Slides))
	}
}
