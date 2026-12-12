package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/loadguard"
)

func busyLoadGuard() *loadguard.Guard {
	cfg := loadguard.DefaultConfig()
	cfg.MaxActiveSessions = 1
	return loadguard.New(cfg, func() loadguard.HubStats {
		return loadguard.HubStats{ActiveQuizSessions: 1}
	}, nil)
}

func TestGameStartEndpointsReturn503WhenServiceBusy(t *testing.T) {
	h := New(Dependencies{
		QuizHub:   hub.NewQuizHub(hub.Dependencies{}),
		LoadGuard: busyLoadGuard(),
	})

	cases := []struct {
		name    string
		call    func(http.ResponseWriter, *http.Request)
		path    string
		pathVal map[string]string
	}{
		{
			name:    "StartQuiz",
			call:    h.StartQuiz,
			path:    "/events/ev-1/modules/mod-1/quiz/start",
			pathVal: map[string]string{"eventID": "ev-1", "moduleID": "mod-1"},
		},
		{
			name:    "LaunchSimpleQuiz",
			call:    h.LaunchSimpleQuiz,
			path:    "/events/ev-1/modules/mod-1/simple-quiz/launch",
			pathVal: map[string]string{"eventID": "ev-1", "moduleID": "mod-1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, nil)
			for k, v := range tc.pathVal {
				req.SetPathValue(k, v)
			}
			rec := httptest.NewRecorder()
			tc.call(rec, req)

			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want 503; body = %s", rec.Code, rec.Body.String())
			}
			if rec.Header().Get("Retry-After") == "" {
				t.Fatalf("missing Retry-After header")
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid json response: %v", err)
			}
			if body["error"] != loadguard.BusyCode {
				t.Fatalf("error = %v, want %q", body["error"], loadguard.BusyCode)
			}
		})
	}
}
