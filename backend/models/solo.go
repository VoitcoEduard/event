package models

import "time"

const (
	SoloGameKindTemplate = "template"
	SoloGameKindBuiltin  = "builtin"

	SoloRunStatusInProgress = "in_progress"
	SoloRunStatusCompleted  = "completed"
	SoloRunStatusAbandoned  = "abandoned"
)

type TemplateSoloConfig struct {
	Enabled            bool   `json:"enabled"`
	Slug               string `json:"slug,omitempty"`
	Title              string `json:"title,omitempty"`
	Description        string `json:"description,omitempty"`
	LeaderboardEnabled *bool  `json:"leaderboardEnabled,omitempty"`
	UseQuestionTimers  *bool  `json:"useQuestionTimers,omitempty"`
	ShuffleQuestions   bool   `json:"shuffleQuestions,omitempty"`
	ShowCorrectAnswer  *bool  `json:"showCorrectAnswer,omitempty"`
	SortOrder          *int   `json:"sortOrder,omitempty"`
}

func (c *TemplateSoloConfig) EffectiveLeaderboardEnabled() bool {
	if c == nil || c.LeaderboardEnabled == nil {
		return true
	}
	return *c.LeaderboardEnabled
}

func (c *TemplateSoloConfig) EffectiveUseQuestionTimers() bool {
	if c == nil || c.UseQuestionTimers == nil {
		return true
	}
	return *c.UseQuestionTimers
}

func (c *TemplateSoloConfig) EffectiveShowCorrectAnswer() bool {
	if c == nil || c.ShowCorrectAnswer == nil {
		return true
	}
	return *c.ShowCorrectAnswer
}

func (c *TemplateSoloConfig) EffectiveSortOrder() int {
	if c == nil || c.SortOrder == nil {
		return 100
	}
	return *c.SortOrder
}

type SoloPlayer struct {
	ID             string    `json:"id"`
	DisplayName    string    `json:"displayName"`
	NormalizedName string    `json:"-"`
	PlayerToken    string    `json:"playerToken,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type SoloGame struct {
	ID                 string         `json:"id"`
	Slug               string         `json:"slug"`
	Kind               string         `json:"kind"`
	GameType           string         `json:"gameType"`
	TemplateID         *string        `json:"templateId,omitempty"`
	Title              string         `json:"title"`
	Description        string         `json:"description"`
	IsPublished        bool           `json:"isPublished"`
	LeaderboardEnabled bool           `json:"leaderboardEnabled"`
	RankingMetric      string         `json:"rankingMetric"`
	RankingDirection   string         `json:"rankingDirection"`
	SortOrder          int            `json:"sortOrder"`
	Config             map[string]any `json:"config"`
	QuestionCount      int            `json:"questionCount,omitempty"`
	CreatedAt          time.Time      `json:"createdAt"`
	UpdatedAt          time.Time      `json:"updatedAt"`
}

type SoloRunAnswerRecord struct {
	QuestionIndex int           `json:"questionIndex"`
	QuestionID    string        `json:"questionId"`
	Correct       bool          `json:"correct"`
	PointsEarned  int           `json:"pointsEarned"`
	TimeMs        int64         `json:"timeMs"`
	AnswerIndices []int         `json:"answerIndices,omitempty"`
	AnswerValue   *float64      `json:"answerValue,omitempty"`
	Guesses       []PlayerGuess `json:"guesses,omitempty"`
}

type SoloRunSnapshot struct {
	Questions         []QuizQuestion        `json:"questions"`
	Aspects           map[int]float64       `json:"aspects,omitempty"`
	CurrentIndex      int                   `json:"currentIndex"`
	Streak            int                   `json:"streak"`
	Score             int                   `json:"score"`
	CorrectCount      int                   `json:"correctCount"`
	TotalTimeMs       int64                 `json:"totalTimeMs"`
	QuestionStartedAt int64                 `json:"questionStartedAt"`
	Answers           []SoloRunAnswerRecord `json:"answers"`
}

type SoloRun struct {
	ID             string          `json:"id"`
	GameID         string          `json:"gameId"`
	PlayerID       string          `json:"playerId"`
	BoardKey       string          `json:"boardKey,omitempty"`
	RunToken       string          `json:"runToken,omitempty"`
	Status         string          `json:"status"`
	Seed           int64           `json:"seed"`
	Snapshot       SoloRunSnapshot `json:"snapshot"`
	PrimaryValue   int64           `json:"primaryValue"`
	SecondaryValue int64           `json:"secondaryValue"`
	Stats          map[string]any  `json:"stats"`
	StartedAt      time.Time       `json:"startedAt"`
	FinishedAt     *time.Time      `json:"finishedAt,omitempty"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

type SoloLeaderboardEntry struct {
	Rank           int64          `json:"rank"`
	GameID         string         `json:"gameId"`
	BoardKey       string         `json:"boardKey,omitempty"`
	PlayerID       string         `json:"playerId"`
	BestRunID      string         `json:"bestRunId"`
	DisplayName    string         `json:"displayName"`
	PrimaryValue   int64          `json:"primaryValue"`
	SecondaryValue int64          `json:"secondaryValue"`
	Stats          map[string]any `json:"stats"`
	AchievedAt     time.Time      `json:"achievedAt"`
}

type CreateSoloPlayerRequest struct {
	DisplayName string `json:"displayName"`
}

type UpdateSoloPlayerRequest struct {
	DisplayName string `json:"displayName"`
}

type SoloLeaderboardResponse struct {
	BoardKey    string                 `json:"boardKey"`
	Boards      []string               `json:"boards,omitempty"`
	Entries     []SoloLeaderboardEntry `json:"entries"`
	CallerEntry *SoloLeaderboardEntry  `json:"callerEntry,omitempty"`
	Total       int64                  `json:"total"`
	Limit       int                    `json:"limit"`
	Offset      int                    `json:"offset"`
}

type ClaimSoloBuiltinResponse struct {
	IsNewBest      bool                   `json:"isNewBest"`
	Rank           *int64                 `json:"rank,omitempty"`
	BoardKey       string                 `json:"boardKey"`
	LeaderboardTop []SoloLeaderboardEntry `json:"leaderboardTop,omitempty"`
}

type SoloRunSummary struct {
	Score           int     `json:"score"`
	CorrectCount    int     `json:"correctCount"`
	TotalQuestions  int     `json:"totalQuestions"`
	TotalTimeMs     int64   `json:"totalTimeMs"`
	AccuracyPercent float64 `json:"accuracyPercent"`
}

type StartSoloRunResponse struct {
	RunID             string         `json:"runId"`
	RunToken          string         `json:"runToken"`
	Game              SoloGame       `json:"game"`
	TotalQuestions    int            `json:"totalQuestions"`
	CurrentIndex      int            `json:"currentIndex"`
	Score             int            `json:"score"`
	Streak            int            `json:"streak"`
	QuestionStartedAt int64          `json:"questionStartedAt"`
	ServerNowMs       int64          `json:"serverNowMs,omitempty"`
	CurrentQuestion   map[string]any `json:"currentQuestion"`
}

type GetSoloRunResponse struct {
	RunID             string          `json:"runId"`
	Status            string          `json:"status"`
	Game              SoloGame        `json:"game"`
	TotalQuestions    int             `json:"totalQuestions"`
	CurrentIndex      int             `json:"currentIndex"`
	Score             int             `json:"score"`
	Streak            int             `json:"streak"`
	CorrectCount      int             `json:"correctCount"`
	TotalTimeMs       int64           `json:"totalTimeMs"`
	QuestionStartedAt int64           `json:"questionStartedAt,omitempty"`
	ServerNowMs       int64           `json:"serverNowMs,omitempty"`
	CurrentQuestion   map[string]any  `json:"currentQuestion,omitempty"`
	Summary           *SoloRunSummary `json:"summary,omitempty"`
}

type SubmitSoloAnswerRequest struct {
	QuestionIndex int              `json:"questionIndex"`
	TimedOut      bool             `json:"timedOut,omitempty"`
	AnswerIndex   *int             `json:"answerIndex,omitempty"`
	AnswerIndices []int            `json:"answerIndices,omitempty"`
	AnswerValue   *float64         `json:"answerValue,omitempty"`
	Guesses       []map[string]any `json:"guesses,omitempty"`
}

type SubmitSoloAnswerResponse struct {
	Correct           bool                   `json:"correct"`
	PointsEarned      int                    `json:"pointsEarned"`
	TotalScore        int                    `json:"totalScore"`
	Streak            int                    `json:"streak"`
	CorrectAnswer     any                    `json:"correctAnswer,omitempty"`
	Finished          bool                   `json:"finished"`
	CurrentIndex      int                    `json:"currentIndex"`
	NextQuestion      map[string]any         `json:"nextQuestion,omitempty"`
	QuestionStartedAt int64                  `json:"questionStartedAt,omitempty"`
	ServerNowMs       int64                  `json:"serverNowMs,omitempty"`
	Summary           *SoloRunSummary        `json:"summary,omitempty"`
	IsNewBest         bool                   `json:"isNewBest,omitempty"`
	Rank              *int64                 `json:"rank,omitempty"`
	LeaderboardTop    []SoloLeaderboardEntry `json:"leaderboardTop,omitempty"`
}

type AdvanceSoloRunResponse struct {
	CurrentIndex      int   `json:"currentIndex"`
	QuestionStartedAt int64 `json:"questionStartedAt"`
	ServerNowMs       int64 `json:"serverNowMs"`
}

type FinishSoloRunResponse struct {
	RunID          string                 `json:"runId"`
	Status         string                 `json:"status"`
	Summary        SoloRunSummary         `json:"summary"`
	IsNewBest      bool                   `json:"isNewBest,omitempty"`
	Rank           *int64                 `json:"rank,omitempty"`
	LeaderboardTop []SoloLeaderboardEntry `json:"leaderboardTop,omitempty"`
}

type UpdateSoloGameAdminRequest struct {
	Title              *string        `json:"title,omitempty"`
	Description        *string        `json:"description,omitempty"`
	IsPublished        *bool          `json:"isPublished,omitempty"`
	LeaderboardEnabled *bool          `json:"leaderboardEnabled,omitempty"`
	SortOrder          *int           `json:"sortOrder,omitempty"`
	Config             map[string]any `json:"config,omitempty"`
}
