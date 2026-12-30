package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/services"
)

func TestEventTeamSnapshotCacheCoalescesAndInvalidates(t *testing.T) {
	c := newEventTeamSnapshotCache()
	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})

	var wg sync.WaitGroup
	const callers = 32
	results := make([]*services.EventTeamSnapshot, callers)
	cacheable := make([]bool, callers)
	errs := make([]error, callers)

	for i := range callers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], cacheable[idx], errs[idx] = c.getOrLoad(context.Background(), "ev-burst", func(context.Context) (*services.EventTeamSnapshot, error) {
				if calls.Add(1) == 1 {
					close(started)
				}
				<-release
				return &services.EventTeamSnapshot{
					ByParticipant: map[string]services.EventTeamEntry{
						"p1": {Status: services.ParticipantTeamStatus{ID: "blue", Name: "Blue", Score: 10}, MemberIndex: 0},
					},
				}, nil
			})
		}(i)
	}

	<-started
	time.Sleep(15 * time.Millisecond)
	close(release)
	wg.Wait()

	if calls.Load() != 1 {
		t.Fatalf("expected 1 coalesced load, got %d", calls.Load())
	}
	for i := range callers {
		if errs[i] != nil || !cacheable[i] || results[i].Resolve("p1").Score != 10 {
			t.Fatalf("caller %d got unexpected result: %+v cacheable=%v err=%v", i, results[i], cacheable[i], errs[i])
		}
	}

	// Regression test (M1): invalidation must detach the in-flight entry so
	// post-invalidation callers immediately start a fresh flight instead of
	// receiving stale data, and the pre-invalidation flight reports cacheable=false.
	staleStarted := make(chan struct{})
	staleRelease := make(chan struct{})
	var staleSnap *services.EventTeamSnapshot
	var staleCacheable bool
	var staleErr error
	staleDone := make(chan struct{})
	go func() {
		defer close(staleDone)
		staleSnap, staleCacheable, staleErr = c.getOrLoad(context.Background(), "ev-gen", func(context.Context) (*services.EventTeamSnapshot, error) {
			close(staleStarted)
			<-staleRelease
			return &services.EventTeamSnapshot{
				ByParticipant: map[string]services.EventTeamEntry{
					"p1": {Status: services.ParticipantTeamStatus{ID: "blue", Score: 1}, MemberIndex: 0},
				},
			}, nil
		})
	}()
	<-staleStarted
	c.invalidate("ev-gen")

	// Joiner arriving WHILE the stale flight is still running must run a new load.
	var freshCalls atomic.Int32
	fresh, freshCacheable, err := c.getOrLoad(context.Background(), "ev-gen", func(context.Context) (*services.EventTeamSnapshot, error) {
		freshCalls.Add(1)
		return &services.EventTeamSnapshot{
			ByParticipant: map[string]services.EventTeamEntry{
				"p1": {Status: services.ParticipantTeamStatus{ID: "blue", Score: 99}, MemberIndex: 0},
			},
		}, nil
	})
	if err != nil || !freshCacheable || freshCalls.Load() != 1 || fresh.Resolve("p1").Score != 99 {
		t.Fatalf("post-invalidation caller got stale result: snap=%+v cacheable=%v calls=%d err=%v", fresh, freshCacheable, freshCalls.Load(), err)
	}

	close(staleRelease)
	<-staleDone
	if staleErr != nil || staleCacheable || staleSnap.Resolve("p1").Score != 1 {
		t.Fatalf("expected stale flight to finish non-cacheable, got snap=%+v cacheable=%v err=%v", staleSnap, staleCacheable, staleErr)
	}

	// Cached fresh entry must survive stale flight completion.
	after, afterCacheable, err := c.getOrLoad(context.Background(), "ev-gen", func(context.Context) (*services.EventTeamSnapshot, error) {
		t.Fatal("stale flight overwrote fresh cache entry")
		return nil, nil
	})
	if err != nil || !afterCacheable || after.Resolve("p1").Score != 99 {
		t.Fatalf("expected fresh cache entry 99, got %+v cacheable=%v err=%v", after, afterCacheable, err)
	}
}

func TestEventTeamSnapshotCacheErrorRetryAndWaiterCancel(t *testing.T) {
	c := newEventTeamSnapshotCache()
	boom := errors.New("db hiccup")

	if _, cacheable, err := c.getOrLoad(context.Background(), "ev-err", func(context.Context) (*services.EventTeamSnapshot, error) {
		return nil, boom
	}); !errors.Is(err, boom) || cacheable {
		t.Fatalf("expected transient error non-cacheable, got cacheable=%v err=%v", cacheable, err)
	}

	okSnap, cacheable, err := c.getOrLoad(context.Background(), "ev-err", func(context.Context) (*services.EventTeamSnapshot, error) {
		return &services.EventTeamSnapshot{
			ByParticipant: map[string]services.EventTeamEntry{
				"p1": {Status: services.ParticipantTeamStatus{ID: "blue", Score: 7}, MemberIndex: 0},
			},
		}, nil
	})
	if err != nil || !cacheable || okSnap.Resolve("p1").Score != 7 {
		t.Fatalf("expected retry to succeed and cache, got %+v cacheable=%v err=%v", okSnap, cacheable, err)
	}

	// Waiter context cancellation must not abort the leader's flight.
	started := make(chan struct{})
	release := make(chan struct{})
	leaderDone := make(chan struct{})
	var leaderSnap *services.EventTeamSnapshot
	var leaderErr error
	go func() {
		defer close(leaderDone)
		leaderSnap, _, leaderErr = c.getOrLoad(context.Background(), "ev-cancel", func(context.Context) (*services.EventTeamSnapshot, error) {
			close(started)
			<-release
			return &services.EventTeamSnapshot{
				ByParticipant: map[string]services.EventTeamEntry{
					"p1": {Status: services.ParticipantTeamStatus{ID: "blue", Score: 42}, MemberIndex: 0},
				},
			}, nil
		})
	}()
	<-started

	waitCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := c.getOrLoad(waitCtx, "ev-cancel", func(context.Context) (*services.EventTeamSnapshot, error) {
		t.Fatal("waiter should have joined in-flight leader")
		return nil, nil
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected waiter context.Canceled, got %v", err)
	}

	close(release)
	<-leaderDone
	if leaderErr != nil || leaderSnap.Resolve("p1").Score != 42 {
		t.Fatalf("leader failed after waiter cancel: %+v %v", leaderSnap, leaderErr)
	}
}

func TestParticipantStatusResponseJSONPrivacyAndZeroIndex(t *testing.T) {
	zero := 0
	resp := ParticipantStatusResponse{
		DisplayName: "Anna",
		TotalPoints: 120,
		Team: &services.ParticipantTeamStatus{
			ID:            "blue",
			Name:          "Blue",
			Color:         "#3B82F6",
			Score:         145,
			ModuleID:      "m1",
			ModuleName:    "Final",
			ModuleActive:  true,
			Members:       []string{"Anna", "Max"},
			MyMemberIndex: &zero,
		},
	}
	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	if !strings.Contains(body, `"myMemberIndex":0`) {
		t.Fatalf("expected myMemberIndex 0 to be preserved, got %s", body)
	}
	for _, forbidden := range []string{"participantId", "joinSecret", "actorId", "requestId"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("participant status leaked %s: %s", forbidden, body)
		}
	}

	withoutTeam, err := json.Marshal(ParticipantStatusResponse{DisplayName: "Solo", TotalPoints: 5})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(withoutTeam), `"team"`) {
		t.Fatalf("expected nil team to be omitted, got %s", withoutTeam)
	}
}
