package handlers

import (
	"testing"

	"github.com/user/go-expo-sample/backend/models"
)

func TestPublicSimpleQuizStateAudioPrivacy(t *testing.T) {
	sess := &models.SimpleQuizSession{
		EventID:      "ev1",
		ModuleID:     "mod1",
		Status:       models.SimpleQuizStateQuestionOpen,
		CurrentIndex: 0,
		Questions: []models.SimpleQuizQuestionSnapshot{
			{
				ID:     "q1",
				Text:   "Name this tune",
				Points: 100,
				AudioClips: []models.AudioClip{
					{ID: "c1", MediaID: "media-secret-1", Label: "Clip A"},
				},
			},
		},
		Players:  map[string]*models.SimpleQuizPlayer{},
		Revealed: map[int]bool{},
	}

	// Player view must NOT expose audioClips / mediaIds, only hasAudio and audioCount.
	playerState := publicSimpleQuizState(sess, "player", "")
	if playerState["audioOutput"] != "projector" {
		t.Fatalf("expected default audioOutput=projector, got %v", playerState["audioOutput"])
	}
	pq, ok := playerState["question"].(map[string]any)
	if !ok || pq == nil {
		t.Fatalf("expected player question payload")
	}
	if pq["hasAudio"] != true || pq["audioCount"] != 1 {
		t.Fatalf("expected hasAudio=true audioCount=1, got %v %v", pq["hasAudio"], pq["audioCount"])
	}
	if _, leaked := pq["audioClips"]; leaked {
		t.Fatalf("player view must not expose audioClips")
	}

	// Projector view MUST include audioClips.
	projState := publicSimpleQuizState(sess, "projector", "")
	projQ, _ := projState["question"].(map[string]any)
	clips, ok := projQ["audioClips"].([]models.AudioClip)
	if !ok || len(clips) != 1 || clips[0].MediaID != "media-secret-1" {
		t.Fatalf("expected projector view to include audioClips, got %#v", projQ["audioClips"])
	}

	// Host view MUST include audioClips in questions list.
	hostState := publicSimpleQuizState(sess, "host", "")
	hostQs, _ := hostState["questions"].([]map[string]any)
	if len(hostQs) != 1 {
		t.Fatalf("expected 1 host question, got %d", len(hostQs))
	}
	hostClips, ok := hostQs[0]["audioClips"].([]models.AudioClip)
	if !ok || len(hostClips) != 1 || hostClips[0].MediaID != "media-secret-1" {
		t.Fatalf("expected host view to include audioClips, got %#v", hostQs[0]["audioClips"])
	}
}
