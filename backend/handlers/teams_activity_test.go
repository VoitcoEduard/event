package handlers

import (
	"encoding/json"
	"github.com/user/go-expo-sample/backend/models"
	"strings"
	"testing"
)

func TestPublicTeamsProjectionDoesNotLeakDeviceIdentity(t *testing.T) {
	a := &models.TeamsActivity{
		EventID:  "e",
		ModuleID: "m",
		Config: models.TeamsConfig{
			Roles: []models.TeamRole{
				{ID: "responder", Name: "Responder", Description: "Answers questions"},
				{ID: "checker", Name: "Checker"},
			},
		},
		Teams:    []models.ActivityTeam{{ID: "blue", Name: "Blue"}},
		Entrants: []models.TeamsEntrant{{ParticipantID: "secret-device", Name: "Anna", TeamID: "blue"}, {ParticipantID: "other-device", Name: "Bob", TeamID: "blue"}},
		Awards:   []models.TeamAward{{ID: "award", RequestID: "private-request", ActorID: "private-admin", TeamID: "blue", Points: 20, Recipients: []string{"secret-device"}}},
		RoleAssignments: []models.TeamRoleAssignment{
			{TeamID: "blue", RoleID: "responder", ParticipantID: "secret-device"},
			{TeamID: "blue", RoleID: "checker", ParticipantID: "other-device"},
		},
	}
	data, err := json.Marshal(publicTeamsState(a, "secret-device", 35))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"secret-device", "other-device", "private-request", "private-admin", "recipients", "actorId"} {
		if strings.Contains(string(data), secret) {
			t.Fatalf("public state leaked %s", secret)
		}
	}
	if !strings.Contains(string(data), `"myPoints":20`) || !strings.Contains(string(data), `"forYou":true`) {
		t.Fatal("personal award projection missing")
	}
	if !strings.Contains(string(data), `"myRoleId":"responder"`) || !strings.Contains(string(data), `"holderName":"Bob"`) {
		t.Fatalf("role projection missing: %s", string(data))
	}
	anonymous, _ := json.Marshal(publicTeamsState(a, "", 0))
	if strings.Contains(string(anonymous), `"forYou":true`) || strings.Contains(string(anonymous), `"isMe":true`) {
		t.Fatal("projector claimed personal awards or roles")
	}
}

func TestProjectorPresentationPayloadHidesAnswersUntilRevealed(t *testing.T) {
	mod := &models.Module{
		ID:   "m",
		Type: models.ModuleTypeTeams,
		Data: map[string]any{
			"quizPresentation": map[string]any{
				"templateId": "tpl-1",
				"title":      "Bible Trivia",
				"questions": []map[string]any{
					{
						"id":           "q1",
						"type":         "classic",
						"text":         "Who built the ark?",
						"answers":      []string{"Noah", "Moses", "David", "Paul"},
						"correctIndex": 0,
					},
					{
						"id":            "q2",
						"type":          "number",
						"text":          "How many books are in the Bible?",
						"correctNumber": 66,
					},
				},
			},
		},
	}

	qp := quizPresentationFromModule(mod)
	if qp == nil || len(qp.Questions) != 2 || qp.Title != "Bible Trivia" {
		t.Fatalf("unexpected parsed presentation: %+v", qp)
	}

	a := &models.TeamsActivity{
		EventID:      "e",
		ModuleID:     "m",
		Presentation: &models.TeamsPresentationState{View: "question", QuestionIndex: 0},
	}

	// Player state must not contain presentation questions.
	playerJSON, _ := json.Marshal(publicTeamsState(a, "p1", 0))
	if strings.Contains(string(playerJSON), "Who built the ark?") {
		t.Fatal("player state leaked quiz presentation content")
	}

	// Projector during "question" view must include prompt/answers but NOT correctIndex.
	qPayload := projectorPresentationPayload(a, qp)
	qBytes, _ := json.Marshal(qPayload)
	if !strings.Contains(string(qBytes), "Who built the ark?") {
		t.Fatalf("question slide missing prompt: %s", string(qBytes))
	}
	if strings.Contains(string(qBytes), "correctIndex") {
		t.Fatalf("question view leaked correctIndex: %s", string(qBytes))
	}

	// Projector during "answer" view must reveal correctIndex (including 0!).
	a.Presentation.View = "answer"
	aPayload := projectorPresentationPayload(a, qp)
	aBytes, _ := json.Marshal(aPayload)
	if !strings.Contains(string(aBytes), `"correctIndex":0`) {
		t.Fatalf("answer view missing correctIndex=0: %s", string(aBytes))
	}

	// Number question: hide correctNumber on question, reveal on answer.
	a.Presentation = &models.TeamsPresentationState{View: "question", QuestionIndex: 1}
	numQBytes, _ := json.Marshal(projectorPresentationPayload(a, qp))
	if strings.Contains(string(numQBytes), "correctNumber") {
		t.Fatalf("number question view leaked correctNumber: %s", string(numQBytes))
	}
	a.Presentation.View = "answer"
	numABytes, _ := json.Marshal(projectorPresentationPayload(a, qp))
	if !strings.Contains(string(numABytes), `"correctNumber":66`) {
		t.Fatalf("number answer view missing correctNumber: %s", string(numABytes))
	}

	// Teams scoreboard view must omit slide payload.
	a.Presentation = &models.TeamsPresentationState{View: "teams", QuestionIndex: 1}
	teamsBytes, _ := json.Marshal(projectorPresentationPayload(a, qp))
	if strings.Contains(string(teamsBytes), `"slide"`) {
		t.Fatalf("teams view unexpectedly included slide: %s", string(teamsBytes))
	}
}

func TestTeamsStreamScopeCoalescing(t *testing.T) {
	key := teamsStreamKey("e-scope", "m-scope")
	ch := make(chan teamsStreamEvent, 1)
	teamsSubscribers.Lock()
	teamsSubscribers.groups[key] = map[chan teamsStreamEvent]bool{ch: true}
	teamsSubscribers.Unlock()
	defer func() {
		teamsSubscribers.Lock()
		delete(teamsSubscribers.groups, key)
		teamsSubscribers.Unlock()
	}()

	notifyTeamsSubscribersScoped("e-scope", "m-scope", 10, "presentation")
	ev := <-ch
	if ev.revision != 10 || ev.scope != "presentation" {
		t.Fatalf("unexpected scoped event: %+v", ev)
	}

	// Unread "all" must not be downgraded by a subsequent "presentation" event.
	notifyTeamsSubscribersScoped("e-scope", "m-scope", 11, "all")
	notifyTeamsSubscribersScoped("e-scope", "m-scope", 12, "presentation")
	ev = <-ch
	if ev.revision != 12 || ev.scope != "all" {
		t.Fatalf("expected coalesced 'all' event at rev 12, got %+v", ev)
	}
}
