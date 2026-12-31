package hub

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

func playerCount(h *QuizHub, moduleID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.simpleQuizSessions[moduleID].Players)
}

func TestJoinSimpleQuiz_ConcurrentSameNickname(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	seedSimpleQuizSession(h, "join-race", models.SimpleQuizStateLobby, 0)

	const n = 30
	var wg sync.WaitGroup
	codes := make([]string, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			nick := "Racer"
			if i%2 == 1 {
				nick = "rAcEr"
			}
			_, _, code := h.JoinSimpleQuiz("join-race", nick, "", fmt.Sprintf("sq_race_%d", i), fmt.Sprintf("sec-%d", i), time.Now())
			codes[i] = code
		}(i)
	}
	wg.Wait()

	ok, taken := 0, 0
	for _, c := range codes {
		switch c {
		case SimpleQuizJoinOK:
			ok++
		case SimpleQuizJoinTaken:
			taken++
		default:
			t.Fatalf("unexpected join code %q", c)
		}
	}
	if ok != 1 || taken != n-1 {
		t.Fatalf("ok=%d taken=%d, want ok=1 taken=%d", ok, taken, n-1)
	}
	if got := playerCount(h, "join-race"); got != 2 {
		t.Fatalf("players = %d, want 2", got)
	}
}

func TestJoinSimpleQuiz_Validation(t *testing.T) {
	h := NewQuizHub(Dependencies{})

	if _, _, code := h.JoinSimpleQuiz("missing", "Bob", "", "sq_1", "s", time.Now()); code != SimpleQuizJoinNoSession {
		t.Fatalf("missing session code = %q", code)
	}

	seedSimpleQuizSession(h, "join-closed", models.SimpleQuizStateResultsPublished, 0)
	if _, _, code := h.JoinSimpleQuiz("join-closed", "Bob", "", "sq_1", "s", time.Now()); code != SimpleQuizJoinClosed {
		t.Fatalf("closed code = %q", code)
	}

	seedSimpleQuizSession(h, "join-ok", models.SimpleQuizStateLobby, 0)
	p, reconnected, code := h.JoinSimpleQuiz("join-ok", "Bob", "", "sq_bob", "sec-bob", time.Now())
	if code != SimpleQuizJoinOK || reconnected || p.ID != "sq_bob" || p.Nickname != "Bob" {
		t.Fatalf("join = %+v/%v/%q", p, reconnected, code)
	}
	if _, _, code := h.JoinSimpleQuiz("join-ok", "bOB", "", "sq_bob2", "sec-x", time.Now()); code != SimpleQuizJoinTaken {
		t.Fatalf("duplicate code = %q", code)
	}
	if _, _, code := h.JoinSimpleQuiz("join-ok", "Cara", "", "sq_cara", "sec-cara", time.Now()); code != SimpleQuizJoinOK {
		t.Fatalf("second nickname code = %q", code)
	}
	h.mu.Lock()
	h.simpleQuizSessions["join-ok"].Players["sq_bob"].Connected = false
	h.mu.Unlock()
	rp, reconnected, code := h.JoinSimpleQuiz("join-ok", "BOB", "sec-bob", "sq_new", "sec-new", time.Now())
	if code != SimpleQuizJoinOK || !reconnected || rp.ID != "sq_bob" {
		t.Fatalf("reconnect = %+v/%v/%q", rp, reconnected, code)
	}
	if got := playerCount(h, "join-ok"); got != 3 {
		t.Fatalf("players = %d, want 3", got)
	}
}

func TestJoinSimpleQuiz_DuplicateParticipantRejected(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	seedSimpleQuizSession(h, "join-part", models.SimpleQuizStateLobby, 0)

	p, reconnected, code := h.JoinSimpleQuizWithParticipant("join-part", "Bob", "", "sq_bob", "sec-bob", time.Now(), "part-1")
	if code != SimpleQuizJoinOK || reconnected || p.ID != "sq_bob" || p.ParticipantID != "part-1" {
		t.Fatalf("first join = %+v/%v/%q", p, reconnected, code)
	}

	if _, _, code := h.JoinSimpleQuizWithParticipant("join-part", "BobClone", "", "sq_clone", "sec-clone", time.Now(), "part-1"); code != SimpleQuizJoinParticipantTaken {
		t.Fatalf("duplicate participant code = %q, want %q", code, SimpleQuizJoinParticipantTaken)
	}
	if got := playerCount(h, "join-part"); got != 2 {
		t.Fatalf("players = %d, want 2", got)
	}

	h.mu.Lock()
	h.simpleQuizSessions["join-part"].Players["sq_bob"].Connected = false
	h.mu.Unlock()
	rp, reconnected, code := h.JoinSimpleQuizWithParticipant("join-part", "bob", "sec-bob", "sq_ignored", "sec-ignored", time.Now(), "part-1")
	if code != SimpleQuizJoinOK || !reconnected || rp.ID != "sq_bob" {
		t.Fatalf("reconnect with participantID = %+v/%v/%q", rp, reconnected, code)
	}
	rp2, reconnected2, code2 := h.JoinSimpleQuizWithParticipant("join-part", "Bob", "sec-bob", "sq_ignored2", "sec-ignored2", time.Now(), "")
	if code2 != SimpleQuizJoinOK || !reconnected2 || rp2.ID != "sq_bob" {
		t.Fatalf("reconnect without participantID = %+v/%v/%q", rp2, reconnected2, code2)
	}

	if _, _, code := h.JoinSimpleQuizWithParticipant("join-part", "Cara", "", "sq_cara", "sec-cara", time.Now(), "part-2"); code != SimpleQuizJoinOK {
		t.Fatalf("distinct participant code = %q, want %q", code, SimpleQuizJoinOK)
	}
	if _, _, code := h.JoinSimpleQuizWithParticipant("join-part", "Anon1", "", "sq_a1", "sec-a1", time.Now(), ""); code != SimpleQuizJoinOK {
		t.Fatalf("anon1 code = %q", code)
	}
	if _, _, code := h.JoinSimpleQuizWithParticipant("join-part", "Anon2", "", "sq_a2", "sec-a2", time.Now(), ""); code != SimpleQuizJoinOK {
		t.Fatalf("anon2 code = %q", code)
	}
	if got := playerCount(h, "join-part"); got != 5 {
		t.Fatalf("players = %d, want 5", got)
	}
}

func TestJoinSimpleQuiz_ConcurrentSameParticipant(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	seedSimpleQuizSession(h, "join-part-race", models.SimpleQuizStateLobby, 0)

	const n = 20
	var wg sync.WaitGroup
	codes := make([]string, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _, code := h.JoinSimpleQuizWithParticipant(
				"join-part-race",
				fmt.Sprintf("Nick-%d", i),
				"",
				fmt.Sprintf("sq_p_%d", i),
				fmt.Sprintf("sec-%d", i),
				time.Now(),
				"shared-participant",
			)
			codes[i] = code
		}(i)
	}
	wg.Wait()

	ok, taken := 0, 0
	for _, c := range codes {
		switch c {
		case SimpleQuizJoinOK:
			ok++
		case SimpleQuizJoinParticipantTaken:
			taken++
		default:
			t.Fatalf("unexpected join code %q", c)
		}
	}
	if ok != 1 || taken != n-1 {
		t.Fatalf("ok=%d taken=%d, want ok=1 taken=%d", ok, taken, n-1)
	}
	if got := playerCount(h, "join-part-race"); got != 2 {
		t.Fatalf("players = %d, want 2", got)
	}
}

func TestJoinSimpleQuiz_VerifiedParticipantReconnectAndClosedStates(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	seedSimpleQuizSession(h, "join-recon", models.SimpleQuizStateLobby, 0)

	p, reconnected, code := h.JoinSimpleQuizWithParticipant("join-recon", "Alice", "", "sq_alice", "sec-alice", time.Now(), "part-1")
	if code != SimpleQuizJoinOK || reconnected || p.ID != "sq_alice" {
		t.Fatalf("initial join = %+v/%v/%q", p, reconnected, code)
	}

	// Same verified participant without localStorage secret reconnects by matching nickname or empty nickname.
	rp1, reconnected1, code1 := h.JoinSimpleQuizWithParticipant("join-recon", "alice", "", "sq_new1", "sec-new1", time.Now(), "part-1")
	if code1 != SimpleQuizJoinOK || !reconnected1 || rp1.ID != "sq_alice" || rp1.Secret != "sec-alice" {
		t.Fatalf("reconnect by participantID+nick = %+v/%v/%q", rp1, reconnected1, code1)
	}
	rp2, reconnected2, code2 := h.JoinSimpleQuizWithParticipant("join-recon", "", "", "sq_new2", "sec-new2", time.Now(), "part-1")
	if code2 != SimpleQuizJoinOK || !reconnected2 || rp2.ID != "sq_alice" || rp2.Nickname != "Alice" {
		t.Fatalf("reconnect by participantID+empty nick = %+v/%v/%q", rp2, reconnected2, code2)
	}

	// Different nickname for the same participant is still rejected.
	if _, _, code := h.JoinSimpleQuizWithParticipant("join-recon", "AliceClone", "", "sq_new3", "sec-new3", time.Now(), "part-1"); code != SimpleQuizJoinParticipantTaken {
		t.Fatalf("different nickname code = %q, want %q", code, SimpleQuizJoinParticipantTaken)
	}

	// Empty nickname for a brand new participant returns nickname_required.
	if _, _, code := h.JoinSimpleQuizWithParticipant("join-recon", "", "", "sq_new4", "sec-new4", time.Now(), "part-new"); code != SimpleQuizJoinNicknameRequired {
		t.Fatalf("empty nick code = %q, want %q", code, SimpleQuizJoinNicknameRequired)
	}

	// Reconnecting by secret attaches verified participantID if previously unset.
	pAnon, _, code := h.JoinSimpleQuizWithParticipant("join-recon", "Anon", "", "sq_anon", "sec-anon", time.Now(), "")
	if code != SimpleQuizJoinOK || pAnon.ParticipantID != "" {
		t.Fatalf("anon join = %+v/%q", pAnon, code)
	}
	rpAnon, reconnectedAnon, codeAnon := h.JoinSimpleQuizWithParticipant("join-recon", "Anon", "sec-anon", "sq_ignored", "sec-ignored", time.Now(), "part-anon")
	if codeAnon != SimpleQuizJoinOK || !reconnectedAnon || rpAnon.ParticipantID != "part-anon" {
		t.Fatalf("anon secret reconnect = %+v/%v/%q", rpAnon, reconnectedAnon, codeAnon)
	}

	// Existing players can still reconnect after joining closes (e.g. results_published), while new players are rejected.
	h.mu.Lock()
	h.simpleQuizSessions["join-recon"].Status = models.SimpleQuizStateResultsPublished
	h.mu.Unlock()

	if _, _, code := h.JoinSimpleQuizWithParticipant("join-recon", "Latecomer", "", "sq_late", "sec-late", time.Now(), "part-late"); code != SimpleQuizJoinClosed {
		t.Fatalf("new player while closed code = %q, want %q", code, SimpleQuizJoinClosed)
	}
	rpClosed1, reconnectedClosed1, codeClosed1 := h.JoinSimpleQuizWithParticipant("join-recon", "Alice", "sec-alice", "sq_x", "sec-x", time.Now(), "")
	if codeClosed1 != SimpleQuizJoinOK || !reconnectedClosed1 || rpClosed1.ID != "sq_alice" {
		t.Fatalf("secret reconnect while closed = %+v/%v/%q", rpClosed1, reconnectedClosed1, codeClosed1)
	}
	rpClosed2, reconnectedClosed2, codeClosed2 := h.JoinSimpleQuizWithParticipant("join-recon", "", "", "sq_y", "sec-y", time.Now(), "part-1")
	if codeClosed2 != SimpleQuizJoinOK || !reconnectedClosed2 || rpClosed2.ID != "sq_alice" {
		t.Fatalf("participantID reconnect while closed = %+v/%v/%q", rpClosed2, reconnectedClosed2, codeClosed2)
	}
}
