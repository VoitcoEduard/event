package truename

// ItemPack represents a language-specific collection of Bible True Name items.
type ItemPack struct {
	Lang        string `json:"lang"`
	Translation string `json:"translation"`
	Items       []Item `json:"items"`
}

// Item represents a single Biblical or fake name entry.
type Item struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	IsTrue     bool     `json:"isTrue"`
	Difficulty string   `json:"difficulty"`
	Category   string   `json:"category"`
	Summary    string   `json:"summary"`
	Refs       []string `json:"refs"`
}

// TopicCounts describes item counts per difficulty for a single topic section.
type TopicCounts struct {
	TotalItems int            `json:"totalItems"`
	Counts     map[string]int `json:"counts"`
}

// MetaResponse describes available item counts, topics, and modes for a language.
type MetaResponse struct {
	Lang        string                 `json:"lang"`
	Translation string                 `json:"translation"`
	Topic       string                 `json:"topic"`
	TotalItems  int                    `json:"totalItems"`
	Counts      map[string]int         `json:"counts"`
	Topics      []string               `json:"topics"`
	TopicCounts map[string]TopicCounts `json:"topicCounts"`
	Modes       []string               `json:"modes"`
}

// CreateSessionRequest starts a new solo True Name session.
type CreateSessionRequest struct {
	Lang       string `json:"lang"`
	Topic      string `json:"topic,omitempty"`
	Mode       string `json:"mode"`
	RoundCount int    `json:"roundCount,omitempty"`
}

// RoundView is the client-safe view of the active round (never leaks isTrue, summary, or refs).
type RoundView struct {
	RoundIndex  int    `json:"roundIndex"`
	TotalRounds int    `json:"totalRounds"`
	Name        string `json:"name"`
	Difficulty  string `json:"difficulty"`
	Category    string `json:"category"`
}

// CreateSessionResponse is returned when a new session is created.
type CreateSessionResponse struct {
	SessionID    string     `json:"sessionId"`
	SessionToken string     `json:"sessionToken"`
	Lang         string     `json:"lang"`
	Translation  string     `json:"translation"`
	Topic        string     `json:"topic"`
	Mode         string     `json:"mode"`
	TotalRounds  int        `json:"totalRounds"`
	Round        *RoundView `json:"round"`
}

// AnswerRequest submits the player's true/false guess for a round.
type AnswerRequest struct {
	RoundIndex int   `json:"roundIndex"`
	Guess      *bool `json:"guess"`
}

// HistoryEntry records one completed round for the end-of-game review.
type HistoryEntry struct {
	Name       string   `json:"name"`
	IsTrue     bool     `json:"isTrue"`
	Guess      bool     `json:"guess"`
	IsCorrect  bool     `json:"isCorrect"`
	Summary    string   `json:"summary"`
	Refs       []string `json:"refs"`
	Difficulty string   `json:"difficulty"`
}

// FinalSummary summarizes a completed True Name game session.
type FinalSummary struct {
	TotalScore     int            `json:"totalScore"`
	CorrectCount   int            `json:"correctCount"`
	IncorrectCount int            `json:"incorrectCount"`
	TotalRounds    int            `json:"totalRounds"`
	Accuracy       int            `json:"accuracy"`
	MaxStreak      int            `json:"maxStreak"`
	History        []HistoryEntry `json:"history"`
}

// AnswerResponse returns the evaluation, score update, and next round or final summary.
type AnswerResponse struct {
	RoundIndex    int           `json:"roundIndex"`
	Guess         bool          `json:"guess"`
	IsTrue        bool          `json:"isTrue"`
	IsCorrect     bool          `json:"isCorrect"`
	PointsAwarded int           `json:"pointsAwarded"`
	StreakBonus   int           `json:"streakBonus"`
	TotalScore    int           `json:"totalScore"`
	Streak        int           `json:"streak"`
	MaxStreak     int           `json:"maxStreak"`
	Name          string        `json:"name"`
	Summary       string        `json:"summary"`
	Refs          []string      `json:"refs"`
	Finished      bool          `json:"finished"`
	NextRound     *RoundView    `json:"nextRound"`
	FinalSummary  *FinalSummary `json:"finalSummary"`
}
