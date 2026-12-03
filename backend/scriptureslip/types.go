package scriptureslip

// PuzzlePack represents a language-specific precomputed Scripture Slip pack.
type PuzzlePack struct {
	Lang        string   `json:"lang"`
	Translation string   `json:"translation"`
	Version     int      `json:"version"`
	Puzzles     []Puzzle `json:"puzzles"`
}

// Puzzle represents a single authentic or one-word-swapped verse puzzle.
type Puzzle struct {
	ID           string  `json:"id"`
	BookID       string  `json:"bookId"`
	Book         string  `json:"book"`
	Chapter      int     `json:"chapter"`
	Verse        int     `json:"verse"`
	IsModified   bool    `json:"isModified"`
	DisplayText  string  `json:"displayText"`
	OriginalText string  `json:"originalText"`
	OriginalWord string  `json:"originalWord,omitempty"`
	FlawedWord   string  `json:"flawedWord,omitempty"`
	FlawedStart  int     `json:"flawedStart,omitempty"`
	FlawedEnd    int     `json:"flawedEnd,omitempty"`
	Similarity   float64 `json:"similarity,omitempty"`
	Difficulty   string  `json:"difficulty,omitempty"`
}

// WordToken represents a clickable word token with Unicode rune offsets.
type WordToken struct {
	Index int    `json:"index"`
	Text  string `json:"text"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

// RenderPart represents an alternating text or clickable word segment for the frontend.
type RenderPart struct {
	Type  string `json:"type"` // "text" | "word"
	Value string `json:"value"`
	Index *int   `json:"index,omitempty"`
	Text  string `json:"text,omitempty"`
	Start *int   `json:"start,omitempty"`
	End   int    `json:"end,omitempty"`
}

// MetaResponse describes available puzzle counts and modes for a language.
type MetaResponse struct {
	Lang         string         `json:"lang"`
	Translation  string         `json:"translation"`
	TotalPuzzles int            `json:"totalPuzzles"`
	Counts       map[string]int `json:"counts"`
	Modes        []string       `json:"modes"`
	Difficulties []string       `json:"difficulties"`
}

// CreateSessionRequest starts a new Scripture Slip session.
type CreateSessionRequest struct {
	Lang       string `json:"lang"`
	Mode       string `json:"mode"`
	Difficulty string `json:"difficulty,omitempty"`
	RoundCount int    `json:"roundCount,omitempty"`
}

// RoundView is the client-safe view of an active Scripture Slip round.
type RoundView struct {
	RoundIndex  int          `json:"roundIndex"`
	TotalRounds int          `json:"totalRounds"` // 0 in endless mode
	PuzzleID    string       `json:"puzzleId"`
	Book        string       `json:"book"`
	Chapter     int          `json:"chapter"`
	Verse       int          `json:"verse"`
	Reference   string       `json:"reference"`
	Translation string       `json:"translation"`
	Difficulty  string       `json:"difficulty,omitempty"`
	DisplayText string       `json:"displayText"`
	Words       []WordToken  `json:"words"`
	Parts       []RenderPart `json:"parts"`
}

// CreateSessionResponse is returned when a new session is created.
type CreateSessionResponse struct {
	SessionID    string     `json:"sessionId"`
	SessionToken string     `json:"sessionToken"`
	Lang         string     `json:"lang"`
	Translation  string     `json:"translation"`
	Mode         string     `json:"mode"`
	Difficulty   string     `json:"difficulty"`
	Lives        int        `json:"lives"`
	MaxLives     int        `json:"maxLives"`
	TotalRounds  int        `json:"totalRounds"`
	Round        *RoundView `json:"round"`
}

// AnswerRequest submits the player's action ("authentic", "word", or "giveup").
type AnswerRequest struct {
	RoundIndex int    `json:"roundIndex"`
	Choice     string `json:"choice"`
	WordIndex  *int   `json:"wordIndex,omitempty"`
}

// HighlightSpan marks the flawed word rune offsets for post-round reveal.
type HighlightSpan struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// HistoryEntry records one completed round in the final summary.
type HistoryEntry struct {
	Reference    string `json:"reference"`
	Result       string `json:"result"`
	Correct      bool   `json:"correct"`
	Points       int    `json:"points"`
	OriginalText string `json:"originalText"`
	DisplayText  string `json:"displayText"`
	OriginalWord string `json:"originalWord,omitempty"`
	FlawedWord   string `json:"flawedWord,omitempty"`
}

// FinalSummary summarizes a completed Scripture Slip session.
type FinalSummary struct {
	TotalScore   int            `json:"totalScore"`
	RoundsPlayed int            `json:"roundsPlayed"`
	CorrectCount int            `json:"correctCount"`
	WrongCount   int            `json:"wrongCount"`
	FlawsFound   int            `json:"flawsFound"`
	Accuracy     int            `json:"accuracy"`
	MaxStreak    int            `json:"maxStreak"`
	Mode         string         `json:"mode"`
	Difficulty   string         `json:"difficulty"`
	Lang         string         `json:"lang"`
	History      []HistoryEntry `json:"history"`
}

// AnswerResponse returns the evaluation, reveal, updated HUD state, and next round or summary.
type AnswerResponse struct {
	RoundIndex    int            `json:"roundIndex"`
	Result        string         `json:"result"`
	Correct       bool           `json:"correct"`
	GaveUp        bool           `json:"gaveUp"`
	PointsAwarded int            `json:"pointsAwarded"`
	TotalScore    int            `json:"totalScore"`
	Streak        int            `json:"streak"`
	MaxStreak     int            `json:"maxStreak"`
	Multiplier    float64        `json:"multiplier"`
	Lives         int            `json:"lives"`
	RoundsPlayed  int            `json:"roundsPlayed"`
	CorrectCount  int            `json:"correctCount"`
	FlawsFound    int            `json:"flawsFound"`
	OriginalText  string         `json:"originalText"`
	DisplayText   string         `json:"displayText"`
	OriginalWord  string         `json:"originalWord,omitempty"`
	FlawedWord    string         `json:"flawedWord,omitempty"`
	TappedWord    string         `json:"tappedWord,omitempty"`
	Highlight     *HighlightSpan `json:"highlight,omitempty"`
	Finished      bool           `json:"finished"`
	NextRound     *RoundView     `json:"nextRound,omitempty"`
	FinalSummary  *FinalSummary  `json:"finalSummary,omitempty"`
}
