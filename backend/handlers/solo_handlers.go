package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

func readSoloPlayerCredentials(r *http.Request) (playerID, token string) {
	playerID = strings.TrimSpace(r.Header.Get("X-Solo-Player-ID"))
	token = strings.TrimSpace(r.Header.Get("X-Solo-Player-Token"))
	return playerID, token
}

func readSoloRunToken(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("X-Solo-Run-Token"))
}

func writeSoloJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (h *Handler) CreateSoloPlayer(w http.ResponseWriter, r *http.Request) {
	if !enforceRateLimit(w, r, "solo:create_player", 20, time.Minute) {
		return
	}
	var req models.CreateSoloPlayerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.DisplayName) == "" || len(req.DisplayName) > 120 {
		http.Error(w, "Invalid displayName", http.StatusBadRequest)
		return
	}
	player, err := h.deps.Solo.CreatePlayer(r.Context(), req.DisplayName)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusCreated, player)
}

func (h *Handler) GetSoloPlayerMe(w http.ResponseWriter, r *http.Request) {
	playerID, token := readSoloPlayerCredentials(r)
	if playerID == "" || token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	player, err := h.deps.Solo.AuthenticatePlayer(r.Context(), playerID, token)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, player)
}

func (h *Handler) UpdateSoloPlayerMe(w http.ResponseWriter, r *http.Request) {
	playerID, token := readSoloPlayerCredentials(r)
	if playerID == "" || token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	var req models.UpdateSoloPlayerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.DisplayName) == "" || len(req.DisplayName) > 120 {
		http.Error(w, "Invalid displayName", http.StatusBadRequest)
		return
	}
	player, err := h.deps.Solo.UpdatePlayerName(r.Context(), playerID, token, req.DisplayName)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, player)
}

func (h *Handler) ListSoloGames(w http.ResponseWriter, r *http.Request) {
	games, err := h.deps.Solo.ListPublishedGames(r.Context())
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, games)
}

func (h *Handler) GetSoloGame(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("gameID")
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}
	game, err := h.deps.Solo.GetPublishedGame(r.Context(), gameID)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, game)
}

func parsePaginationParams(r *http.Request, defaultLimit int) (int, int) {
	limit := defaultLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	offset := 0
	if v := r.URL.Query().Get("offset"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 0 {
			offset = parsed
		}
	}
	return limit, offset
}

func (h *Handler) GetSoloLeaderboard(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("gameID")
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}
	limit, offset := parsePaginationParams(r, 25)
	callerID, callerToken := readSoloPlayerCredentials(r)
	verifiedCallerID := ""
	if callerID != "" && callerToken != "" {
		if _, err := h.deps.Solo.AuthenticatePlayer(r.Context(), callerID, callerToken); err == nil {
			verifiedCallerID = callerID
		}
	}
	boardKey := strings.TrimSpace(r.URL.Query().Get("board"))
	lb, err := h.deps.Solo.GetLeaderboard(r.Context(), gameID, boardKey, limit, offset, verifiedCallerID)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, lb)
}

func (h *Handler) StartSoloRun(w http.ResponseWriter, r *http.Request) {
	if !enforceRateLimit(w, r, "solo:start_run", 30, time.Minute) {
		return
	}
	gameID := r.PathValue("gameID")
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}
	playerID, token := readSoloPlayerCredentials(r)
	if playerID == "" || token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	player, err := h.deps.Solo.AuthenticatePlayer(r.Context(), playerID, token)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	if !h.enforceGameStartCapacity(w) {
		return
	}
	resp, err := h.deps.Solo.StartRun(r.Context(), gameID, player.ID)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusCreated, resp)
}

func (h *Handler) GetSoloRun(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("runID")
	runToken := readSoloRunToken(r)
	if runID == "" || runToken == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	resp, err := h.deps.Solo.GetRun(r.Context(), runID, runToken)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, resp)
}

func (h *Handler) SubmitSoloAnswer(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("runID")
	runToken := readSoloRunToken(r)
	if runID == "" || runToken == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	var req models.SubmitSoloAnswerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	resp, err := h.deps.Solo.SubmitAnswer(r.Context(), runID, runToken, req)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, resp)
}

func (h *Handler) FinishSoloRun(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("runID")
	runToken := readSoloRunToken(r)
	if runID == "" || runToken == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	resp, err := h.deps.Solo.FinishRun(r.Context(), runID, runToken)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, resp)
}

func (h *Handler) AdvanceSoloRun(w http.ResponseWriter, r *http.Request) {
	runID := r.PathValue("runID")
	runToken := readSoloRunToken(r)
	if runID == "" || runToken == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	resp, err := h.deps.Solo.AdvanceRun(r.Context(), runID, runToken)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, resp)
}

func (h *Handler) ListSoloGamesAdmin(w http.ResponseWriter, r *http.Request) {
	games, err := h.deps.Solo.ListAllGamesAdmin(r.Context())
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, games)
}

func (h *Handler) UpdateSoloGameAdmin(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("gameID")
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}
	var req models.UpdateSoloGameAdminRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	game, err := h.deps.Solo.UpdateGameAdmin(r.Context(), gameID, req)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, game)
}

func (h *Handler) GetSoloLeaderboardAdmin(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("gameID")
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}
	limit, offset := parsePaginationParams(r, 50)
	boardKey := strings.TrimSpace(r.URL.Query().Get("board"))
	lb, err := h.deps.Solo.GetLeaderboardAdmin(r.Context(), gameID, boardKey, limit, offset)
	if err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	writeSoloJSON(w, http.StatusOK, lb)
}

func (h *Handler) ResetSoloLeaderboardAdmin(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("gameID")
	if gameID == "" {
		http.Error(w, "Game ID required", http.StatusBadRequest)
		return
	}
	boardKey := strings.TrimSpace(r.URL.Query().Get("board"))
	if err := h.deps.Solo.ResetLeaderboard(r.Context(), gameID, boardKey); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteSoloLeaderboardEntryAdmin(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("gameID")
	playerID := r.PathValue("playerID")
	if gameID == "" || playerID == "" {
		http.Error(w, "Game ID and Player ID required", http.StatusBadRequest)
		return
	}
	boardKey := strings.TrimSpace(r.URL.Query().Get("board"))
	if err := h.deps.Solo.DeleteLeaderboardEntry(r.Context(), gameID, boardKey, playerID); err != nil {
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
