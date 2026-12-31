package hub

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/user/go-expo-sample/backend/models"
)

func TestSimpleQuizTemplateAcceptsAudioOnlyQuestion(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	defer h.Shutdown()

	h.eventByModule = func(ctx context.Context, moduleID string) (*models.Event, error) {
		return &models.Event{
			ID: "ev1",
			Modules: []models.Module{
				{
					ID:   moduleID,
					Type: models.ModuleTypeSimpleQuiz,
					Name: "Sound Quiz",
					Data: map[string]any{
						"allowAnswerReveal": true,
						"audioOutput":       "both",
						"autoPlayAudio":     true,
						"questions": []models.QuizQuestion{
							{
								ID:            "q1",
								Type:          models.QuestionTypeSimpleText,
								Text:          "",
								ScoringConfig: models.ScoringConfig{MaxPoints: 100},
								AudioClips: []models.AudioClip{
									{ID: "c1", MediaID: "m1", Label: "  Intro  "},
									{ID: "c2", MediaID: "   ", Label: "Ignored"},
									{ID: "c3", MediaID: "m2"},
								},
							},
						},
					},
				},
			},
		}, nil
	}

	snaps, allowReveal, _, title, audioOutput, autoPlayAudio, autoAdvance, err := h.SimpleQuizTemplate(context.Background(), "mod1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !allowReveal || title != "Sound Quiz" || audioOutput != "both" || !autoPlayAudio || autoAdvance {
		t.Fatalf("unexpected metadata: allowReveal=%v title=%q audioOutput=%q autoPlayAudio=%v autoAdvance=%v", allowReveal, title, audioOutput, autoPlayAudio, autoAdvance)
	}
	if len(snaps) != 1 {
		t.Fatalf("expected 1 question snapshot, got %d", len(snaps))
	}
	if len(snaps[0].AudioClips) != 2 {
		t.Fatalf("expected 2 valid audio clips, got %d", len(snaps[0].AudioClips))
	}
	if snaps[0].AudioClips[0].MediaID != "m1" || snaps[0].AudioClips[0].Label != "Intro" {
		t.Fatalf("unexpected first clip: %+v", snaps[0].AudioClips[0])
	}
	if snaps[0].AudioClips[1].MediaID != "m2" {
		t.Fatalf("unexpected second clip: %+v", snaps[0].AudioClips[1])
	}
}

func TestSimpleQuizAudioBroadcastsOnlyToDisplays(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	defer h.Shutdown()

	host := &Client{hub: h, send: make(chan []byte, 4), ModuleID: "mod1", IsHost: true}
	projector := &Client{hub: h, send: make(chan []byte, 4), ModuleID: "mod1", IsProjector: true}
	player := &Client{hub: h, send: make(chan []byte, 4), ModuleID: "mod1", PlayerID: "p1"}

	h.mu.Lock()
	h.clients[host] = true
	h.clients[projector] = true
	h.clients[player] = true
	h.mu.Unlock()

	// Unauthenticated player attempting to send simple:audio via ProcessMessage must not broadcast.
	h.ProcessMessage(player, []byte(`{"type":"simple:audio","payload":{"moduleId":"mod1","action":"play_all","questionIndex":0,"clipIndex":0}}`))
	select {
	case msg := <-projector.send:
		t.Fatalf("projector should not receive audio from non-host, got %s", string(msg))
	default:
	}

	// Host triggers processSimpleAudio -> projector receives it, sender and player do not.
	h.processSimpleAudio(host, ClientMessage{
		Type: "simple:audio",
		Payload: map[string]interface{}{
			"moduleId":      "mod1",
			"action":        "play_all",
			"questionIndex": float64(2),
			"clipIndex":     float64(1),
		},
	})

	select {
	case raw := <-projector.send:
		var msg ServerMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("failed to unmarshal projector message: %v", err)
		}
		if msg.Type != "simple:audio" {
			t.Fatalf("got type %q, want simple:audio", msg.Type)
		}
		payload, _ := msg.Payload.(map[string]any)
		if payload["action"] != "play_all" || payload["questionIndex"] != float64(2) || payload["clipIndex"] != float64(1) {
			t.Fatalf("unexpected payload: %+v", payload)
		}
	default:
		t.Fatalf("expected projector to receive simple:audio")
	}

	select {
	case msg := <-host.send:
		t.Fatalf("host sender should not receive echo, got %s", string(msg))
	default:
	}

	select {
	case msg := <-player.send:
		t.Fatalf("player should not receive simple:audio, got %s", string(msg))
	default:
	}
}
