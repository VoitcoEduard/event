package hub

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/services"
)

func teamModeSignalClient(t *testing.T, h *QuizHub, moduleID, playerID string, rights *services.TeamAnswerRights) *Client {
	t.Helper()
	c := &Client{
		ModuleID:    moduleID,
		PlayerID:    playerID,
		quizBinding: &quizPlayerBinding{eventID: "e", moduleID: moduleID, playerID: playerID},
		send:        make(chan []byte, 64),
	}
	if rights != nil {
		c.teamRights = rights
		c.teamRightsResolved = true
	}
	h.Register(c)
	return c
}

func drainAck(t *testing.T, c *Client) map[string]any {
	t.Helper()
	for {
		select {
		case raw := <-c.send:
			var msg ServerMessage
			if err := json.Unmarshal(raw, &msg); err != nil {
				t.Fatalf("bad server message: %v", err)
			}
			if msg.Type == "answer:ack" {
				payload, _ := msg.Payload.(map[string]any)
				return payload
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for answer ack")
			return nil
		}
	}
}

func signalMsg(runID string, submission string) []byte {
	return []byte(fmt.Sprintf(`{"type":"player:signal","payload":{"questionIndex":0,"answerIndex":1,"submissionId":%q,"runId":%q}}`, submission, runID))
}

func TestTeamModeSignalGateAndDedupe(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.CreateSession("m", "e")

	h.mu.Lock()
	s := h.sessions["m"]
	s.RunID = "run-team"
	s.State = "question-active"
	s.CurrentIndex = 0
	s.Questions = []models.QuizQuestion{{ID: "q0", Type: "classic", TimeLimit: 20, CorrectIndex: 1, Answers: []string{"no", "yes"}}}
	now := time.Now().Unix()
	s.QuestionWindows = []models.QuestionWindow{{QuestionIndex: 0, StartTime: now, EndTime: now + 20, GraceEndTime: now + 22}}
	s.TeamSourceModuleID = "relay"
	s.TeamRoleID = "responder"
	s.Players["anna"] = &models.Player{ID: "anna", Nickname: "Anna"}
	s.Players["bob"] = &models.Player{ID: "bob", Nickname: "Bob"}
	s.Players["cara"] = &models.Player{ID: "cara", Nickname: "Cara"}
	h.mu.Unlock()

	blueMembers := []string{"anna", "bob"}
	anna := teamModeSignalClient(t, h, "m", "anna", &services.TeamAnswerRights{TeamID: "blue", MemberIDs: blueMembers, IsResponder: true, ResponderID: "anna"})
	bob := teamModeSignalClient(t, h, "m", "bob", &services.TeamAnswerRights{TeamID: "blue", MemberIDs: blueMembers, ResponderID: "anna", ResponderName: "Anna"})
	cara := teamModeSignalClient(t, h, "m", "cara", &services.TeamAnswerRights{TeamID: "red", MemberIDs: []string{"cara"}, IsResponder: true, ResponderID: "cara"})

	// Non-responder member is rejected before scoring.
	h.ProcessMessage(bob, signalMsg("run-team", "00000000-0000-4000-8000-0000000000b0"))
	if ack := drainAck(t, bob); ack["accepted"] != false || ack["reason"] != "not_responder" {
		t.Fatalf("non-responder ack = %v", ack)
	}

	// Responder answers correctly: accepted and recorded against the team.
	h.ProcessMessage(anna, signalMsg("run-team", "00000000-0000-4000-8000-0000000000a1"))
	if ack := drainAck(t, anna); ack["accepted"] != true {
		t.Fatalf("responder ack = %v", ack)
	}

	// Role transfers to bob mid-question: team already answered.
	bob.teamRights = &services.TeamAnswerRights{TeamID: "blue", MemberIDs: blueMembers, IsResponder: true, ResponderID: "bob"}
	h.ProcessMessage(bob, signalMsg("run-team", "00000000-0000-4000-8000-0000000000b1"))
	if ack := drainAck(t, bob); ack["accepted"] != false || ack["reason"] != "team_already_answered" {
		t.Fatalf("second team answer ack = %v", ack)
	}

	// Another team answers independently.
	h.ProcessMessage(cara, signalMsg("run-team", "00000000-0000-4000-8000-0000000000c1"))
	if ack := drainAck(t, cara); ack["accepted"] != true {
		t.Fatalf("other team ack = %v", ack)
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	if len(s.TeamAnswers) != 2 {
		t.Fatalf("team answers = %d, want 2", len(s.TeamAnswers))
	}
	first := s.TeamAnswers[0]
	if first.TeamID != "blue" || first.ResponderID != "anna" || first.Points <= 0 || strings.Join(first.RecipientIDs, ",") != "anna,bob" {
		t.Fatalf("first team answer = %+v", first)
	}
	if s.TeamAnswers[1].TeamID != "red" {
		t.Fatalf("second team answer = %+v", s.TeamAnswers[1])
	}
}

func TestTeamModeFailClosedOnRightsError(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.CreateSession("m", "e")

	h.mu.Lock()
	s := h.sessions["m"]
	s.RunID = "run-err"
	s.State = "question-active"
	s.CurrentIndex = 0
	s.Questions = []models.QuizQuestion{{ID: "q0", Type: "classic", TimeLimit: 20, CorrectIndex: 1, Answers: []string{"no", "yes"}}}
	now := time.Now().Unix()
	s.QuestionWindows = []models.QuestionWindow{{QuestionIndex: 0, StartTime: now, EndTime: now + 20, GraceEndTime: now + 22}}
	s.TeamSourceModuleID = "relay"
	s.Players["anna"] = &models.Player{ID: "anna", Nickname: "Anna"}
	h.mu.Unlock()

	anna := teamModeSignalClient(t, h, "m", "anna", nil)
	anna.teamRightsErr = true

	h.ProcessMessage(anna, signalMsg("run-err", "00000000-0000-4000-8000-0000000000e1"))
	if ack := drainAck(t, anna); ack["accepted"] != false || ack["reason"] != "team_rights_unavailable" {
		t.Fatalf("rights error ack = %v, want team_rights_unavailable", ack)
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if s.Players["anna"].Score != 0 || len(s.PlayerSignals) != 0 {
		t.Fatalf("failed-rights signal must not be scored: score=%d signals=%d", s.Players["anna"].Score, len(s.PlayerSignals))
	}
}

func TestBroadcastToSessionOrEventDoesNotDoubleDeliver(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)

	both := &Client{ModuleID: "m1", EventID: "e1", send: make(chan []byte, 4)}
	eventOnly := &Client{EventID: "e1", send: make(chan []byte, 4)}
	other := &Client{ModuleID: "m2", EventID: "e2", send: make(chan []byte, 4)}
	h.Register(both)
	h.Register(eventOnly)
	h.Register(other)

	h.BroadcastToSessionOrEvent("m1", "e1", ServerMessage{Type: "supply_hunt:state", Payload: map[string]any{"ok": true}})

	if len(both.send) != 1 {
		t.Fatalf("client matching both module and event got %d messages, want 1", len(both.send))
	}
	if len(eventOnly.send) != 1 {
		t.Fatalf("event-only client got %d messages, want 1", len(eventOnly.send))
	}
	if len(other.send) != 0 {
		t.Fatalf("unrelated client got %d messages, want 0", len(other.send))
	}
}
