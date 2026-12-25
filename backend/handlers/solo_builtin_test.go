package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/user/go-expo-sample/backend/bibleorder"
	"github.com/user/go-expo-sample/backend/continueverse"
	"github.com/user/go-expo-sample/backend/oddoneout"
	"github.com/user/go-expo-sample/backend/scriptureslip"
	"github.com/user/go-expo-sample/backend/services"
	"github.com/user/go-expo-sample/backend/soloengine"
	"github.com/user/go-expo-sample/backend/truename"
)

func newBuiltinTestHandler(t *testing.T) (*Handler, *http.ServeMux) {
	t.Helper()
	store := newFakeSoloStore()
	soloSvc := services.NewSoloService(store)

	ooo, err := oddoneout.NewServiceFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	tn, err := truename.NewServiceFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	cv, err := continueverse.NewServiceFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	ss, err := scriptureslip.NewServiceFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	bo := bibleorder.NewService()

	reg := soloengine.NewRegistry()
	reg.Register(bo.Builtin())
	reg.Register(ooo.Builtin())
	reg.Register(tn.Builtin())
	reg.Register(cv.Builtin())
	reg.Register(ss.Builtin())

	if err := soloSvc.SyncBuiltinGames(context.Background(), reg); err != nil {
		t.Fatal(err)
	}

	h := New(Dependencies{
		Solo:        soloSvc,
		BuiltinSolo: reg,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("POST /solo/players", h.CreateSoloPlayer)
	mux.HandleFunc("GET /solo/games", h.ListSoloGames)
	mux.HandleFunc("GET /solo/games/{gameID}/leaderboard", h.GetSoloLeaderboard)
	mux.HandleFunc("GET /solo/builtin/{slug}/meta", h.GetBuiltinSoloMeta)
	mux.HandleFunc("POST /solo/builtin/{slug}/sessions", h.CreateBuiltinSoloSession)
	mux.HandleFunc("POST /solo/builtin/{slug}/sessions/{sessionID}/hint", h.UseBuiltinSoloHint)
	mux.HandleFunc("POST /solo/builtin/{slug}/sessions/{sessionID}/answer", h.SubmitBuiltinSoloAnswer)
	mux.HandleFunc("POST /solo/builtin/{slug}/sessions/{sessionID}/finish", h.FinishBuiltinSoloSession)
	mux.HandleFunc("POST /solo/builtin/{slug}/sessions/{sessionID}/claim", h.ClaimBuiltinSoloScore)
	return h, mux
}

func TestBuiltinSoloMetaAndSessionLifecycle(t *testing.T) {
	_, mux := newBuiltinTestHandler(t)

	// 1. All 5 built-in games appear in GET /solo/games
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/solo/games", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /solo/games status = %d", w.Code)
	}
	var games []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &games); err != nil {
		t.Fatal(err)
	}
	if len(games) < 6 {
		t.Fatalf("expected >= 6 solo games (5 builtin + 1 template), got %d", len(games))
	}

	// 2. Unknown slug -> 404
	w404 := httptest.NewRecorder()
	mux.ServeHTTP(w404, httptest.NewRequest(http.MethodGet, "/solo/builtin/unknown/meta", nil))
	if w404.Code != http.StatusNotFound {
		t.Fatalf("unknown slug status = %d, want 404", w404.Code)
	}

	// 3. Meta for all 5 slugs
	for _, slug := range []string{"bible-books-order", "odd-one-out", "true-name", "continue-verse", "scripture-slip"} {
		wm := httptest.NewRecorder()
		mux.ServeHTTP(wm, httptest.NewRequest(http.MethodGet, "/solo/builtin/"+slug+"/meta?lang=ru", nil))
		if wm.Code != http.StatusOK {
			t.Fatalf("meta %s status = %d: %s", slug, wm.Code, wm.Body.String())
		}
	}

	// 4. Guest plays Scripture Slip classic (2 rounds), then claims score with a new player nickname
	wc := httptest.NewRecorder()
	mux.ServeHTTP(wc, httptest.NewRequest(http.MethodPost, "/solo/builtin/scripture-slip/sessions", bytes.NewBufferString(`{"lang":"en","mode":"classic","roundCount":2}`)))
	if wc.Code != http.StatusCreated {
		t.Fatalf("create scripture-slip status = %d: %s", wc.Code, wc.Body.String())
	}
	var created struct {
		SessionID    string `json:"sessionId"`
		SessionToken string `json:"sessionToken"`
	}
	if err := json.Unmarshal(wc.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	// Missing token -> 401
	waUnauth := httptest.NewRecorder()
	mux.ServeHTTP(waUnauth, httptest.NewRequest(http.MethodPost, "/solo/builtin/scripture-slip/sessions/"+created.SessionID+"/answer", bytes.NewBufferString(`{"roundIndex":0,"choice":"authentic"}`)))
	if waUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want 401", waUnauth.Code)
	}

	// Unsupported hint -> 400
	wh := httptest.NewRecorder()
	reqHint := httptest.NewRequest(http.MethodPost, "/solo/builtin/scripture-slip/sessions/"+created.SessionID+"/hint", bytes.NewBufferString(`{}`))
	reqHint.Header.Set("X-Solo-Session-Token", created.SessionToken)
	mux.ServeHTTP(wh, reqHint)
	if wh.Code != http.StatusBadRequest {
		t.Fatalf("unsupported hint status = %d, want 400", wh.Code)
	}

	// Answer 2 rounds
	for i := 0; i < 2; i++ {
		body, _ := json.Marshal(map[string]any{"roundIndex": i, "choice": "authentic"})
		wa := httptest.NewRecorder()
		reqA := httptest.NewRequest(http.MethodPost, "/solo/builtin/scripture-slip/sessions/"+created.SessionID+"/answer", bytes.NewReader(body))
		reqA.Header.Set("X-Solo-Session-Token", created.SessionToken)
		mux.ServeHTTP(wa, reqA)
		if wa.Code != http.StatusOK {
			t.Fatalf("answer round %d status = %d: %s", i, wa.Code, wa.Body.String())
		}
	}

	// Create player and claim score
	wp := httptest.NewRecorder()
	mux.ServeHTTP(wp, httptest.NewRequest(http.MethodPost, "/solo/players", bytes.NewBufferString(`{"displayName":"Tester"}`)))
	if wp.Code != http.StatusCreated {
		t.Fatalf("create player status = %d", wp.Code)
	}
	var player struct {
		ID          string `json:"id"`
		PlayerToken string `json:"playerToken"`
	}
	_ = json.Unmarshal(wp.Body.Bytes(), &player)

	wClaim := httptest.NewRecorder()
	reqClaim := httptest.NewRequest(http.MethodPost, "/solo/builtin/scripture-slip/sessions/"+created.SessionID+"/claim", nil)
	reqClaim.Header.Set("X-Solo-Session-Token", created.SessionToken)
	reqClaim.Header.Set("X-Solo-Player-ID", player.ID)
	reqClaim.Header.Set("X-Solo-Player-Token", player.PlayerToken)
	mux.ServeHTTP(wClaim, reqClaim)
	if wClaim.Code != http.StatusOK {
		t.Fatalf("claim status = %d: %s", wClaim.Code, wClaim.Body.String())
	}

	// Double claim -> 409
	wClaim2 := httptest.NewRecorder()
	reqClaim2 := httptest.NewRequest(http.MethodPost, "/solo/builtin/scripture-slip/sessions/"+created.SessionID+"/claim", nil)
	reqClaim2.Header.Set("X-Solo-Session-Token", created.SessionToken)
	reqClaim2.Header.Set("X-Solo-Player-ID", player.ID)
	reqClaim2.Header.Set("X-Solo-Player-Token", player.PlayerToken)
	mux.ServeHTTP(wClaim2, reqClaim2)
	if wClaim2.Code != http.StatusConflict {
		t.Fatalf("double claim status = %d, want 409", wClaim2.Code)
	}
}
