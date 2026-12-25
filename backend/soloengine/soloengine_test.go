package soloengine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestSessionStore_AuthTTLAndConcurrency(t *testing.T) {
	type state struct {
		score int
	}

	now := time.Unix(1000, 0)
	var clockMu sync.Mutex
	store := NewSessionStore[state](10 * time.Minute)
	store.SetNow(func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	})

	id, tok, err := store.Create("test_", &state{score: 10})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := store.Get(id, "wrong-token"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}

	sess, err := store.Get(id, tok)
	if err != nil {
		t.Fatal(err)
	}
	sess.Lock()
	if !sess.MarkClaimed() {
		t.Fatal("first MarkClaimed should succeed")
	}
	if sess.MarkClaimed() {
		t.Fatal("second MarkClaimed should fail")
	}
	sess.Unlock()

	// Concurrent Touch + PruneExpired under -race
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				if entry, err := store.Get(id, tok); err == nil {
					entry.Lock()
					entry.Touch(now)
					entry.Unlock()
				}
				store.PruneExpired()
			}
		}()
	}
	wg.Wait()

	// Advance clock past TTL and verify expiry
	clockMu.Lock()
	now = now.Add(11 * time.Minute)
	clockMu.Unlock()

	if _, err := store.Get(id, tok); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after TTL, got %v", err)
	}
}

func TestSessionStore_CreateDoesNotWaitForSessionLock(t *testing.T) {
	type state struct{}
	store := NewSessionStore[state](10 * time.Millisecond)
	firstID, firstToken, err := store.Create("test_", &state{})
	if err != nil {
		t.Fatal(err)
	}
	managed, err := store.Get(firstID, firstToken)
	if err != nil {
		t.Fatal(err)
	}

	managed.Lock()
	defer managed.Unlock()

	created := make(chan error, 1)
	go func() {
		_, _, err := store.Create("test_", &state{})
		created <- err
	}()
	select {
	case err := <-created:
		if err != nil {
			t.Fatalf("Create failed while a different session was locked: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Create blocked behind a locked session")
	}
}

func TestSessionStore_BackgroundSweeperExpiresSessions(t *testing.T) {
	type state struct{}
	var (
		clockMu sync.Mutex
		now     = time.Unix(1000, 0)
	)
	store := NewSessionStore[state](20 * time.Millisecond)
	store.SetNow(func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	})
	if _, _, err := store.Create("test_", &state{}); err != nil {
		t.Fatal(err)
	}
	clockMu.Lock()
	now = now.Add(time.Second)
	clockMu.Unlock()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		store.mu.Lock()
		remaining := len(store.sessions)
		store.mu.Unlock()
		if remaining == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("background sweeper did not remove the expired session")
}

func TestSessionStore_CapacityIsBounded(t *testing.T) {
	type state struct{}
	store := NewSessionStore[state](time.Hour)
	store.mu.Lock()
	for i := 0; i < MaxSessions; i++ {
		id := fmt.Sprintf("existing-%d", i)
		store.sessions[id] = &ManagedSession[state]{id: id}
	}
	store.mu.Unlock()

	if _, _, err := store.Create("test_", &state{}); !errors.Is(err, ErrSessionCapacity) {
		t.Fatalf("Create error = %v, want ErrSessionCapacity", err)
	}
}

func TestScoringHelpers(t *testing.T) {
	pts, bonus := StandardPoints(100, 1, false)
	if pts != 100 || bonus != 0 {
		t.Fatalf("streak 1: pts=%d bonus=%d", pts, bonus)
	}
	pts, bonus = StandardPoints(100, 3, false)
	if pts != 150 || bonus != 50 {
		t.Fatalf("streak 3: pts=%d bonus=%d", pts, bonus)
	}
	pts, bonus = StandardPoints(100, 10, true)
	if pts != 150 || bonus != 100 {
		t.Fatalf("streak 10 + hint: pts=%d bonus=%d", pts, bonus)
	}

	if got := MultiplierPoints(150, 0, 0.2, 3.0); got != 150 {
		t.Fatalf("mult 0: %d", got)
	}
	if got := MultiplierPoints(150, 5, 0.2, 3.0); got != 300 {
		t.Fatalf("mult 5: %d", got)
	}
	if got := MultiplierPoints(150, 99, 0.2, 3.0); got != 450 {
		t.Fatalf("mult cap: %d", got)
	}
}

func TestBuildClaimAndElapsedMs(t *testing.T) {
	start := time.Unix(1000, 0)
	now := time.Unix(1010, 0)

	if got := ElapsedMs(now, time.Time{}, start); got != 0 {
		t.Fatalf("negative elapsed should clamp to 0, got %d", got)
	}
	if got := ElapsedMs(start, time.Time{}, now); got != 10_000 {
		t.Fatalf("elapsed with zero finishedAt = %d, want 10000", got)
	}

	if claim := BuildClaim(false, 2, "ladder", 200, 2, start, now, now, nil); claim != nil {
		t.Fatalf("expected nil claim when unfinished, got %+v", claim)
	}
	if claim := BuildClaim(true, 0, "ladder", 0, 0, start, now, now, nil); claim != nil {
		t.Fatalf("expected nil claim when playedCount <= 0, got %+v", claim)
	}

	claim := BuildClaim(true, 3, "ladder", 350, 2, start, now, now, map[string]any{"mode": "ladder"})
	if claim == nil {
		t.Fatal("expected non-nil claim")
	}
	if claim.BoardKey != "ladder" || claim.PrimaryValue != 350 {
		t.Fatalf("unexpected claim header: %+v", claim)
	}
	wantSecondary := int64(2)*10_000_000_000 - 10_000
	if claim.SecondaryValue != wantSecondary {
		t.Fatalf("SecondaryValue = %d, want %d", claim.SecondaryValue, wantSecondary)
	}
	if claim.Stats["totalTimeMs"] != int64(10_000) || claim.Stats["mode"] != "ladder" {
		t.Fatalf("unexpected claim stats: %+v", claim.Stats)
	}
}

func TestSessionAdapterLifecycle(t *testing.T) {
	type state struct {
		evaluating bool
		finished   bool
		finishedAt time.Time
		startedAt  time.Time
		played     int
		score      int
	}

	now := time.Unix(2000, 0)
	store := NewSessionStore[state](time.Hour)
	store.SetNow(func() time.Time { return now })

	adapter := &SessionAdapter[state]{
		Store:        store,
		IsEvaluating: func(s *state) bool { return s.evaluating },
		ForceFinish: func(s *state, t time.Time) any {
			s.finished = true
			if s.finishedAt.IsZero() {
				s.finishedAt = t
			}
			return nil
		},
		BuildClaim: func(s *state, t time.Time) *ClaimPayload {
			return BuildClaim(s.finished, s.played, "classic", s.score, s.played, s.startedAt, s.finishedAt, t, nil)
		},
	}

	if _, err := adapter.UseHint(context.Background(), "id", "tok", nil); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("UseHint default = %v, want ErrUnsupported", err)
	}

	id, tok, err := store.Create("test_", &state{
		evaluating: true,
		startedAt:  now.Add(-5 * time.Second),
		played:     1,
		score:      100,
	})
	if err != nil {
		t.Fatal(err)
	}

	// FinishSession must refuse while evaluating is true.
	if _, _, err := adapter.FinishSession(context.Background(), id, tok); !errors.Is(err, ErrConflict) {
		t.Fatalf("FinishSession while evaluating = %v, want ErrConflict", err)
	}

	// ExtractClaim must refuse while unfinished.
	if _, err := adapter.ExtractClaim(id, tok); !errors.Is(err, ErrConflict) {
		t.Fatalf("ExtractClaim while unfinished = %v, want ErrConflict", err)
	}

	// Clear evaluating and finish.
	managed, err := store.Get(id, tok)
	if err != nil {
		t.Fatal(err)
	}
	managed.Lock()
	managed.State.evaluating = false
	managed.Unlock()

	resp, claim, err := adapter.FinishSession(context.Background(), id, tok)
	if err != nil {
		t.Fatalf("FinishSession failed: %v", err)
	}
	if m, ok := resp.(map[string]any); !ok || m["finished"] != true {
		t.Fatalf("unexpected FinishSession resp: %#v", resp)
	}
	if claim == nil || claim.PrimaryValue != 100 {
		t.Fatalf("unexpected FinishSession claim: %+v", claim)
	}

	if !adapter.MarkClaimed(id, tok) {
		t.Fatal("first MarkClaimed should succeed")
	}
	if adapter.MarkClaimed(id, tok) {
		t.Fatal("second MarkClaimed should fail")
	}
	adapter.UnmarkClaimed(id, tok)
	if !adapter.MarkClaimed(id, tok) {
		t.Fatal("MarkClaimed after UnmarkClaimed should succeed")
	}

	// HandleCreateSession / HandleUseHint / SubmitAnswer JSON helpers.
	if _, _, _, err := HandleCreateSession(json.RawMessage(`{bad`), func(struct{}) (string, string, any, error) {
		return "", "", nil, nil
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("HandleCreateSession invalid json = %v, want ErrInvalidInput", err)
	}
	if _, err := HandleUseHint(json.RawMessage(`{bad`), func(struct{}) (any, error) {
		return nil, nil
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("HandleUseHint invalid json = %v, want ErrInvalidInput", err)
	}
	_, gotClaim, err := SubmitAnswer(adapter, id, tok, json.RawMessage(`{}`), func(struct{}) (any, bool, error) {
		return map[string]any{"ok": true}, true, nil
	})
	if err != nil || gotClaim == nil {
		t.Fatalf("SubmitAnswer finished=true: err=%v claim=%+v", err, gotClaim)
	}
}

func TestLocalizedMessagesLookup(t *testing.T) {
	msgs := LocalizedMessages{
		"en": {"hello": "Hello", "only_en": "English only"},
		"ro": {"hello": "Salut"},
	}

	if got := msgs.Lookup(" RO ", "hello"); got != "Salut" {
		t.Fatalf("Lookup normalized ro = %q, want Salut", got)
	}
	if got := msgs.Lookup("ro", "only_en"); got != "English only" {
		t.Fatalf("Lookup fallback key = %q, want English only", got)
	}
	if got := msgs.Lookup("fr", "hello"); got != "Hello" {
		t.Fatalf("Lookup fallback lang = %q, want Hello", got)
	}
	if got := msgs.Lookup("en", "missing"); got != "" {
		t.Fatalf("Lookup missing key = %q, want empty", got)
	}
	if got := (LocalizedMessages(nil)).Lookup("en", "hello"); got != "" {
		t.Fatalf("Lookup nil map = %q, want empty", got)
	}
}
