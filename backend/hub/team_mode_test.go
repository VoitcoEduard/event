package hub

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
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
	h.mu.Unlock()

	blueMembers := []string{"anna", "bob"}
	anna := teamModeSignalClient(t, h, "m", "anna", &services.TeamAnswerRights{TeamID: "blue", TeamName: "Blue Team", TeamColor: "#3B82F6", MemberIDs: blueMembers, IsResponder: true, ResponderID: "anna", ResponderName: "Anna"})
	bob := teamModeSignalClient(t, h, "m", "bob", &services.TeamAnswerRights{TeamID: "blue", TeamName: "Blue Team", TeamColor: "#3B82F6", MemberIDs: blueMembers, ResponderID: "anna", ResponderName: "Anna"})
	cara := teamModeSignalClient(t, h, "m", "cara", &services.TeamAnswerRights{TeamID: "red", TeamName: "Red Team", TeamColor: "#EF4444", MemberIDs: []string{"cara"}, IsResponder: true, ResponderID: "cara", ResponderName: "Cara"})

	// Non-responder member is rejected before scoring.
	h.ProcessMessage(bob, signalMsg("run-team", "00000000-0000-4000-8000-0000000000b0"))
	if ack := drainAck(t, bob); ack["accepted"] != false || ack["reason"] != "not_responder" {
		t.Fatalf("non-responder ack = %v", ack)
	}

	// Responder answers correctly: accepted and recorded against the team actor.
	h.ProcessMessage(anna, signalMsg("run-team", "00000000-0000-4000-8000-0000000000a1"))
	if ack := drainAck(t, anna); ack["accepted"] != true {
		t.Fatalf("responder ack = %v", ack)
	}

	// Teammate Bob immediately receives a state:update reflecting the team's answer & score.
	select {
	case raw := <-bob.send:
		var msg ServerMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("bad teammate message: %v", err)
		}
		if msg.Type != "state:update" {
			t.Fatalf("teammate message type = %q, want state:update", msg.Type)
		}
		payload, _ := msg.Payload.(map[string]any)
		if payload["teamSourceModuleId"] != "relay" || payload["teamRoleId"] != "responder" {
			t.Fatalf("state:update missing team mode fields: %v", payload)
		}
		if payload["actorId"] != "blue" {
			t.Fatalf("teammate actorId = %v, want blue", payload["actorId"])
		}
		tc, _ := payload["teamContext"].(map[string]any)
		if tc["teamAnswered"] != true || tc["canAnswer"] != false || tc["inTeam"] != true {
			t.Fatalf("unexpected teammate teamContext = %v", tc)
		}
		if payload["teamAnswer"] == nil {
			t.Fatalf("expected teamAnswer in teammate state:update")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for teammate state:update")
	}

	// Role transfers to bob mid-question: team already answered.
	bob.teamRights = &services.TeamAnswerRights{TeamID: "blue", TeamName: "Blue Team", MemberIDs: blueMembers, IsResponder: true, ResponderID: "bob", ResponderName: "Bob"}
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
	if len(s.Players) != 2 || s.Players["blue"] == nil || s.Players["red"] == nil {
		t.Fatalf("session.Players should hold team actors only, got %+v", s.Players)
	}
	if s.Players["blue"].Nickname != "Blue Team" || s.Players["blue"].Score <= 0 {
		t.Fatalf("blue team actor = %+v", s.Players["blue"])
	}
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

func TestTeamModeNoTeamRejectedAndSyncPush(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.CreateSession("m", "e")

	h.mu.Lock()
	s := h.sessions["m"]
	s.RunID = "run-sync"
	s.State = "question-active"
	s.CurrentIndex = 0
	s.Questions = []models.QuizQuestion{
		{ID: "q0", Type: models.QuestionTypeWrongPictures, TimeLimit: 20, WrongPictureConfig: &models.WrongPictureConfig{
			MaxPoints: 500, TolerancePercent: 10,
			Targets: []models.WrongPictureTarget{{ID: "t1", XPercent: 50, YPercent: 50, Radius: 10}},
		}},
		{ID: "q1", Type: "classic", TimeLimit: 20, CorrectIndex: 1, Answers: []string{"no", "yes"}},
	}
	s.WrongPictureAspects = map[int]float64{0: 1}
	now := time.Now().Unix()
	s.QuestionWindows = []models.QuestionWindow{{QuestionIndex: 0, StartTime: now, EndTime: now + 20, GraceEndTime: now + 22}}
	s.TeamSourceModuleID = "relay"
	s.TeamRoleID = models.DefaultResponderRoleID
	h.mu.Unlock()

	// Unassigned device (no team) must be rejected with no_team and not added to Players.
	stranger := teamModeSignalClient(t, h, "m", "stranger", nil)
	stranger.teamRightsResolved = true
	h.ProcessMessage(stranger, []byte(`{"type":"player:signal","payload":{"questionIndex":0,"guesses":[{"xPercent":50,"yPercent":50}],"submissionId":"00000000-0000-4000-8000-0000000000f1","runId":"run-sync"}}`))
	if ack := drainAck(t, stranger); ack["accepted"] != false || ack["reason"] != "no_team" {
		t.Fatalf("no-team ack = %v, want no_team", ack)
	}

	anna := teamModeSignalClient(t, h, "m", "anna", nil)
	bob := teamModeSignalClient(t, h, "m", "bob", nil)

	// Live SyncTeamsActivity assigns Anna as responder for Blue team and pushes state:update to both phones.
	activity := &models.TeamsActivity{
		EventID:           "e",
		ModuleID:          "relay",
		Teams:             []models.ActivityTeam{{ID: "blue", Name: "Синие", Color: "#3B82F6"}},
		Entrants:          []models.TeamsEntrant{{ParticipantID: "anna", Name: "Anna", TeamID: "blue"}, {ParticipantID: "bob", Name: "Bob", TeamID: "blue"}},
		DefaultResponders: map[string]string{"blue": "anna"},
	}
	h.SyncTeamsActivity(activity)

	drainState := func(c *Client) map[string]any {
		t.Helper()
		select {
		case raw := <-c.send:
			var msg ServerMessage
			if err := json.Unmarshal(raw, &msg); err != nil {
				t.Fatalf("bad server msg: %v", err)
			}
			if msg.Type != "state:update" {
				t.Fatalf("got %q, want state:update", msg.Type)
			}
			p, _ := msg.Payload.(map[string]any)
			return p
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for state:update")
			return nil
		}
	}

	annaState := drainState(anna)
	bobState := drainState(bob)
	if annaTC, _ := annaState["teamContext"].(map[string]any); annaTC["canAnswer"] != true {
		t.Fatalf("anna should be responder after sync, got %v", annaTC)
	}
	if bobTC, _ := bobState["teamContext"].(map[string]any); bobTC["canAnswer"] != false || bobTC["responderName"] != "Anna" {
		t.Fatalf("bob should be observer after sync, got %v", bobTC)
	}

	// Anna submits wrong_pictures guesses; Bob receives teamAnswer.guesses.
	h.ProcessMessage(anna, []byte(`{"type":"player:signal","payload":{"questionIndex":0,"guesses":[{"xPercent":50,"yPercent":50}],"submissionId":"00000000-0000-4000-8000-0000000000a2","runId":"run-sync"}}`))
	if ack := drainAck(t, anna); ack["accepted"] != true {
		t.Fatalf("anna wrong_pictures ack = %v", ack)
	}
	bobAfterAnswer := drainState(bob)
	teamAns, _ := bobAfterAnswer["teamAnswer"].(map[string]any)
	guesses, _ := teamAns["guesses"].([]any)
	if len(guesses) != 1 {
		t.Fatalf("expected teammate to receive team guesses, got %v", teamAns)
	}

	// Role takeover by Bob before Q1: streak & score stay on the team actor!
	activity.DefaultResponders["blue"] = "bob"
	h.SyncTeamsActivity(activity)
	annaAfterTakeover := drainState(anna)
	bobAfterTakeover := drainState(bob)
	if tc, _ := annaAfterTakeover["teamContext"].(map[string]any); tc["canAnswer"] != false || tc["responderName"] != "Bob" {
		t.Fatalf("anna should lose responder after takeover, got %v", tc)
	}
	if tc, _ := bobAfterTakeover["teamContext"].(map[string]any); tc["canAnswer"] != true {
		t.Fatalf("bob should gain responder after takeover, got %v", tc)
	}

	h.mu.Lock()
	s.CurrentIndex = 1
	s.AnsweredPlayerIDs = make(map[string]struct{})
	s.AnsweredTeamIDs = make(map[string]struct{})
	s.QuestionWindows = append(s.QuestionWindows, models.QuestionWindow{QuestionIndex: 1, StartTime: now, EndTime: now + 20, GraceEndTime: now + 22})
	prevScore := s.Players["blue"].Score
	h.mu.Unlock()

	h.ProcessMessage(bob, []byte(`{"type":"player:signal","payload":{"questionIndex":1,"answerIndex":1,"submissionId":"00000000-0000-4000-8000-0000000000b2","runId":"run-sync"}}`))
	ack := drainAck(t, bob)
	if ack["accepted"] != true {
		t.Fatalf("bob Q1 ack = %v", ack)
	}
	if ack["streak"] != float64(2) {
		t.Fatalf("expected team streak=2 across handoff, got %v", ack["streak"])
	}
	h.mu.RLock()
	if s.Players["blue"].Score <= prevScore {
		t.Fatalf("expected blue team score to accumulate across handoff: prev=%d now=%d", prevScore, s.Players["blue"].Score)
	}
	if s.Players["stranger"] != nil || s.Players["anna"] != nil || s.Players["bob"] != nil {
		t.Fatalf("no individual participant actors should exist in team mode: %+v", s.Players)
	}
	h.mu.RUnlock()
}

func TestTeamModeGracePeriodDedupe(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.CreateSession("m", "e")

	h.mu.Lock()
	s := h.sessions["m"]
	s.RunID = "run-grace"
	s.State = "question-active"
	s.CurrentIndex = 0
	s.Questions = []models.QuizQuestion{{ID: "q0", Type: "classic", TimeLimit: 20, CorrectIndex: 1, Answers: []string{"no", "yes"}}}
	now := time.Now().Unix()
	// EndTime already passed, currently inside GraceEndTime.
	s.QuestionWindows = []models.QuestionWindow{{QuestionIndex: 0, StartTime: now - 21, EndTime: now - 1, GraceEndTime: now + 5}}
	s.TeamSourceModuleID = "relay"
	s.TeamRoleID = "responder"
	h.mu.Unlock()

	members := []string{"anna", "bob"}
	anna := teamModeSignalClient(t, h, "m", "anna", &services.TeamAnswerRights{TeamID: "blue", TeamName: "Blue", MemberIDs: members, IsResponder: true, ResponderID: "anna"})
	bob := teamModeSignalClient(t, h, "m", "bob", &services.TeamAnswerRights{TeamID: "blue", TeamName: "Blue", MemberIDs: members, IsResponder: true, ResponderID: "bob"})

	h.ProcessMessage(anna, signalMsg("run-grace", "00000000-0000-4000-8000-000000000011"))
	if ack := drainAck(t, anna); ack["accepted"] != true || ack["reason"] != "grace_period" {
		t.Fatalf("grace period ack = %v", ack)
	}
	h.ProcessMessage(bob, signalMsg("run-grace", "00000000-0000-4000-8000-000000000012"))
	if ack := drainAck(t, bob); ack["accepted"] != false || ack["reason"] != "team_already_answered" {
		t.Fatalf("second teammate in grace period ack = %v, want team_already_answered", ack)
	}
}

func TestTeamModeConcurrentSyncAndSignalsRace(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.CreateSession("m", "e")

	h.mu.Lock()
	s := h.sessions["m"]
	s.RunID = "run-race"
	s.State = "question-active"
	s.CurrentIndex = 0
	s.Questions = []models.QuizQuestion{{ID: "q0", Type: "classic", TimeLimit: 20, CorrectIndex: 1, Answers: []string{"no", "yes"}}}
	now := time.Now().Unix()
	s.QuestionWindows = []models.QuestionWindow{{QuestionIndex: 0, StartTime: now, EndTime: now + 20, GraceEndTime: now + 22}}
	s.TeamSourceModuleID = "relay"
	s.TeamRoleID = models.DefaultResponderRoleID
	h.mu.Unlock()

	anna := teamModeSignalClient(t, h, "m", "anna", nil)
	bob := teamModeSignalClient(t, h, "m", "bob", nil)
	// Drain channels continuously so buffers never block/close clients during stress.
	stopDrain := make(chan struct{})
	var drainWG sync.WaitGroup
	for _, c := range []*Client{anna, bob} {
		drainWG.Add(1)
		go func(cl *Client) {
			defer drainWG.Done()
			for {
				select {
				case <-stopDrain:
					return
				case _, ok := <-cl.send:
					if !ok {
						return
					}
				}
			}
		}(c)
	}

	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		for i := int64(1); i <= 40; i++ {
			responder := "anna"
			if i%2 == 0 {
				responder = "bob"
			}
			h.SyncTeamsActivity(&models.TeamsActivity{
				EventID:           "e",
				ModuleID:          "relay",
				Revision:          i,
				Teams:             []models.ActivityTeam{{ID: "blue", Name: "Blue", Color: "#3B82F6"}},
				Entrants:          []models.TeamsEntrant{{ParticipantID: "anna", Name: "Anna", TeamID: "blue"}, {ParticipantID: "bob", Name: "Bob", TeamID: "blue"}},
				DefaultResponders: map[string]string{"blue": responder},
			})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 30; i++ {
			h.ProcessMessage(anna, signalMsg("run-race", fmt.Sprintf("00000000-0000-4000-8000-00000000a%03d", i)))
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 30; i++ {
			h.ProcessMessage(bob, signalMsg("run-race", fmt.Sprintf("00000000-0000-4000-8000-00000000b%03d", i)))
		}
	}()
	wg.Wait()
	close(stopDrain)
	drainWG.Wait()

	h.mu.RLock()
	defer h.mu.RUnlock()
	if len(s.TeamAnswers) > 1 {
		t.Fatalf("at most 1 team answer allowed for Q0, got %d", len(s.TeamAnswers))
	}
}

func TestSetSessionTeamModeLobbyOnlyAndRebuild(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.CreateSession("m", "e")

	anna := teamModeSignalClient(t, h, "m", "anna", &services.TeamAnswerRights{TeamID: "blue", TeamName: "Blue", IsResponder: true, ResponderID: "anna"})
	anna.Nickname = "Anna"

	h.mu.Lock()
	s := h.sessions["m"]
	s.TeamSourceModuleID = "relay"
	s.TeamRoleID = models.DefaultResponderRoleID
	s.Players["blue"] = &models.Player{ID: "blue", Nickname: "Blue"}
	h.mu.Unlock()

	// Disable in lobby: rebuilds individual player entry from connected client.
	h.SetSessionTeamMode("m", services.TeamModeConfig{})
	h.mu.RLock()
	if s.TeamSourceModuleID != "" || s.Players["blue"] != nil || s.Players["anna"] == nil || s.Players["anna"].Nickname != "Anna" {
		h.mu.RUnlock()
		t.Fatalf("lobby disable failed to rebuild individual players: source=%q players=%+v", s.TeamSourceModuleID, s.Players)
	}
	h.mu.RUnlock()

	// Start in team mode with a stale individual player in lobby: must clear non-team entries and apply activity before broadcast.
	activity := &models.TeamsActivity{
		EventID:           "e",
		ModuleID:          "relay",
		Revision:          2,
		Teams:             []models.ActivityTeam{{ID: "blue", Name: "Blue", Color: "#3B82F6"}},
		Entrants:          []models.TeamsEntrant{{ParticipantID: "anna", Name: "Anna", TeamID: "blue"}},
		DefaultResponders: map[string]string{"blue": "anna"},
	}
	// Drain prior lobby messages.
	for len(anna.send) > 0 {
		<-anna.send
	}
	_, err := h.StartQuizSessionWithTeamActivity("m", "e", []models.QuizQuestion{{ID: "q0", Type: "classic", TimeLimit: 20, CorrectIndex: 1, Answers: []string{"no", "yes"}}}, nil, false, services.TeamModeConfig{SourceModuleID: "relay", RoleID: models.DefaultResponderRoleID}, activity)
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	h.mu.RLock()
	if s.Players["anna"] != nil || s.Players["blue"] == nil {
		h.mu.RUnlock()
		t.Fatalf("team start left mixed players: %+v", s.Players)
	}
	h.mu.RUnlock()

	// First state:update sent on start must already have inTeam:true & canAnswer:true (no observer flash).
	foundState := false
	for len(anna.send) > 0 {
		raw := <-anna.send
		var msg ServerMessage
		if err := json.Unmarshal(raw, &msg); err == nil && msg.Type == "state:update" {
			foundState = true
			p, _ := msg.Payload.(map[string]any)
			tc, _ := p["teamContext"].(map[string]any)
			if tc["inTeam"] != true || tc["canAnswer"] != true {
				t.Fatalf("first state:update flashed wrong teamContext: %v", tc)
			}
		}
	}
	if !foundState {
		t.Fatal("expected state:update on start")
	}

	// Mid-game toggle off must be ignored so active run stays consistent.
	h.SetSessionTeamMode("m", services.TeamModeConfig{})
	h.mu.RLock()
	if s.TeamSourceModuleID != "relay" || s.Players["blue"] == nil {
		h.mu.RUnlock()
		t.Fatalf("mid-game SetSessionTeamMode should be ignored: source=%q players=%+v", s.TeamSourceModuleID, s.Players)
	}
	h.mu.RUnlock()
}

func TestObserverReconnectDoesNotWipeScore(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.CreateSession("m", "e")

	h.mu.Lock()
	s := h.sessions["m"]
	s.RunID = "run-obs"
	s.State = "question-active"
	s.CurrentIndex = 0
	s.TeamSourceModuleID = "relay"
	h.mu.Unlock()

	obs := teamModeSignalClient(t, h, "m", "obs", nil)
	obs.teamRightsResolved = true

	h.ProcessMessage(obs, []byte(`{"type":"player:reconnect","payload":{"moduleId":"m","nickname":"Obs","lastKnownQuestionIndex":-1}}`))
	select {
	case raw := <-obs.send:
		var msg ServerMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("bad catchup msg: %v", err)
		}
		if msg.Type != "sync:catchup" {
			t.Fatalf("got %q, want sync:catchup", msg.Type)
		}
		p, _ := msg.Payload.(map[string]any)
		if p["hasActor"] != false {
			t.Fatalf("expected hasActor=false, got %v", p)
		}
		if _, hasScore := p["score"]; hasScore {
			t.Fatalf("observer catchup should omit score to avoid wiping client score, got %v", p)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for observer sync:catchup")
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
