package oddoneout

// PuzzlePack represents a language-specific collection of Bible Odd One Out puzzles.
type PuzzlePack struct {
	Lang        string   `json:"lang"`
	Translation string   `json:"translation"`
	Puzzles     []Puzzle `json:"puzzles"`
}

// ValidSolution represents one valid biblical pattern and odd-one-out choice for open_reason puzzles.
type ValidSolution struct {
	OddIndex    int      `json:"oddIndex"`
	CommonTrait string   `json:"commonTrait"`
	Explanation string   `json:"explanation"`
	Refs        []string `json:"refs"`
	Keywords    []string `json:"keywords"`
}

// Puzzle represents a single 3-item Bible Odd One Out puzzle.
type Puzzle struct {
	ID                  string          `json:"id"`
	Difficulty          string          `json:"difficulty"`
	Mode                string          `json:"mode"`
	Category            string          `json:"category"`
	Items               [3]string       `json:"items"`
	OddIndex            int             `json:"oddIndex"`
	Hint                string          `json:"hint"`
	CommonTrait         string          `json:"commonTrait"`
	Explanation         string          `json:"explanation"`
	Refs                []string        `json:"refs"`
	ValidSolutions      []ValidSolution `json:"validSolutions,omitempty"`
	FallbackDistractors []string        `json:"fallbackDistractors,omitempty"`
}

// MetaResponse describes available puzzle counts, modes, and AI judge status for a language.
type MetaResponse struct {
	Lang           string         `json:"lang"`
	Translation    string         `json:"translation"`
	AIJudgeEnabled bool           `json:"aiJudgeEnabled"`
	Counts         map[string]int `json:"counts"`
	Modes          []string       `json:"modes"`
}

// CreateSessionRequest starts a new solo Bible Odd One Out session.
type CreateSessionRequest struct {
	Lang       string `json:"lang"`
	Mode       string `json:"mode"`
	RoundCount int    `json:"roundCount,omitempty"`
}

// FallbackReasonOption is a shuffled candidate reason for open_reason rounds when AI judge is disabled.
type FallbackReasonOption struct {
	Index int    `json:"index"`
	Text  string `json:"text"`
}

// RoundView is the client-safe view of the active round.
type RoundView struct {
	RoundIndex      int                    `json:"roundIndex"`
	TotalRounds     int                    `json:"totalRounds"`
	PuzzleID        string                 `json:"puzzleId"`
	Difficulty      string                 `json:"difficulty"`
	Category        string                 `json:"category"`
	Mode            string                 `json:"mode"`
	Items           [3]string              `json:"items"`
	HasHint         bool                   `json:"hasHint"`
	FallbackReasons []FallbackReasonOption `json:"fallbackReasons,omitempty"`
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

// HintResponse returns the hint and updated points multiplier for the round.
type HintResponse struct {
	RoundIndex       int     `json:"roundIndex"`
	Hint             string  `json:"hint"`
	PointsMultiplier float64 `json:"pointsMultiplier"`
}

// AnswerRequest submits the player's pick and optional reasoning for a round.
type AnswerRequest struct {
	RoundIndex          int    `json:"roundIndex"`
	SelectedIndex       int    `json:"selectedIndex"`
	TimedOut            bool   `json:"timedOut,omitempty"`
	ReasonText          string `json:"reasonText"`
	SelectedReasonIndex *int   `json:"selectedReasonIndex,omitempty"`
}

// SolutionReveal reveals a valid solution with oddIndex mapped to displayed item order.
type SolutionReveal struct {
	OddIndex    int      `json:"oddIndex"`
	OddItem     string   `json:"oddItem"`
	CommonTrait string   `json:"commonTrait"`
	Explanation string   `json:"explanation"`
	Refs        []string `json:"refs"`
}

// SessionSummary summarizes a completed game session.
type SessionSummary struct {
	TotalRounds    int    `json:"totalRounds"`
	CorrectCount   int    `json:"correctCount"`
	PartialCount   int    `json:"partialCount"`
	IncorrectCount int    `json:"incorrectCount"`
	TotalScore     int    `json:"totalScore"`
	MaxStreak      int    `json:"maxStreak"`
	HintsUsed      int    `json:"hintsUsed"`
	Mode           string `json:"mode"`
	Lang           string `json:"lang"`
}

// AnswerResponse returns the evaluation, score update, and next round or final summary.
type AnswerResponse struct {
	RoundIndex      int              `json:"roundIndex"`
	Verdict         string           `json:"verdict"`
	PointsAwarded   int              `json:"pointsAwarded"`
	TotalScore      int              `json:"totalScore"`
	Streak          int              `json:"streak"`
	ChosenIndex     int              `json:"chosenIndex"`
	ChosenItem      string           `json:"chosenItem"`
	MatchedSolution *SolutionReveal  `json:"matchedSolution,omitempty"`
	AllSolutions    []SolutionReveal `json:"allSolutions"`
	Feedback        string           `json:"feedback"`
	RejectCode      string           `json:"rejectCode,omitempty"`
	IsNovelPattern  bool             `json:"isNovelPattern"`
	JudgeTier       string           `json:"judgeTier"`
	NextRound       *RoundView       `json:"nextRound,omitempty"`
	Finished        bool             `json:"finished"`
	Summary         *SessionSummary  `json:"summary,omitempty"`
}
