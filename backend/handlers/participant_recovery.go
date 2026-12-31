package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/database"
	"github.com/user/go-expo-sample/backend/hub"
	"github.com/user/go-expo-sample/backend/postgres"
)

const (
	participantRecoveryTTL = 15 * time.Minute
	participantRelinkTTL   = 15 * time.Minute
)

func (h *Handler) CreateParticipantRecovery(w http.ResponseWriter, r *http.Request) {
	eventID := strings.TrimSpace(r.PathValue("eventID"))
	participantID := strings.TrimSpace(r.PathValue("participantID"))
	if eventID == "" || participantID == "" || len(participantID) > 120 {
		http.Error(w, "Invalid participant", http.StatusBadRequest)
		return
	}
	if h.deps.DB == nil || h.deps.Events == nil {
		http.Error(w, "Participant recovery unavailable", http.StatusServiceUnavailable)
		return
	}
	event, err := h.deps.Events.Get(r.Context(), eventID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	tok, err := h.deps.DB.CreateParticipantRecoveryToken(r.Context(), eventID, participantID, participantRecoveryTTL)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Participant not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, database.ErrConflict) {
			http.Error(w, "Cannot create recovery code for a merged participant", http.StatusConflict)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":            tok.ID,
		"eventId":       tok.EventID,
		"eventPin":      event.Pin,
		"participantId": tok.ParticipantID,
		"displayName":   tok.DisplayName,
		"code":          tok.Code,
		"token":         tok.Token,
		"expiresAt":     tok.ExpiresAt,
	})
}

func (h *Handler) RedeemParticipantRecovery(w http.ResponseWriter, r *http.Request) {
	// Generous per-IP limit to support 100-150 players behind shared venue Wi-Fi NAT.
	if !enforceRateLimit(w, r, "participant_recovery_redeem", 120, time.Minute) {
		return
	}
	if h.deps.DB == nil || h.deps.Events == nil {
		http.Error(w, "Participant recovery unavailable", http.StatusServiceUnavailable)
		return
	}
	var input struct {
		Token   string `json:"token"`
		Code    string `json:"code"`
		EventID string `json:"eventId"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	token := strings.TrimSpace(input.Token)
	code := postgres.NormalizeRecoveryCode(input.Code)
	eventID := strings.TrimSpace(input.EventID)
	if (token == "" && len(code) != 6) || len(token) > 128 || len(input.Code) > 32 || len(eventID) > 120 {
		http.Error(w, "Invalid recovery request", http.StatusBadRequest)
		return
	}

	participant, err := h.deps.DB.RedeemParticipantRecoveryToken(r.Context(), token, code, eventID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Recovery code is invalid or expired", http.StatusNotFound)
			return
		}
		if errors.Is(err, database.ErrConflict) {
			http.Error(w, "Participant is no longer active", http.StatusConflict)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	event, err := h.deps.Events.Get(r.Context(), participant.EventID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	invalidateEventCache(event.ID)

	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"event":       publicEvent(*event),
		"participant": participant,
	})
}

func (h *Handler) RelinkParticipant(w http.ResponseWriter, r *http.Request) {
	eventID := strings.TrimSpace(r.PathValue("eventID"))
	if eventID == "" {
		http.Error(w, "Event ID required", http.StatusBadRequest)
		return
	}
	if h.deps.DB == nil {
		http.Error(w, "Participant recovery unavailable", http.StatusServiceUnavailable)
		return
	}
	var input struct {
		FromParticipantID string `json:"fromParticipantId"`
		ToParticipantID   string `json:"toParticipantId"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	fromID := strings.TrimSpace(input.FromParticipantID)
	toID := strings.TrimSpace(input.ToParticipantID)
	if fromID == "" || toID == "" || fromID == toID || len(fromID) > 120 || len(toID) > 120 {
		http.Error(w, "Choose two distinct participants", http.StatusBadRequest)
		return
	}

	relink, err := h.deps.DB.CreateParticipantRelink(r.Context(), eventID, fromID, toID, participantRelinkTTL)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Participant not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, database.ErrConflict) {
			http.Error(w, "Cannot link this participant; use QR or recovery code instead", http.StatusConflict)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	invalidateEventCache(eventID)
	if h.deps.QuizHub != nil {
		// Deliver wake-up hint strictly to the target duplicate player's sockets (no secret or bearer token).
		h.deps.QuizHub.SendToEventPlayer(eventID, relink.FromParticipantID, hub.ServerMessage{
			Type: "participant:relink",
			Payload: map[string]any{
				"eventId":           eventID,
				"fromUserId":        relink.FromParticipantID,
				"relinkId":          relink.RelinkID,
				"targetDisplayName": relink.TargetDisplayName,
			},
		})
	}

	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"relinkId":          relink.RelinkID,
		"eventId":           relink.EventID,
		"fromParticipantId": relink.FromParticipantID,
		"toParticipantId":   relink.ToParticipantID,
		"targetDisplayName": relink.TargetDisplayName,
		"expiresAt":         relink.ExpiresAt,
	})
}

func (h *Handler) ClaimParticipantRelink(w http.ResponseWriter, r *http.Request) {
	eventID := strings.TrimSpace(r.PathValue("eventID"))
	if eventID == "" {
		http.Error(w, "Event ID required", http.StatusBadRequest)
		return
	}
	if h.deps.DB == nil {
		http.Error(w, "Participant recovery unavailable", http.StatusServiceUnavailable)
		return
	}
	var input struct {
		FromUserID string `json:"fromUserId"`
		FromSecret string `json:"fromSecret"`
		RelinkID   string `json:"relinkId"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	fromID := strings.TrimSpace(input.FromUserID)
	relinkID := strings.TrimSpace(input.RelinkID)
	if fromID == "" || input.FromSecret == "" || len(fromID) > 120 || len(input.FromSecret) > 128 || len(relinkID) > 120 {
		http.Error(w, "Invalid relink claim", http.StatusBadRequest)
		return
	}
	// Rate-limit per (event, participant) rather than shared venue NAT IP.
	if !enforceUserCreationRateLimit(w, r, eventID+"|"+fromID, "participant_relink_claim", 20, time.Minute) {
		return
	}

	result, err := h.deps.DB.ClaimParticipantRelink(r.Context(), eventID, fromID, input.FromSecret, relinkID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			http.Error(w, "Relink request not found or expired", http.StatusNotFound)
			return
		}
		if errors.Is(err, database.ErrConflict) {
			http.Error(w, "Invalid participant credentials", http.StatusForbidden)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	invalidateEventCache(eventID)
	for _, act := range result.UpdatedTeamsActivities {
		h.teamsChanged(act)
	}
	if h.deps.QuizHub != nil {
		h.deps.QuizHub.MigrateSessionPlayer(eventID, fromID, result.Participant.ID, result.Participant.DisplayName)
	}

	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"eventId":     eventID,
		"participant": result.Participant,
	})
}
