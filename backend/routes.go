package main

import (
	"net/http"
	"strings"

	"github.com/user/go-expo-sample/backend/auth"
	"github.com/user/go-expo-sample/backend/handlers"
)

type routeEntry struct {
	pattern string
	handler http.HandlerFunc
	// minRole is the minimum global role required to reach the handler:
	// "" (public), auth.RoleHost (any active Google user), or auth.RoleAdmin.
	minRole string
}

// routeTable lists every API route together with its role gate. Owner-only
// user management and access-request review live under /auth/* and are
// registered by the auth service.
// Event-scoped routes with minRole=RoleHost pass through RequireEventAccess,
// which limits hosts to quick games (kind="quick_game") that they own.
// Pro Events (kind="event") and global admin tools require RoleAdmin.
func routeTable(h *handlers.Handler) []routeEntry {
	return []routeEntry{
		{"GET /events", h.GetEvents, auth.RoleAdmin},
		{"POST /events", h.CreateEvent, auth.RoleAdmin},
		{"POST /events/connect", h.ConnectToEvent, ""},
		{"GET /events/{eventID}", h.GetEvent, ""},
		{"PUT /events/{eventID}", h.UpdateEvent, auth.RoleAdmin},
		{"DELETE /events/{eventID}", h.DeleteEvent, auth.RoleAdmin},
		{"PUT /events/{eventID}/status", h.UpdateEventStatus, auth.RoleAdmin},
		{"GET /events/{eventID}/screensaver", h.GetScreensaverConfig, ""},
		{"PUT /events/{eventID}/screensaver", h.UpdateScreensaverConfig, auth.RoleAdmin},
		{"GET /events/{eventID}/screen-state", h.GetScreenState, ""},
		{"PUT /events/{eventID}/screen-state", h.UpdateScreenState, auth.RoleHost},
		{"GET /events/{eventID}/screen-stream", h.ScreenStream, ""},
		{"GET /events/{eventID}/slides", h.GetSlides, ""},
		{"PUT /events/{eventID}/slides", h.SaveSlides, auth.RoleAdmin},
		{"GET /events/{eventID}/timers", h.GetTimerPresets, auth.RoleAdmin},
		{"PUT /events/{eventID}/timers", h.SaveTimerPresets, auth.RoleAdmin},
		{"POST /events/{eventID}/timer/action", h.TimerAction, auth.RoleAdmin},
		{"GET /events/{eventID}/teams", h.GetTeams, auth.RoleAdmin},
		{"GET /events/{eventID}/modules/{moduleID}/teams/state", h.GetTeamsActivity, ""},
		{"GET /events/{eventID}/modules/{moduleID}/teams/projector", h.GetTeamsActivityProjector, ""},
		{"GET /events/{eventID}/modules/{moduleID}/teams/admin", h.GetTeamsActivityAdmin, auth.RoleAdmin},
		{"GET /events/{eventID}/modules/{moduleID}/teams/stream", h.TeamsActivityStream, ""},
		{"POST /events/{eventID}/modules/{moduleID}/teams/join", h.JoinTeamsActivity, ""},
		{"POST /events/{eventID}/modules/{moduleID}/teams/choose", h.ChooseTeamsActivity, ""},
		{"POST /events/{eventID}/modules/{moduleID}/teams/role", h.ClaimTeamsRole, ""},
		{"POST /events/{eventID}/modules/{moduleID}/teams/actions", h.TeamsActivityAction, auth.RoleAdmin},
		{"GET /events/{eventID}/scores", h.GetEventScores, auth.RoleAdmin},
		{"PUT /events/{eventID}/modules/{moduleID}/manual-score-target", h.SetManualScoreTarget, auth.RoleAdmin},
		{"PUT /events/{eventID}/modules/{moduleID}/manual-scores/{target}/{targetID}", h.SetManualScore, auth.RoleAdmin},
		{"GET /events/{eventID}/participants", h.GetParticipants, auth.RoleHost},
		{"POST /events/{eventID}/participants/join", h.JoinEvent, ""},
		{"POST /events/{eventID}/participants/{participantID}/name", h.UpdateParticipantName, ""},
		{"POST /events/{eventID}/participants/{participantID}/recovery", h.CreateParticipantRecovery, auth.RoleHost},
		{"POST /events/{eventID}/participants/relink", h.RelinkParticipant, auth.RoleHost},
		{"POST /events/{eventID}/participants/relink/claim", h.ClaimParticipantRelink, ""},
		{"POST /events/recovery/redeem", h.RedeemParticipantRecovery, ""},
		{"POST /events/{eventID}/modules", h.AddModule, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/import-templates", h.ImportTemplatesToEvent, auth.RoleAdmin},
		{"GET /events/{eventID}/modules/{moduleID}", h.GetModule, ""},
		{"PUT /events/{eventID}/modules/{moduleID}", h.UpdateModule, auth.RoleAdmin},
		{"DELETE /events/{eventID}/modules/{moduleID}", h.DeleteModule, auth.RoleAdmin},
		{"PUT /events/{eventID}/modules/{moduleID}/status", h.UpdateModuleStatus, auth.RoleHost},
		{"PUT /events/{eventID}/modules/{moduleID}/publish", h.PublishModule, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/response", h.SubmitModuleResponse, ""},
		{"GET /events/{eventID}/modules/{moduleID}/responses", h.GetModuleResponses, auth.RoleHost},
		{"PUT /events/{eventID}/modules/{moduleID}/responses/{responseID}", h.UpdateModuleResponse, auth.RoleHost},
		{"PUT /events/{eventID}/modules/{moduleID}/quiz-scores/{userID}", h.UpdateQuizScore, auth.RoleHost},
		{"PUT /events/{eventID}/modules/{moduleID}/quiz/questions", h.UpdateQuizQuestions, auth.RoleAdmin},
		{"GET /events/{eventID}/modules/{moduleID}/quiz/state", h.GetQuizState, ""},
		{"POST /events/{eventID}/modules/{moduleID}/quiz/start", h.StartQuiz, auth.RoleHost},
		{"POST /events/{eventID}/modules/{moduleID}/quiz/next", h.NextQuestion, auth.RoleHost},
		{"GET /events/{eventID}/modules/{moduleID}/quiz/results", h.GetQuizResults, ""},
		{"POST /events/{eventID}/modules/{moduleID}/quiz/reset", h.ResetQuiz, auth.RoleHost},
		{"GET /events/{eventID}/modules/{moduleID}/supply-hunt/state", h.GetSupplyHuntState, ""},
		{"GET /events/{eventID}/modules/{moduleID}/supply-hunt/player-scans", h.GetSupplyHuntPlayerScans, ""},
		{"POST /events/{eventID}/modules/{moduleID}/supply-hunt/player-scan", h.PlayerScanSupplyHuntCard, ""},
		{"GET /events/{eventID}/modules/{moduleID}/supply-hunt/admin", h.GetSupplyHuntAdmin, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/supply-hunt/scan", h.ScanSupplyHuntCard, auth.RoleAdmin},
		{"DELETE /events/{eventID}/modules/{moduleID}/supply-hunt/scan/{scanID}", h.DeleteSupplyHuntScan, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/supply-hunt/undo", h.UndoSupplyHuntScan, auth.RoleAdmin},
		{"PUT /events/{eventID}/modules/{moduleID}/supply-hunt/settings", h.UpdateSupplyHuntSettings, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/supply-hunt/publish-scores", h.PublishSupplyHuntScores, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/supply-hunt/reset-scans", h.ResetSupplyHuntScans, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/supply-hunt/pause", h.PauseSupplyHuntQuiz, auth.RoleHost},
		{"POST /events/{eventID}/modules/{moduleID}/supply-hunt/resume", h.ResumeSupplyHuntQuiz, auth.RoleHost},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/launch", h.LaunchSimpleQuiz, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/open", h.OpenSimpleQuizQuestion, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/lock", h.LockSimpleQuizAnswers, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/next", h.NextSimpleQuizQuestion, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/end-answering", h.EndSimpleQuizAnswering, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/resume", h.ResumeSimpleQuiz, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/reveal", h.RevealSimpleQuizAnswer, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/publish", h.PublishSimpleQuizResults, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/update-published", h.UpdateSimpleQuizPublished, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/complete", h.CompleteSimpleQuiz, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/reset", h.ResetSimpleQuiz, auth.RoleAdmin},
		{"PUT /events/{eventID}/modules/{moduleID}/simple-quiz/players/{playerID}/participant", h.LinkSimpleQuizParticipant, auth.RoleAdmin},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/join", h.JoinSimpleQuiz, ""},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/answers", h.SubmitSimpleQuizAnswer, ""},
		{"GET /events/{eventID}/modules/{moduleID}/simple-quiz/state", h.GetSimpleQuizState, ""},
		{"GET /events/{eventID}/modules/{moduleID}/simple-quiz/queue", h.GetSimpleQuizQueue, ""},
		{"PUT /events/{eventID}/modules/{moduleID}/simple-quiz/grade", h.GradeSimpleQuizAnswer, ""},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/undo", h.UndoSimpleQuizGrade, ""},
		{"GET /events/{eventID}/modules/{moduleID}/simple-quiz/results", h.GetSimpleQuizResults, ""},
		{"POST /events/{eventID}/modules/{moduleID}/simple-quiz/judge-token/rotate", h.RotateSimpleQuizJudgeToken, auth.RoleAdmin},
		{"GET /events/{eventID}/modules/{moduleID}/wrongpictures/preload", h.PreloadWrongPictures, ""},
		{"GET /quick-games/active", h.ListActiveQuickGames, auth.RoleHost},
		{"POST /quick-games/{templateID}/launch", h.LaunchQuickGame, auth.RoleHost},
		{"POST /quick-games/{eventID}/end", h.EndQuickGame, auth.RoleHost},
		{"GET /screensavers", h.GetScreensavers, ""},
		{"POST /screensavers", h.CreateScreensaver, auth.RoleAdmin},
		{"DELETE /screensavers/{screensaverID}", h.DeleteScreensaver, auth.RoleAdmin},
		{"GET /tracks", h.GetTracks, ""},
		{"POST /tracks", h.CreateTrack, auth.RoleAdmin},
		{"DELETE /tracks/{trackID}", h.DeleteTrack, auth.RoleAdmin},
		{"GET /templates", h.GetTemplates, auth.RoleHost},
		{"POST /templates", h.SaveTemplate, auth.RoleHost},
		{"POST /templates/{templateID}/duplicate", h.DuplicateTemplate, auth.RoleHost},
		{"PUT /templates/{templateID}", h.UpdateTemplate, auth.RoleHost},
		{"DELETE /templates/{templateID}", h.DeleteTemplate, auth.RoleHost},
		{"POST /media/upload", h.UploadMedia, auth.RoleHost},
		{"POST /media/upload-audio", h.UploadAudioMedia, auth.RoleHost},
		{"GET /media/{mediaID}/file", h.ServeMedia, ""},
		{"GET /media/{mediaID}", h.GetMedia, auth.RoleHost},
		{"DELETE /media/{mediaID}", h.DeleteMedia, auth.RoleAdmin},
		{"POST /solo/players", h.CreateSoloPlayer, ""},
		{"GET /solo/players/me", h.GetSoloPlayerMe, ""},
		{"PATCH /solo/players/me", h.UpdateSoloPlayerMe, ""},
		{"GET /solo/games", h.ListSoloGames, ""},
		{"GET /solo/games/{gameID}", h.GetSoloGame, ""},
		{"GET /solo/games/{gameID}/leaderboard", h.GetSoloLeaderboard, ""},
		{"POST /solo/games/{gameID}/runs", h.StartSoloRun, ""},
		{"GET /solo/runs/{runID}", h.GetSoloRun, ""},
		{"POST /solo/runs/{runID}/answer", h.SubmitSoloAnswer, ""},
		{"POST /solo/runs/{runID}/next", h.AdvanceSoloRun, ""},
		{"POST /solo/runs/{runID}/finish", h.FinishSoloRun, ""},
		{"GET /solo/admin/games", h.ListSoloGamesAdmin, auth.RoleAdmin},
		{"PUT /solo/admin/games/{gameID}", h.UpdateSoloGameAdmin, auth.RoleAdmin},
		{"GET /solo/admin/games/{gameID}/leaderboard", h.GetSoloLeaderboardAdmin, auth.RoleAdmin},
		{"DELETE /solo/admin/games/{gameID}/leaderboard", h.ResetSoloLeaderboardAdmin, auth.RoleAdmin},
		{"DELETE /solo/admin/games/{gameID}/leaderboard/{playerID}", h.DeleteSoloLeaderboardEntryAdmin, auth.RoleAdmin},
		{"GET /solo/builtin/{slug}/meta", h.GetBuiltinSoloMeta, ""},
		{"POST /solo/builtin/{slug}/sessions", h.CreateBuiltinSoloSession, ""},
		{"POST /solo/builtin/{slug}/sessions/{sessionID}/hint", h.UseBuiltinSoloHint, ""},
		{"POST /solo/builtin/{slug}/sessions/{sessionID}/answer", h.SubmitBuiltinSoloAnswer, ""},
		{"POST /solo/builtin/{slug}/sessions/{sessionID}/finish", h.FinishBuiltinSoloSession, ""},
		{"POST /solo/builtin/{slug}/sessions/{sessionID}/claim", h.ClaimBuiltinSoloScore, ""},
		{"GET /benchmark/metrics", h.GetBenchmarkMetrics, auth.RoleAdmin},
		{"GET /benchmark/sandbox", h.GetBenchmarkSandbox, auth.RoleAdmin},
		{"POST /benchmark/sandbox", h.CreateBenchmarkSandbox, auth.RoleAdmin},
		{"POST /benchmark/sandbox/{eventID}/action", h.BenchmarkSandboxAction, auth.RoleAdmin},
		{"DELETE /benchmark/sandbox/{eventID}", h.DeleteBenchmarkSandbox, auth.RoleAdmin},
	}
}

func registerRoutes(mux *http.ServeMux, h *handlers.Handler) {
	mux.HandleFunc("GET /ws", h.ServeWs)

	paths := make(map[string]bool)
	for _, route := range routeTable(h) {
		handler := route.handler
		if strings.Contains(route.pattern, "/simple-quiz/") {
			handler = h.RequireSimpleQuizModule(handler)
		}
		if route.minRole == auth.RoleHost {
			if strings.Contains(route.pattern, "/events/{eventID}") {
				handler = h.RequireEventAccess(handler)
			}
		}
		if route.minRole != "" {
			handler = h.RequireRole(route.minRole, handler)
		}
		mux.HandleFunc(route.pattern, handler)
		paths[strings.SplitN(route.pattern, " ", 2)[1]] = true
	}

	for path := range paths {
		mux.HandleFunc("OPTIONS "+path, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	}
}
