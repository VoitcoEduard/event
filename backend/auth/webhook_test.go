package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/postgres"
)

func TestValidateWebhookURL(t *testing.T) {
	validProd := []string{
		"https://discord.com/api/webhooks/123/abc",
		"https://hooks.slack.com/services/T00/B00/XXX",
		"https://example.com/hook",
	}
	for _, raw := range validProd {
		if err := ValidateWebhookURL(raw, true); err != nil {
			t.Errorf("ValidateWebhookURL(%q, prod) unexpected error: %v", raw, err)
		}
	}

	invalidProd := []string{
		"http://example.com/hook",
		"https://localhost/hook",
		"https://foo.localhost/hook",
		"https://nas.local/hook",
		"https://service.internal/hook",
		"https://0.0.0.1/hook",
		"https://127.0.0.1/hook",
		"https://[::1]/hook",
		"https://192.168.1.10/hook",
		"https://10.0.0.5/hook",
		"https://172.16.0.5/hook",
		"https://169.254.169.254/latest/meta-data",
		"https://100.64.0.1/hook",
		"https://192.0.0.1/hook",
		"https://192.0.2.1/hook",
		"https://198.18.0.1/hook",
		"https://198.51.100.1/hook",
		"https://203.0.113.1/hook",
		"https://240.0.0.1/hook",
		"https://255.255.255.255/hook",
		"https://[64:ff9b::127.0.0.1]/hook",
		"https://[2001:db8::1]/hook",
		"https://[2002:c0a8:0101::1]/hook",
		"https://user:pass@example.com/hook",
		"ftp://example.com/hook",
	}
	for _, raw := range invalidProd {
		if err := ValidateWebhookURL(raw, true); err == nil {
			t.Errorf("ValidateWebhookURL(%q, prod) expected error, got nil", raw)
		}
	}

	// Non-production allows http:// for external hosts, but still rejects localhost/private IPs.
	if err := ValidateWebhookURL("http://example.com/hook", false); err != nil {
		t.Errorf("ValidateWebhookURL(http://example.com/hook, dev) unexpected error: %v", err)
	}
	if err := ValidateWebhookURL("http://127.0.0.1:9000/hook", false); err == nil {
		t.Errorf("ValidateWebhookURL(127.0.0.1, dev) expected error, got nil")
	}
}

func TestNotifyAccessRequestWebhookDeliversPayload(t *testing.T) {
	received := make(chan accessRequestWebhookPayload, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var p accessRequestWebhookPayload
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Errorf("decode webhook payload: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		received <- p
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	svc := &Service{
		Config: Config{
			BaseURL:                 "https://quiz.example.com",
			AccessRequestWebhookURL: srv.URL,
		},
		WebhookClient: srv.Client(),
	}
	req := postgres.AccessRequest{
		ID:            "req-1",
		UserID:        "user-1",
		UserName:      "Alice",
		UserEmail:     "alice@example.com",
		RequestedRole: RoleAdmin,
		Status:        "pending",
		Organization:  "Youth Group <script>&",
		Message:       "Running @everyone <!channel> camp",
		CreatedAt:     time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC),
	}
	svc.notifyAccessRequestWebhook(req)

	select {
	case got := <-received:
		if got.Event != "access_request.created" {
			t.Fatalf("event = %q, want access_request.created", got.Event)
		}
		if got.User.Email != "alice@example.com" || got.Organization != "Youth Group <script>&" {
			t.Fatalf("unexpected payload: %+v", got)
		}
		if got.ReviewURL != "https://quiz.example.com/admin/users" {
			t.Fatalf("reviewUrl = %q", got.ReviewURL)
		}
		if got.AllowedMentions.Parse == nil || len(got.AllowedMentions.Parse) != 0 {
			t.Fatalf("expected empty allowed_mentions.parse, got %+v", got.AllowedMentions)
		}
		if got.Content == "" || got.Text == "" {
			t.Fatalf("empty content/text: %+v", got)
		}
		if got.Text == got.Content {
			t.Fatalf("expected Slack text to escape <, >, &: %q", got.Text)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for webhook delivery")
	}
}
