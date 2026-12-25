package continueverse

// VersePack represents a language-specific collection of "Continue the Verse" items.
type VersePack struct {
	Lang        string      `json:"lang"`
	Translation string      `json:"translation"`
	Items       []VerseItem `json:"items"`
}

// VerseItem represents a single Bible verse completion challenge.
type VerseItem struct {
	ID              string   `json:"id"`
	Difficulty      string   `json:"difficulty"`
	Category        string   `json:"category"`
	Ref             string   `json:"ref"`
	Prompt          string   `json:"prompt"`
	Missing         string   `json:"missing"`
	Suffix          string   `json:"suffix"`
	Distractors     []string `json:"distractors"`
	AcceptedAnswers []string `json:"acceptedAnswers"`
	Keywords        []string `json:"keywords"`
	Hint            string   `json:"hint"`
	Context         string   `json:"context"`
}

// MetaResponse describes available verse counts, modes, and AI judge status for a language.
type MetaResponse struct {
	Lang           string         `json:"lang"`
	Translation    string         `json:"translation"`
	AIJudgeEnabled bool           `json:"aiJudgeEnabled"`
	TotalItems     int            `json:"totalItems"`
	Counts         map[string]int `json:"counts"`
	Modes          []string       `json:"modes"`
}

// CreateSessionRequest starts a new solo Continue the Verse session.
type CreateSessionRequest struct {
	Lang       string `json:"lang"`
	Mode       string `json:"mode"`
	RoundCount int    `json:"roundCount,omitempty"`
}

// OptionView represents one shuffled multiple-choice option for easy/medium rounds.
type OptionView struct {
	Index int    `json:"index"`
	Text  string `json:"text"`
}

// RoundView is the client-safe view of the active round.
// It never exposes missing, acceptedAnswers, context, or the correct option index.
type RoundView struct {
	RoundIndex  int          `json:"roundIndex"`
	TotalRounds int          `json:"totalRounds"`
	Difficulty  string       `json:"difficulty"`
	Category    string       `json:"category"`
	InputMode   string       `json:"inputMode"`
	Prompt      string       `json:"prompt"`
	Suffix      string       `json:"suffix"`
	Ref         string       `json:"ref"`
	HasHint     bool         `json:"hasHint"`
	WordCount   int          `json:"wordCount"`
	Options     []OptionView `json:"options,omitempty"`
}

// CreateSessionResponse is returned when a new session is created.
type CreateSessionResponse struct {
	SessionID      string     `json:"sessionId"`
	SessionToken   string     `json:"sessionToken"`
	Lang           string     `json:"lang"`
	Translation    string     `json:"translation"`
	Mode           string     `json:"mode"`
	TotalRounds    int        `json:"totalRounds"`
	AIJudgeEnabled bool       `json:"aiJudgeEnabled"`
	Round          *RoundView `json:"round"`
}

// HintRequest requests a hint for the specified round.
type HintRequest struct {
	RoundIndex int `json:"roundIndex"`
}

// HintResponse returns the hint, scripture reference, optional masked text, and points multiplier.
type HintResponse struct {
	RoundIndex       int     `json:"roundIndex"`
	Ref              string  `json:"ref"`
	Hint             string  `json:"hint"`
	MaskedText       string  `json:"maskedText"`
	PointsMultiplier float64 `json:"pointsMultiplier"`
}

// AnswerRequest submits the player's multiple-choice selection or typed verse continuation.
type AnswerRequest struct {
	RoundIndex    int    `json:"roundIndex"`
	SelectedIndex *int   `json:"selectedIndex,omitempty"`
	TypedText     string `json:"typedText,omitempty"`
}

// WordDiff shows per-word alignment between the expected verse and player's typed answer.
type WordDiff struct {
	Word   string `json:"word"`
	Status string `json:"status"` // "matched" | "close" | "missed"
}

// HistoryEntry records one completed round in the final summary.
type HistoryEntry struct {
	Prompt        string `json:"prompt"`
	Missing       string `json:"missing"`
	Suffix        string `json:"suffix"`
	Ref           string `json:"ref"`
	Difficulty    string `json:"difficulty"`
	InputMode     string `json:"inputMode"`
	Verdict       string `json:"verdict"`
	UserAnswer    string `json:"userAnswer"`
	PointsAwarded int    `json:"pointsAwarded"`
	Context       string `json:"context"`
}

// FinalSummary summarizes the completed session.
type FinalSummary struct {
	TotalScore     int            `json:"totalScore"`
	CorrectCount   int            `json:"correctCount"`
	PartialCount   int            `json:"partialCount"`
	IncorrectCount int            `json:"incorrectCount"`
	TotalRounds    int            `json:"totalRounds"`
	Accuracy       int            `json:"accuracy"`
	MaxStreak      int            `json:"maxStreak"`
	HintsUsed      int            `json:"hintsUsed"`
	Mode           string         `json:"mode"`
	Lang           string         `json:"lang"`
	History        []HistoryEntry `json:"history"`
}

// AnswerResponse returns the evaluation, reveal details, and next round or final summary.
type AnswerResponse struct {
	RoundIndex    int           `json:"roundIndex"`
	InputMode     string        `json:"inputMode"`
	Verdict       string        `json:"verdict"`
	PointsAwarded int           `json:"pointsAwarded"`
	StreakBonus   int           `json:"streakBonus"`
	TotalScore    int           `json:"totalScore"`
	Streak        int           `json:"streak"`
	MaxStreak     int           `json:"maxStreak"`
	SelectedIndex *int          `json:"selectedIndex,omitempty"`
	CorrectIndex  *int          `json:"correctIndex,omitempty"`
	TypedText     string        `json:"typedText,omitempty"`
	Similarity    float64       `json:"similarity"`
	JudgeTier     string        `json:"judgeTier"`
	Feedback      string        `json:"feedback"`
	WordDiff      []WordDiff    `json:"wordDiff,omitempty"`
	Prompt        string        `json:"prompt"`
	Missing       string        `json:"missing"`
	Suffix        string        `json:"suffix"`
	Ref           string        `json:"ref"`
	Context       string        `json:"context"`
	Finished      bool          `json:"finished"`
	NextRound     *RoundView    `json:"nextRound,omitempty"`
	FinalSummary  *FinalSummary `json:"finalSummary,omitempty"`
}
