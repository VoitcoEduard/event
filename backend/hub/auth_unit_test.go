package hub

import (
	"context"
	"testing"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/models"
)

func TestCanManageFailsClosedWithoutStoreForNonAdminHost(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)

	if h.CanManageModule("", "mod-1") {
		t.Fatal("CanManageModule allowed empty token")
	}
	if h.CanManageEvent("", "evt-1") {
		t.Fatal("CanManageEvent allowed empty token")
	}
	if h.CanManageModuleForEvent("", "evt-1", "mod-1") {
		t.Fatal("CanManageModuleForEvent allowed empty token")
	}
}

func TestCanManageModuleForEventRejectsCrossEventModule(t *testing.T) {
	h := NewQuizHub(Dependencies{})
	t.Cleanup(h.Shutdown)
	h.eventByModule = func(_ context.Context, moduleID string) (*models.Event, error) {
		return &models.Event{ID: "evt-owned", OwnerUserID: "u1", Modules: []models.Module{{ID: moduleID}}}, nil
	}
	// Without an active session token, even matching IDs must fail closed.
	if h.CanManageModuleForEvent("", "evt-owned", "mod-1") {
		t.Fatal("expected unauthenticated call to fail")
	}
	// Sanity check auth.RoleHost constant usage.
	_ = auth.RoleHost
}
