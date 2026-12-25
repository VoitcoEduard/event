package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/models"
)

func TestResetQuizRequiresModuleServiceAndMatchingEvent(t *testing.T) {
	qh := hub.NewQuizHub(hub.Dependencies{})
	t.Cleanup(qh.Shutdown)
	qh.CreateSession("mod-1", "evt-1")

	h := New(Dependencies{QuizHub: qh})
	r := httptest.NewRequest(http.MethodPost, "/events/evt-1/modules/mod-1/quiz/reset", nil)
	r.SetPathValue("eventID", "evt-1")
	r.SetPathValue("moduleID", "mod-1")
	w := httptest.NewRecorder()
	h.ResetQuiz(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("without module service: status = %d, want 503", w.Code)
	}
}

func TestGetTemplatesRejectsUnauthenticated(t *testing.T) {
	h := New(Dependencies{})
	w := httptest.NewRecorder()
	h.GetTemplates(w, httptest.NewRequest(http.MethodGet, "/templates", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
}

func TestQuickGameSummaryFromNilEvent(t *testing.T) {
	summary := quickGameSummaryFromEvent(nil)
	if summary.EventID != "" || summary.ModuleID != "" {
		t.Fatalf("expected zero summary, got %+v", summary)
	}
}

func TestCanUserModifyTemplateAllowsOwnedPublicTemplate(t *testing.T) {
	host := auth.User{ID: "u1", Role: auth.RoleHost, Status: "active"}
	ownedPublic := &models.Template{ID: "t1", OwnerUserID: "u1", Visibility: models.TemplateVisibilityPublic}
	unownedPublic := &models.Template{ID: "t2", OwnerUserID: "", Visibility: models.TemplateVisibilityPublic}
	otherPrivate := &models.Template{ID: "t3", OwnerUserID: "u2", Visibility: models.TemplateVisibilityPrivate}

	if !canUserModifyTemplate(host, ownedPublic) {
		t.Fatal("owner should be able to modify their own template even when public")
	}
	if canUserModifyTemplate(host, unownedPublic) {
		t.Fatal("host must not modify unowned public template")
	}
	if canUserModifyTemplate(host, otherPrivate) {
		t.Fatal("host must not modify another user's private template")
	}
}

func TestUserCreationRateLimiter(t *testing.T) {
	scope := "test_scope_" + time.Now().Format("150405.000000")
	req := httptest.NewRequest(http.MethodPost, "/events", nil)
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		if !enforceUserCreationRateLimit(w, req, "user-rate-1", scope, 3, time.Minute) {
			t.Fatalf("call %d unexpectedly rate limited", i+1)
		}
	}
	w := httptest.NewRecorder()
	if enforceUserCreationRateLimit(w, req, "user-rate-1", scope, 3, time.Minute) {
		t.Fatal("4th call should have been rate limited")
	}
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", w.Code)
	}
}
