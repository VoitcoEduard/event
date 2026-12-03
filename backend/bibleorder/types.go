package bibleorder

import "github.com/user/go-expo-sample/backend/biblepack"

// BookView is the client-facing representation of a placed or drawn Bible book.
type BookView = biblepack.OrderedBook

// CanonicalNeighbors identifies the true adjacent books in the canonical sequence.
type CanonicalNeighbors struct {
	Prev *BookView `json:"prev"`
	Next *BookView `json:"next"`
}

// MetaResponse describes available scopes, order variants, and book counts.
type MetaResponse struct {
	Lang         string                 `json:"lang"`
	OrderVariant string                 `json:"orderVariant"`
	TotalBooks   int                    `json:"totalBooks"`
	Scopes       map[string]int         `json:"scopes"`
	ScopeAnchors map[string][2]BookView `json:"scopeAnchors,omitempty"`
	Boards       []string               `json:"boards"`
}

// CreateSessionRequest starts a new Bible Books Order session.
type CreateSessionRequest struct {
	Lang         string `json:"lang"`
	Scope        string `json:"scope"`
	Timed        bool   `json:"timed"`
	TimerSeconds int    `json:"timerSeconds,omitempty"`
}

// CreateSessionResponse returns the initial anchors and first book to place.
type CreateSessionResponse struct {
	SessionID    string     `json:"sessionId"`
	SessionToken string     `json:"sessionToken"`
	Lang         string     `json:"lang"`
	Scope        string     `json:"scope"`
	OrderVariant string     `json:"orderVariant"`
	Timed        bool       `json:"timed"`
	TimerSeconds int        `json:"timerSeconds"`
	TotalToPlace int        `json:"totalToPlace"`
	PlacedCount  int        `json:"placedCount"`
	Placed       []BookView `json:"placed"`
	CurrentBook  *BookView  `json:"currentBook"`
	StepIndex    int        `json:"stepIndex"`
}

// AnswerRequest submits a placement slot for the active book.
type AnswerRequest struct {
	StepIndex int  `json:"stepIndex"`
	SlotIndex int  `json:"slotIndex"`
	TimedOut  bool `json:"timedOut,omitempty"`
}

// FinalSummary summarizes a completed or ended Bible Books Order run.
type FinalSummary struct {
	Status       string `json:"status"` // "won" | "wrong" | "timeout"
	TotalScore   int    `json:"totalScore"`
	PlacedCount  int    `json:"placedCount"`
	TotalToPlace int    `json:"totalToPlace"`
	Accuracy     int    `json:"accuracy"`
	Scope        string `json:"scope"`
	OrderVariant string `json:"orderVariant"`
}

// AnswerResponse returns the placement evaluation and next book or final summary.
type AnswerResponse struct {
	StepIndex          int                 `json:"stepIndex"`
	Status             string              `json:"status"` // "correct" | "won" | "wrong" | "timeout"
	IsCorrect          bool                `json:"isCorrect"`
	PointsAwarded      int                 `json:"pointsAwarded"`
	TotalScore         int                 `json:"totalScore"`
	PlacedCount        int                 `json:"placedCount"`
	TotalToPlace       int                 `json:"totalToPlace"`
	Placed             []BookView          `json:"placed"`
	InsertedBookID     string              `json:"insertedBookId,omitempty"`
	WrongSlotIndex     *int                `json:"wrongSlotIndex,omitempty"`
	CorrectSlotIndex   *int                `json:"correctSlotIndex,omitempty"`
	CanonicalNeighbors *CanonicalNeighbors `json:"canonicalNeighbors,omitempty"`
	NextBook           *BookView           `json:"nextBook,omitempty"`
	Finished           bool                `json:"finished"`
	FinalSummary       *FinalSummary       `json:"finalSummary,omitempty"`
}
