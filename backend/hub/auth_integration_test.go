//go:build integration

package hub

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/services"
	"github.com/user/go-expo-sample/backend/testutils"
)

func TestWebSocketAdminCannotBeSelfAssigned(t *testing.T) {
	store := auth.Store{DB: testutils.SetupPostgres(t)}
	ctx := context.Background()
	user, err := store.UpsertGoogleUser(ctx, "issuer", "admin", "admin@example.test", "Admin")
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.DB.Pool.Exec(ctx, `UPDATE auth_users SET status='active' WHERE id=$1`, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	eventID, moduleID := uuid.NewString(), uuid.NewString()
	if err := store.DB.CreateEvent(ctx, &models.Event{
		ID:          eventID,
		Pin:         "901234",
		Kind:        models.EventKindQuickGame,
		OwnerUserID: user.ID,
		CreatedAt:   time.Now(),
		Modules:     []models.Module{{ID: moduleID, Type: models.ModuleTypeQuiz, Name: "Owned Quiz"}},
	}); err != nil {
		t.Fatal(err)
	}
	token, _, err := store.NewSession(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	service := &auth.Service{Store: store, Config: auth.Config{Mode: "dev", Environment: "development"}}
	hub := NewQuizHub(Dependencies{AuthService: service, Events: services.NewEventService(store.DB)})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { ServeWs(hub, w, r) }))
	defer server.Close()
	defer hub.Shutdown()
	service.Config.BaseURL = server.URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	connect := func(cookie string) *websocket.Conn {
		t.Helper()
		header := http.Header{"Origin": []string{server.URL}}
		if cookie != "" {
			header.Set("Cookie", "admin_session_dev="+cookie)
		}
		conn, resp, err := websocket.DefaultDialer.Dial(wsURL, header)
		if err != nil {
			t.Fatalf("dial: %v (%v)", err, resp)
		}
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		return conn
	}
	for _, kind := range []string{"host:join"} {
		conn := connect("")
		payload := `{"type":"` + kind + `","payload":{"moduleId":"` + moduleID + `","eventId":"` + eventID + `"}}`
		if err := conn.WriteMessage(websocket.TextMessage, []byte(payload)); err != nil {
			t.Fatal(err)
		}
		_, _, err := conn.ReadMessage()
		if !websocket.IsCloseError(err, websocket.ClosePolicyViolation) {
			t.Errorf("anonymous %s: %v", kind, err)
		}
		conn.Close()
	}
	for _, payload := range []string{
		`{"type":"player:join","payload":{"moduleId":"` + moduleID + `","nickname":"Guest"}}`,
		`{"type":"projector:join","payload":{"moduleId":"` + moduleID + `","eventId":"` + eventID + `"}}`,
	} {
		guest := connect("")
		if err := guest.WriteMessage(websocket.TextMessage, []byte(payload)); err != nil {
			t.Fatal(err)
		}
		_, message, err := guest.ReadMessage()
		if err != nil || !strings.Contains(string(message), `"cmd:state"`) {
			t.Fatalf("public subscription rejected: %s: %v", message, err)
		}
		guest.Close()
	}
	conn := connect(token)
	defer conn.Close()
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"host:join","payload":{"moduleId":"`+moduleID+`"}}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatalf("approved host rejected: %v", err)
	}
	checkRoles := func(wantHost, wantProjector bool) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			hub.mu.RLock()
			matched := false
			for client := range hub.clients {
				if client.AdminToken == token && client.IsHost == wantHost && client.IsProjector == wantProjector {
					matched = true
					break
				}
			}
			hub.mu.RUnlock()
			if matched {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("socket roles did not change to host=%t projector=%t", wantHost, wantProjector)
	}
	checkRoles(true, false)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"player:join","payload":{"moduleId":"`+moduleID+`","nickname":"Player"}}`)); err != nil {
		t.Fatal(err)
	}
	checkRoles(false, false)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"projector:join","payload":{"moduleId":"`+moduleID+`"}}`)); err != nil {
		t.Fatal(err)
	}
	checkRoles(false, true)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"host:join","payload":{"moduleId":"`+moduleID+`"}}`)); err != nil {
		t.Fatal(err)
	}
	checkRoles(true, false)
	if err := store.Revoke(ctx, token); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"host:next_question","payload":{}}`)); err != nil {
		t.Fatal(err)
	}
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		_, _, err := conn.ReadMessage()
		if websocket.IsCloseError(err, websocket.ClosePolicyViolation) {
			return
		}
		if err != nil {
			t.Fatalf("revocation not enforced: %v", err)
		}
	}
}

func TestWebSocketHostRoleGate(t *testing.T) {
	store := auth.Store{DB: testutils.SetupPostgres(t)}
	ctx := context.Background()
	makeUser := func(subject, role string) (string, string) {
		user, err := store.UpsertGoogleUser(ctx, "issuer", subject, subject+"@example.test", subject)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = store.DB.Pool.Exec(ctx, `UPDATE auth_users SET role=$2,status='active' WHERE id=$1`, user.ID, role); err != nil {
			t.Fatal(err)
		}
		token, _, err := store.NewSession(ctx, user.ID)
		if err != nil {
			t.Fatal(err)
		}
		return user.ID, token
	}
	hostID, hostToken := makeUser("ws-host", "host")
	otherHostID, _ := makeUser("ws-other-host", "host")
	_, adminToken := makeUser("ws-admin", "admin")
	_, ownerToken := makeUser("ws-owner", "owner")

	hostEventID, hostModuleID := uuid.NewString(), uuid.NewString()
	otherEventID, otherModuleID := uuid.NewString(), uuid.NewString()
	proEventID, proModuleID := uuid.NewString(), uuid.NewString()
	for _, spec := range []struct{ id, mod, owner, kind, pin string }{
		{hostEventID, hostModuleID, hostID, models.EventKindQuickGame, "902001"},
		{otherEventID, otherModuleID, otherHostID, models.EventKindQuickGame, "902002"},
		{proEventID, proModuleID, hostID, models.EventKindEvent, "902003"},
	} {
		if err := store.DB.CreateEvent(ctx, &models.Event{
			ID:          spec.id,
			Pin:         spec.pin,
			Kind:        spec.kind,
			OwnerUserID: spec.owner,
			CreatedAt:   time.Now(),
			Modules: []models.Module{{
				ID:   spec.mod,
				Type: models.ModuleTypeQuiz,
				Name: "Quiz",
				Data: map[string]any{
					"questions": []any{map[string]any{
						"id": "q1", "text": "Q1", "type": "classic",
						"answers": []string{"A", "B"}, "correctIndex": 0,
					}},
				},
			}},
		}); err != nil {
			t.Fatal(err)
		}
	}

	service := &auth.Service{Store: store, Config: auth.Config{Mode: "dev", Environment: "development"}}
	hub := NewQuizHub(Dependencies{AuthService: service, Events: services.NewEventService(store.DB)})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { ServeWs(hub, w, r) }))
	defer server.Close()
	defer hub.Shutdown()
	service.Config.BaseURL = server.URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	connect := func(cookie string) *websocket.Conn {
		t.Helper()
		header := http.Header{"Origin": []string{server.URL}}
		header.Set("Cookie", "admin_session_dev="+cookie)
		conn, resp, err := websocket.DefaultDialer.Dial(wsURL, header)
		if err != nil {
			t.Fatalf("dial: %v (%v)", err, resp)
		}
		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		return conn
	}

	// Host may manage their own quick game module.
	joinProbe := func(conn *websocket.Conn, kind, modID, evtID string) {
		t.Helper()
		if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"`+kind+`","payload":{"moduleId":"`+modID+`","eventId":"`+evtID+`"}}`)); err != nil {
			t.Fatal(err)
		}
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				t.Fatalf("%s closed the host socket: %v", kind, err)
			}
			if strings.Contains(string(raw), `"type":"state:update"`) {
				return
			}
		}
	}
	hostConn := connect(hostToken)
	defer hostConn.Close()
	joinProbe(hostConn, "host:join", hostModuleID, hostEventID)
	joinProbe(hostConn, "host:start_quiz", hostModuleID, hostEventID)

	// Cross-tenant quick games and owned Pro events are rejected for hosts with ClosePolicyViolation:
	for _, payload := range []string{
		`{"type":"host:join","payload":{"moduleId":"` + otherModuleID + `"}}`,
		`{"type":"host:join","payload":{"moduleId":"` + proModuleID + `"}}`,
	} {
		c := connect(hostToken)
		if err := c.WriteMessage(websocket.TextMessage, []byte(payload)); err != nil {
			t.Fatal(err)
		}
		if _, _, err := c.ReadMessage(); !websocket.IsCloseError(err, websocket.ClosePolicyViolation) {
			t.Fatalf("forbidden host payload %s not rejected: %v", payload, err)
		}
		c.Close()
	}

	// Admins and owners may manage and reset both quick games and Pro events.
	for name, token := range map[string]string{"admin": adminToken, "owner": ownerToken} {
		for _, modID := range []string{otherModuleID, proModuleID} {
			conn := connect(token)
			if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"host:reset_quiz","payload":{"moduleId":"`+modID+`"}}`)); err != nil {
				t.Fatal(err)
			}
			if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"host:join","payload":{"moduleId":"`+modID+`"}}`)); err != nil {
				t.Fatal(err)
			}
			if _, _, err := conn.ReadMessage(); err != nil {
				t.Fatalf("%s reset_quiz on %s closed connection: %v", name, modID, err)
			}
			conn.Close()
		}
	}
}
