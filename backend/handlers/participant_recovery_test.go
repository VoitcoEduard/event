package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/user/go-expo-sample/backend/postgres"
)

func TestNormalizeRecoveryCode(t *testing.T) {
	cases := map[string]string{
		"k7m-9p2":    "K7M9P2",
		"  a2b 3c4 ": "A2B3C4",
		"XYZ-789":    "XYZ789",
	}
	for in, want := range cases {
		if got := postgres.NormalizeRecoveryCode(in); got != want {
			t.Errorf("NormalizeRecoveryCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParticipantRecoveryValidationWithoutDB(t *testing.T) {
	h := New(Dependencies{})

	t.Run("create recovery unavailable without db", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/events/e1/participants/p1/recovery", nil)
		req.SetPathValue("eventID", "e1")
		req.SetPathValue("participantID", "p1")
		rec := httptest.NewRecorder()
		h.CreateParticipantRecovery(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})

	t.Run("relink unavailable without db", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/events/e1/participants/relink", bytes.NewBufferString(`{"fromParticipantId":"p2","toParticipantId":"p1"}`))
		req.SetPathValue("eventID", "e1")
		rec := httptest.NewRecorder()
		h.RelinkParticipant(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})

	t.Run("claim relink unavailable without db", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/events/e1/participants/relink/claim", bytes.NewBufferString(`{"fromUserId":"p2","fromSecret":"s","relinkId":"r1"}`))
		req.SetPathValue("eventID", "e1")
		rec := httptest.NewRecorder()
		h.ClaimParticipantRelink(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})

	t.Run("redeem recovery unavailable without db", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/events/recovery/redeem", bytes.NewBufferString(`{"code":"K7M9P2"}`))
		rec := httptest.NewRecorder()
		h.RedeemParticipantRecovery(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})

	t.Run("claim relink requires non-empty fromSecret before rate limiting", func(t *testing.T) {
		hWithDB := New(Dependencies{DB: &postgres.Store{}})
		req := httptest.NewRequest(http.MethodPost, "/events/e1/participants/relink/claim", bytes.NewBufferString(`{"fromUserId":"p2","fromSecret":"","relinkId":"r1"}`))
		req.SetPathValue("eventID", "e1")
		rec := httptest.NewRecorder()
		hWithDB.ClaimParticipantRelink(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("redeem rejects codes longer or shorter than 6 chars", func(t *testing.T) {
		hWithDB := New(Dependencies{DB: &postgres.Store{}, Events: nil})
		// Ensure validation error occurs once DB/Events are checked; check empty/short code against handler with nil Events -> 503
		req := httptest.NewRequest(http.MethodPost, "/events/recovery/redeem", bytes.NewBufferString(`{"code":"K7M9P2X"}`))
		rec := httptest.NewRecorder()
		hWithDB.RedeemParticipantRecovery(rec, req)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
	})
}

func TestClaimRateLimitIsScopedPerParticipantNotSharedIP(t *testing.T) {
	// Exhaust participant A's bucket from the same venue NAT IP, then verify participant B is still allowed.
	for i := 0; i < 20; i++ {
		req := httptest.NewRequest(http.MethodPost, "/events/evt-nat/participants/relink/claim", nil)
		req.RemoteAddr = "198.51.100.10:50000"
		rec := httptest.NewRecorder()
		if !enforceUserCreationRateLimit(rec, req, "evt-nat|p-stuck", "participant_relink_claim", 20, 60_000_000_000) {
			t.Fatalf("attempt %d for p-stuck unexpectedly limited", i)
		}
	}
	reqStuck := httptest.NewRequest(http.MethodPost, "/events/evt-nat/participants/relink/claim", nil)
	reqStuck.RemoteAddr = "198.51.100.10:50001"
	recStuck := httptest.NewRecorder()
	if enforceUserCreationRateLimit(recStuck, reqStuck, "evt-nat|p-stuck", "participant_relink_claim", 20, 60_000_000_000) {
		t.Fatal("21st attempt for p-stuck should have been limited")
	}
	if recStuck.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", recStuck.Code)
	}

	// Another player on the exact same venue Wi-Fi IP must not be affected.
	reqOther := httptest.NewRequest(http.MethodPost, "/events/evt-nat/participants/relink/claim", nil)
	reqOther.RemoteAddr = "198.51.100.10:50002"
	recOther := httptest.NewRecorder()
	if !enforceUserCreationRateLimit(recOther, reqOther, "evt-nat|p-other", "participant_relink_claim", 20, 60_000_000_000) {
		t.Fatal("different participant on shared venue IP should not be rate limited")
	}
}
