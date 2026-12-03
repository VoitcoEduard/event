package soloengine

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// ElapsedMs returns the non-negative elapsed milliseconds between startedAt and finishedAt,
// falling back to now when finishedAt is zero.
func ElapsedMs(startedAt, finishedAt, now time.Time) int64 {
	end := finishedAt
	if end.IsZero() {
		end = now
	}
	ms := end.Sub(startedAt).Milliseconds()
	if ms < 0 {
		return 0
	}
	return ms
}

// BuildClaim constructs a ClaimPayload from common session metrics, returning nil if the
// session is not finished or has no completed items/rounds.
func BuildClaim(
	finished bool,
	playedCount int,
	boardKey string,
	totalScore, correctCount int,
	startedAt, finishedAt, now time.Time,
	stats map[string]any,
) *ClaimPayload {
	if !finished || playedCount <= 0 {
		return nil
	}
	totalTimeMs := ElapsedMs(startedAt, finishedAt, now)
	if stats == nil {
		stats = make(map[string]any)
	}
	stats["totalTimeMs"] = totalTimeMs
	return &ClaimPayload{
		BoardKey:       boardKey,
		PrimaryValue:   int64(totalScore),
		SecondaryValue: int64(correctCount)*10_000_000_000 - totalTimeMs,
		Stats:          stats,
	}
}

// SessionAdapter implements the shared BuiltinGame session lifecycle, claim extraction,
// claim marking, and force-finish plumbing for a SessionStore[S].
type SessionAdapter[S any] struct {
	Store        *SessionStore[S]
	IsEvaluating func(state *S) bool
	ForceFinish  func(state *S, now time.Time) any
	BuildClaim   func(state *S, now time.Time) *ClaimPayload
}

// UseHint returns ErrUnsupported by default; games with hints should override this method.
func (a *SessionAdapter[S]) UseHint(_ context.Context, _, _ string, _ json.RawMessage) (any, error) {
	return nil, ErrUnsupported
}

// FinishSession force-finishes an active session unless an evaluation is currently in flight.
func (a *SessionAdapter[S]) FinishSession(_ context.Context, sessionID, token string) (any, *ClaimPayload, error) {
	managed, err := a.Store.Get(sessionID, token)
	if err != nil {
		return nil, nil, err
	}
	managed.Lock()
	defer managed.Unlock()
	if a.IsEvaluating != nil && a.IsEvaluating(managed.State) {
		return nil, nil, fmt.Errorf("%w: evaluation in progress", ErrConflict)
	}
	now := a.Store.Now()
	var resp any
	if a.ForceFinish != nil {
		resp = a.ForceFinish(managed.State, now)
	}
	if resp == nil {
		resp = map[string]any{"finished": true}
	}
	return resp, a.BuildClaim(managed.State, now), nil
}

// ExtractClaim returns the server-verified ClaimPayload for a finished session.
func (a *SessionAdapter[S]) ExtractClaim(sessionID, token string) (*ClaimPayload, error) {
	managed, err := a.Store.Get(sessionID, token)
	if err != nil {
		return nil, err
	}
	managed.Lock()
	defer managed.Unlock()
	claim := a.BuildClaim(managed.State, a.Store.Now())
	if claim == nil {
		return nil, fmt.Errorf("%w: session is not finished", ErrConflict)
	}
	return claim, nil
}

// MarkClaimed atomically marks the session as claimed, returning false if already claimed or not found.
func (a *SessionAdapter[S]) MarkClaimed(sessionID, token string) bool {
	managed, err := a.Store.Get(sessionID, token)
	if err != nil {
		return false
	}
	managed.Lock()
	defer managed.Unlock()
	return managed.MarkClaimed()
}

// UnmarkClaimed rolls back the claimed flag on transient persistence failure.
func (a *SessionAdapter[S]) UnmarkClaimed(sessionID, token string) {
	managed, err := a.Store.Get(sessionID, token)
	if err != nil {
		return
	}
	managed.Lock()
	defer managed.Unlock()
	managed.UnmarkClaimed()
}

// HandleCreateSession unmarshals an optional JSON request body and invokes create.
func HandleCreateSession[Req any](
	rawReq json.RawMessage,
	create func(Req) (sessionID, token string, resp any, err error),
) (string, string, any, error) {
	var req Req
	if len(rawReq) > 0 {
		if err := json.Unmarshal(rawReq, &req); err != nil {
			return "", "", nil, fmt.Errorf("%w: invalid request body", ErrInvalidInput)
		}
	}
	return create(req)
}

// HandleUseHint unmarshals a JSON hint request body and invokes useHint.
func HandleUseHint[Req any](
	rawReq json.RawMessage,
	useHint func(Req) (any, error),
) (any, error) {
	var req Req
	if err := json.Unmarshal(rawReq, &req); err != nil {
		return nil, fmt.Errorf("%w: invalid request body", ErrInvalidInput)
	}
	return useHint(req)
}

// SubmitAnswer decodes rawReq into Req, invokes submit, and extracts the ClaimPayload when finished.
func SubmitAnswer[S any, Req any](
	a *SessionAdapter[S],
	sessionID, token string,
	rawReq json.RawMessage,
	submit func(Req) (resp any, finished bool, err error),
) (any, *ClaimPayload, error) {
	var req Req
	if err := json.Unmarshal(rawReq, &req); err != nil {
		return nil, nil, fmt.Errorf("%w: invalid request body", ErrInvalidInput)
	}
	resp, finished, err := submit(req)
	if err != nil {
		return nil, nil, err
	}
	if !finished {
		return resp, nil, nil
	}
	claim, _ := a.ExtractClaim(sessionID, token)
	return resp, claim, nil
}
