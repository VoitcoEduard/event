package hub

import (
	"encoding/json"
	"testing"

	"github.com/user/go-expo-sample/backend/models"
)

func TestSendToEventPlayerTargetsOnlyMatchingPlayer(t *testing.T) {
	h := NewQuizHub(Dependencies{})

	dup := &Client{hub: h, send: make(chan []byte, 4), EventID: "evt-1", PlayerID: "dup-1", ModuleID: "m1"}
	otherPlayer := &Client{hub: h, send: make(chan []byte, 4), EventID: "evt-1", PlayerID: "other-1", ModuleID: "m1"}
	host := &Client{hub: h, send: make(chan []byte, 4), EventID: "evt-1", PlayerID: "dup-1", IsHost: true, ModuleID: "m1"}
	projector := &Client{hub: h, send: make(chan []byte, 4), EventID: "evt-1", PlayerID: "dup-1", IsProjector: true, ModuleID: "m1"}
	sqDup := &Client{hub: h, send: make(chan []byte, 4), ModuleID: "sq-mod", PlayerID: "sq-p1"}
	sqOther := &Client{hub: h, send: make(chan []byte, 4), ModuleID: "sq-mod", PlayerID: "sq-p2"}

	h.mu.Lock()
	h.clients[dup] = true
	h.clients[otherPlayer] = true
	h.clients[host] = true
	h.clients[projector] = true
	h.clients[sqDup] = true
	h.clients[sqOther] = true
	h.simpleQuizSessions["sq-mod"] = &models.SimpleQuizSession{
		EventID:  "evt-1",
		ModuleID: "sq-mod",
		Players: map[string]*models.SimpleQuizPlayer{
			"sq-p1": {ID: "sq-p1", ParticipantID: "dup-1"},
			"sq-p2": {ID: "sq-p2", ParticipantID: "other-1"},
		},
	}
	h.mu.Unlock()

	h.SendToEventPlayer("evt-1", "dup-1", ServerMessage{
		Type:    "participant:relink",
		Payload: map[string]any{"eventId": "evt-1", "fromUserId": "dup-1", "relinkId": "r-1"},
	})

	if len(dup.send) != 1 {
		t.Fatalf("dup client got %d messages, want 1", len(dup.send))
	}
	if len(sqDup.send) != 1 {
		t.Fatalf("sqDup client got %d messages, want 1", len(sqDup.send))
	}
	for name, c := range map[string]*Client{
		"otherPlayer": otherPlayer,
		"host":        host,
		"projector":   projector,
		"sqOther":     sqOther,
	} {
		if len(c.send) != 0 {
			t.Errorf("%s received %d messages, want 0", name, len(c.send))
		}
	}

	var decoded ServerMessage
	if err := json.Unmarshal(<-dup.send, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Type != "participant:relink" {
		t.Fatalf("type = %q, want participant:relink", decoded.Type)
	}
}

func TestMigrateSessionPlayerMergesAndRemovesDuplicate(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	liveClient := &Client{
		hub:         h,
		send:        make(chan []byte, 4),
		EventID:     "evt-1",
		ModuleID:    "mod-1",
		PlayerID:    "dup-1",
		Nickname:    "Dup",
		quizBinding: &quizPlayerBinding{eventID: "evt-1", moduleID: "mod-1", playerID: "dup-1"},
	}
	h.mu.Lock()
	h.clients[liveClient] = true
	h.sessions["mod-1"] = &models.QuizSession{
		EventID:  "evt-1",
		ModuleID: "mod-1",
		Players: map[string]*models.Player{
			"dup-1":  {ID: "dup-1", Nickname: "Dup", Score: 300},
			"orig-1": {ID: "orig-1", Nickname: "Orig", Score: 200},
		},
		Streaks:       map[string]int{"dup-1": 4, "orig-1": 2},
		PlayerSignals: []models.PlayerSignal{{PlayerID: "dup-1", QuestionIndex: 0}},
	}
	h.sessions["mod-2"] = &models.QuizSession{
		EventID:  "evt-1",
		ModuleID: "mod-2",
		Players: map[string]*models.Player{
			"dup-1": {ID: "dup-1", Nickname: "Dup", Score: 150},
		},
		Streaks: map[string]int{"dup-1": 3},
	}
	h.simpleQuizSessions["sq-1"] = &models.SimpleQuizSession{
		EventID:  "evt-1",
		ModuleID: "sq-1",
		Players: map[string]*models.SimpleQuizPlayer{
			"sq-p1": {ID: "sq-p1", ParticipantID: "dup-1"},
		},
	}
	h.mu.Unlock()

	h.MigrateSessionPlayer("evt-1", "dup-1", "orig-1", "Original Name")

	h.mu.RLock()
	defer h.mu.RUnlock()

	if _, exists := h.sessions["mod-1"].Players["dup-1"]; exists {
		t.Fatal("dup-1 still in mod-1 players")
	}
	if p := h.sessions["mod-1"].Players["orig-1"]; p == nil || p.Score != 300 || p.Nickname != "Original Name" {
		t.Fatalf("mod-1 orig-1 = %+v, want score 300 and updated nickname", p)
	}
	if got := h.sessions["mod-1"].Streaks["orig-1"]; got != 4 {
		t.Fatalf("mod-1 orig-1 streak = %d, want 4", got)
	}
	if _, exists := h.sessions["mod-1"].Streaks["dup-1"]; exists {
		t.Fatal("dup-1 streak still in mod-1")
	}
	if h.sessions["mod-1"].PlayerSignals[0].PlayerID != "orig-1" {
		t.Fatalf("signal playerID = %q, want orig-1", h.sessions["mod-1"].PlayerSignals[0].PlayerID)
	}
	if liveClient.PlayerID != "orig-1" || liveClient.Nickname != "Original Name" || liveClient.quizBinding.playerID != "orig-1" {
		t.Fatalf("liveClient not migrated: %+v", liveClient)
	}
	if _, exists := h.sessions["mod-2"].Players["dup-1"]; exists {
		t.Fatal("dup-1 still in mod-2 players")
	}
	if p := h.sessions["mod-2"].Players["orig-1"]; p == nil || p.ID != "orig-1" || p.Score != 150 {
		t.Fatalf("mod-2 orig-1 = %+v, want moved score 150", p)
	}
	if got := h.sessions["mod-2"].Streaks["orig-1"]; got != 3 {
		t.Fatalf("mod-2 orig-1 streak = %d, want 3", got)
	}
	if got := h.simpleQuizSessions["sq-1"].Players["sq-p1"].ParticipantID; got != "orig-1" {
		t.Fatalf("simpleQuiz ParticipantID = %q, want orig-1", got)
	}
}
