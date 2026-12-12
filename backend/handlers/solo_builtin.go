package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/soloengine"
)

func readSoloSessionToken(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("X-Solo-Session-Token"))
}

func writeBuiltinSoloError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, soloengine.ErrInvalidInput), errors.Is(err, soloengine.ErrUnsupported):
		writeRequestError(w, err, http.StatusBadRequest)
	case errors.Is(err, soloengine.ErrUnauthorized):
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	case errors.Is(err, soloengine.ErrNotFound):
		http.Error(w, "Not found", http.StatusNotFound)
	case errors.Is(err, soloengine.ErrConflict):
		http.Error(w, "Conflict", http.StatusConflict)
	case errors.Is(err, soloengine.ErrSessionCapacity):
		http.Error(w, "Built-in game session capacity reached", http.StatusServiceUnavailable)
	default:
		writeRequestError(w, err, http.StatusInternalServerError)
	}
}

func (h *Handler) resolveBuiltinGame(w http.ResponseWriter, r *http.Request) (string, soloengine.BuiltinGame, bool) {
	if h.deps.BuiltinSolo == nil {
		http.Error(w, "Built-in solo games unavailable", http.StatusServiceUnavailable)
		return "", nil, false
	}
	slug := strings.TrimSpace(r.PathValue("slug"))
	game, ok := h.deps.BuiltinSolo.Get(slug)
	if !ok {
		http.Error(w, "Not found", http.StatusNotFound)
		return "", nil, false
	}
	if h.deps.Solo != nil {
		if _, err := h.deps.Solo.GetPublishedGame(r.Context(), slug); err != nil {
			writeRequestError(w, err, http.StatusNotFound)
			return "", nil, false
		}
	}
	return slug, game, true
}

func readRawJSONBody(w http.ResponseWriter, r *http.Request) (json.RawMessage, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if r.Body == nil || r.Body == http.NoBody {
		return nil, nil
	}
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(string(b))
	if trimmed == "" {
		return nil, nil
	}
	if !json.Valid([]byte(trimmed)) {
		return nil, errors.New("invalid json")
	}
	return json.RawMessage(trimmed), nil
}

// GetBuiltinSoloMeta returns pool metadata, modes, and AI status for a built-in solo game.
func (h *Handler) GetBuiltinSoloMeta(w http.ResponseWriter, r *http.Request) {
	_, game, ok := h.resolveBuiltinGame(w, r)
	if !ok {
		return
	}
	lang := strings.TrimSpace(r.URL.Query().Get("lang"))
	if lang == "" {
		lang = "en"
	}
	extra := map[string]string{
		"topic": strings.TrimSpace(r.URL.Query().Get("topic")),
	}
	meta, err := game.Meta(lang, extra)
	if err != nil {
		writeBuiltinSoloError(w, err)
		return
	}
	writeSoloJSON(w, http.StatusOK, meta)
}

// CreateBuiltinSoloSession starts a new session for a built-in solo game.
func (h *Handler) CreateBuiltinSoloSession(w http.ResponseWriter, r *http.Request) {
	if !enforceRateLimit(w, r, "solo:builtin_session", 30, time.Minute) {
		return
	}
	_, game, ok := h.resolveBuiltinGame(w, r)
	if !ok {
		return
	}
	if !h.enforceGameStartCapacity(w) {
		return
	}
	raw, err := readRawJSONBody(w, r)
	if err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	_, _, resp, err := game.CreateSession(r.Context(), raw)
	if err != nil {
		writeBuiltinSoloError(w, err)
		return
	}
	writeSoloJSON(w, http.StatusCreated, resp)
}

// UseBuiltinSoloHint reveals a hint for the active round if supported by the game.
func (h *Handler) UseBuiltinSoloHint(w http.ResponseWriter, r *http.Request) {
	_, game, ok := h.resolveBuiltinGame(w, r)
	if !ok {
		return
	}
	sessionID := strings.TrimSpace(r.PathValue("sessionID"))
	token := readSoloSessionToken(r)
	if token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	raw, err := readRawJSONBody(w, r)
	if err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	resp, err := game.UseHint(r.Context(), sessionID, token, raw)
	if err != nil {
		writeBuiltinSoloError(w, err)
		return
	}
	writeSoloJSON(w, http.StatusOK, resp)
}

// SubmitBuiltinSoloAnswer evaluates a round submission and optionally records finished runs to the leaderboard.
func (h *Handler) SubmitBuiltinSoloAnswer(w http.ResponseWriter, r *http.Request) {
	slug, game, ok := h.resolveBuiltinGame(w, r)
	if !ok {
		return
	}
	answerLimit := 90
	if slug == "odd-one-out" || slug == "continue-verse" {
		answerLimit = 40
	}
	if !enforceRateLimit(w, r, "solo:builtin_answer:"+slug, answerLimit, time.Minute) {
		return
	}
	sessionID := strings.TrimSpace(r.PathValue("sessionID"))
	token := readSoloSessionToken(r)
	if token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	raw, err := readRawJSONBody(w, r)
	if err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	resp, claim, err := game.SubmitAnswer(r.Context(), sessionID, token, raw)
	if err != nil {
		writeBuiltinSoloError(w, err)
		return
	}
	h.writeBuiltinSessionResponse(w, r, slug, game, sessionID, token, resp, claim)
}

// FinishBuiltinSoloSession ends an active built-in session early and returns its summary.
func (h *Handler) FinishBuiltinSoloSession(w http.ResponseWriter, r *http.Request) {
	slug, game, ok := h.resolveBuiltinGame(w, r)
	if !ok {
		return
	}
	sessionID := strings.TrimSpace(r.PathValue("sessionID"))
	token := readSoloSessionToken(r)
	if token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	resp, claim, err := game.FinishSession(r.Context(), sessionID, token)
	if err != nil {
		writeBuiltinSoloError(w, err)
		return
	}
	h.writeBuiltinSessionResponse(w, r, slug, game, sessionID, token, resp, claim)
}

// ClaimBuiltinSoloScore records a finished session's server-verified score after a guest sets a nickname.
func (h *Handler) ClaimBuiltinSoloScore(w http.ResponseWriter, r *http.Request) {
	if h.deps.Solo == nil {
		http.Error(w, "Solo service unavailable", http.StatusServiceUnavailable)
		return
	}
	slug, game, ok := h.resolveBuiltinGame(w, r)
	if !ok {
		return
	}
	sessionID := strings.TrimSpace(r.PathValue("sessionID"))
	sessionToken := readSoloSessionToken(r)
	if sessionToken == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	playerID, playerToken := readSoloPlayerCredentials(r)
	if playerID == "" || playerToken == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	player, err := h.deps.Solo.AuthenticatePlayer(r.Context(), playerID, playerToken)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	claim, err := game.ExtractClaim(sessionID, sessionToken)
	if err != nil {
		writeBuiltinSoloError(w, err)
		return
	}
	if !game.MarkClaimed(sessionID, sessionToken) {
		http.Error(w, "Score already claimed", http.StatusConflict)
		return
	}

	res, err := h.deps.Solo.RecordBuiltinRun(r.Context(), slug, player.ID, claim)
	if err != nil {
		game.UnmarkClaimed(sessionID, sessionToken)
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, res)
}

func (h *Handler) tryAutoRecordBuiltinClaim(
	r *http.Request,
	slug string,
	game soloengine.BuiltinGame,
	sessionID, sessionToken string,
	claim *soloengine.ClaimPayload,
) *models.ClaimSoloBuiltinResponse {
	playerID, playerToken := readSoloPlayerCredentials(r)
	if playerID == "" || playerToken == "" {
		return nil
	}
	player, err := h.deps.Solo.AuthenticatePlayer(r.Context(), playerID, playerToken)
	if err != nil {
		return nil
	}
	if !game.MarkClaimed(sessionID, sessionToken) {
		return nil
	}
	res, err := h.deps.Solo.RecordBuiltinRun(r.Context(), slug, player.ID, claim)
	if err != nil {
		game.UnmarkClaimed(sessionID, sessionToken)
		return nil
	}
	return res
}

func (h *Handler) writeBuiltinSessionResponse(
	w http.ResponseWriter,
	r *http.Request,
	slug string,
	game soloengine.BuiltinGame,
	sessionID, token string,
	resp any,
	claim *soloengine.ClaimPayload,
) {
	if claim != nil && h.deps.Solo != nil {
		if lbRes := h.tryAutoRecordBuiltinClaim(r, slug, game, sessionID, token, claim); lbRes != nil {
			if merged, ok := mergeLeaderboardResult(resp, lbRes); ok {
				writeSoloJSON(w, http.StatusOK, merged)
				return
			}
		}
	}
	writeSoloJSON(w, http.StatusOK, resp)
}

func mergeLeaderboardResult(resp any, lb *models.ClaimSoloBuiltinResponse) (map[string]any, bool) {
	if m, ok := resp.(map[string]any); ok {
		m["leaderboardResult"] = lb
		return m, true
	}
	raw, err := json.Marshal(resp)
	if err != nil {
		return nil, false
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, false
	}
	m["leaderboardResult"] = lb
	return m, true
}
