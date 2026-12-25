package bibleorder

import (
	"context"
	"testing"

	"github.com/user/go-expo-sample/backend/biblepack"
)

func TestBibleOrderWinAndWrongPlacement(t *testing.T) {
	svc := NewService()

	// Test NT Synodal full win (25 middle books)
	created, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:  "ru",
		Scope: "nt",
		Timed: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.OrderVariant != "synodal" || created.TotalToPlace != 25 || len(created.Placed) != 2 {
		t.Fatalf("unexpected create response: %+v", created)
	}
	if created.CurrentBook.OrderIndex != 0 || created.CurrentBook.CanonicalNumber != 0 {
		t.Fatalf("expected redacted orderIndex/canonicalNumber on active book, got %+v", created.CurrentBook)
	}

	canonical, err := biblepack.OrderedBooks("nt", "synodal")
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[string]BookView, len(canonical))
	for _, b := range canonical {
		byID[b.ID] = b
	}

	placed := created.Placed
	cur := created.CurrentBook
	for step := 0; step < created.TotalToPlace; step++ {
		slot := findCorrectSlotIndex(placed, byID[cur.ID])
		resp, err := svc.SubmitAnswer(context.Background(), created.SessionID, created.SessionToken, AnswerRequest{
			StepIndex: step,
			SlotIndex: slot,
		})
		if err != nil {
			t.Fatalf("step %d failed: %v", step, err)
		}
		if !resp.IsCorrect {
			t.Fatalf("expected correct at step %d, got %+v", step, resp)
		}
		placed = resp.Placed
		if step == created.TotalToPlace-1 {
			if !resp.Finished || resp.Status != "won" || resp.FinalSummary == nil {
				t.Fatalf("expected win on final step, got %+v", resp)
			}
		} else {
			cur = resp.NextBook
		}
	}

	// Test wrong placement ends run with canonical neighbors
	created2, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:  "en",
		Scope: "ot",
		Timed: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := svc.SubmitAnswer(context.Background(), created2.SessionID, created2.SessionToken, AnswerRequest{
		StepIndex: 0,
		SlotIndex: 0,
		TimedOut:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Finished || resp.Status != "timeout" || resp.CorrectSlotIndex == nil || resp.CanonicalNeighbors == nil {
		t.Fatalf("expected timeout summary, got %+v", resp)
	}

	// Test FinishSession marks an active playing session as abandoned
	created3, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Lang:  "en",
		Scope: "ot",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Builtin().FinishSession(context.Background(), created3.SessionID, created3.SessionToken); err != nil {
		t.Fatalf("FinishSession failed: %v", err)
	}
	managed, err := svc.store.Get(created3.SessionID, created3.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	managed.Lock()
	defer managed.Unlock()
	if !managed.State.finished || managed.State.status != "abandoned" {
		t.Fatalf("expected finished=true and status=abandoned, got finished=%v status=%q", managed.State.finished, managed.State.status)
	}
}
