package oddoneout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	mathrand "math/rand"
	"sync"
	"time"

	"github.com/user/go-expo-sample/backend/mljudge"
	"github.com/user/go-expo-sample/backend/soloengine"
)

var (
	// ErrInvalidInput indicates malformed or out-of-order client input (HTTP 400).
	ErrInvalidInput = soloengine.ErrInvalidInput
	// ErrUnauthorized indicates missing or invalid session token (HTTP 401).
	ErrUnauthorized = soloengine.ErrUnauthorized
	// ErrNotFound indicates unknown or expired session ID (HTTP 404).
	ErrNotFound = soloengine.ErrNotFound
	// ErrConflict indicates duplicate/already-answered round or finished session (HTTP 409).
	ErrConflict = soloengine.ErrConflict
)

const (
	hintMultiplier = 0.5
	novelBonus     = 100
)

var basePointsByDifficulty = map[string]int{
	"easy":        100,
	"medium":      150,
	"hard":        225,
	"very_subtle": 350,
	"expert":      400,
}

type roundState struct {
	puzzle          Puzzle
	perm            [3]int // displayedIndex -> originalIndex
	invPerm         [3]int // originalIndex -> displayedIndex
	hintUsed        bool
	answered        bool
	evaluating      bool
	fallbackOptions []fallbackOptionInternal
}

type sessionState struct {
	id             string
	lang           string
	translation    string
	mode           string
	rounds         []roundState
	currentRound   int
	totalScore     int
	streak         int
	maxStreak      int
	correctCount   int
	partialCount   int
	incorrectCount int
	hintsUsed      int
	aiEnabled      bool
	finished       bool
	startedAt      time.Time
	finishedAt     time.Time
}

// Service manages Bible Odd One Out game sessions and evaluation.
type Service struct {
	bank  *Bank
	judge *HybridJudge
	store *soloengine.SessionStore[sessionState]
	mu    sync.Mutex
	rng   *mathrand.Rand
}

// NewServiceFromEnv loads the embedded puzzle bank and configures the ML judge from environment variables.
func NewServiceFromEnv() (*Service, error) {
	return NewServiceWithML(mljudge.NewProviderFromEnv(), mljudge.NewTieredCache(nil))
}

// NewServiceWithML loads the embedded puzzle bank and configures the shared ML judge provider and cache.
func NewServiceWithML(provider mljudge.Provider, cache *mljudge.TieredCache) (*Service, error) {
	bank, err := LoadDefaultBank()
	if err != nil {
		return nil, err
	}
	judge := NewHybridJudgeWithCache(NewMLJudgeAdapter(provider), cache)
	return NewService(bank, judge), nil
}

// NewService constructs a Service with an explicit Bank and HybridJudge.
func NewService(bank *Bank, judge *HybridJudge) *Service {
	if judge == nil {
		judge = NewHybridJudge(nil)
	}
	return &Service{
		bank:  bank,
		judge: judge,
		store: soloengine.NewSessionStore[sessionState](soloengine.DefaultSessionTTL),
		rng:   mathrand.New(mathrand.NewSource(time.Now().UnixNano())),
	}
}

// AIJudgeEnabled reports whether the AI judge is active.
func (s *Service) AIJudgeEnabled() bool {
	return s != nil && s.judge != nil && s.judge.Enabled()
}

// Meta returns language metadata and puzzle counts.
func (s *Service) Meta(lang string) (MetaResponse, error) {
	if s == nil || s.bank == nil {
		return MetaResponse{}, fmt.Errorf("service unavailable")
	}
	return s.bank.Meta(lang, s.AIJudgeEnabled())
}

// CreateSession creates a new shuffled game session and returns the initial round.
func (s *Service) CreateSession(_ context.Context, req CreateSessionRequest) (*CreateSessionResponse, error) {
	if s == nil || s.bank == nil {
		return nil, fmt.Errorf("service unavailable")
	}

	s.mu.Lock()
	deck, err := s.bank.PickDeck(req.Lang, req.Mode, s.rng)
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	if req.RoundCount > 0 && req.RoundCount < len(deck) {
		deck = deck[:req.RoundCount]
	}
	if len(deck) == 0 {
		s.mu.Unlock()
		return nil, fmt.Errorf("%w: no puzzles available for %s/%s", ErrInvalidInput, req.Lang, req.Mode)
	}

	rounds := make([]roundState, len(deck))
	for i, p := range deck {
		rounds[i] = buildRoundState(p, s.rng)
	}
	s.mu.Unlock()

	now := s.store.Now()
	sess := &sessionState{
		lang:        req.Lang,
		translation: s.bank.Translation(req.Lang),
		mode:        req.Mode,
		rounds:      rounds,
		aiEnabled:   s.AIJudgeEnabled(),
		startedAt:   now,
	}

	sessionID, token, err := s.store.Create("ooo_", sess)
	if err != nil {
		return nil, err
	}
	sess.id = sessionID

	firstRound := sess.roundView(0)
	return &CreateSessionResponse{
		SessionID:      sessionID,
		SessionToken:   token,
		Lang:           sess.lang,
		Translation:    sess.translation,
		Mode:           sess.mode,
		TotalRounds:    len(sess.rounds),
		AIJudgeEnabled: s.AIJudgeEnabled(),
		Round:          &firstRound,
	}, nil
}

// UseHint reveals the hint for the active round and applies the 0.5x points multiplier.
func (s *Service) UseHint(sessionID, token string, roundIndex int) (*HintResponse, error) {
	return soloengine.WithSession(s.store, sessionID, token, func(sess *sessionState, _ time.Time) (*HintResponse, error) {

		if sess.finished || roundIndex < sess.currentRound {
			return nil, fmt.Errorf("%w: round already completed", ErrConflict)
		}
		if roundIndex != sess.currentRound || roundIndex < 0 || roundIndex >= len(sess.rounds) {
			return nil, fmt.Errorf("%w: out-of-order roundIndex %d", ErrInvalidInput, roundIndex)
		}

		r := &sess.rounds[roundIndex]
		if r.puzzle.Mode == "open_reason" || r.puzzle.Hint == "" {
			return nil, fmt.Errorf("%w: hints are not available for this round", ErrInvalidInput)
		}
		if !r.hintUsed {
			r.hintUsed = true
			sess.hintsUsed++
		}

		return &HintResponse{
			RoundIndex:       roundIndex,
			Hint:             r.puzzle.Hint,
			PointsMultiplier: hintMultiplier,
		}, nil
	})
}

// SubmitAnswer evaluates the player's answer for the active round, updates score/streak, and advances.
func (s *Service) SubmitAnswer(ctx context.Context, sessionID, token string, req AnswerRequest) (*AnswerResponse, error) {
	managed, err := s.store.Get(sessionID, token)
	if err != nil {
		return nil, err
	}

	managed.Lock()
	defer managed.Unlock()
	managed.Touch(s.store.Now())
	sess := managed.State

	if sess.finished || req.RoundIndex < sess.currentRound {
		return nil, fmt.Errorf("%w: round already answered", ErrConflict)
	}
	if req.RoundIndex != sess.currentRound || req.RoundIndex < 0 || req.RoundIndex >= len(sess.rounds) {
		return nil, fmt.Errorf("%w: out-of-order roundIndex %d", ErrInvalidInput, req.RoundIndex)
	}
	if !req.TimedOut && (req.SelectedIndex < 0 || req.SelectedIndex > 2) {
		return nil, fmt.Errorf("%w: selectedIndex must be 0, 1, or 2", ErrInvalidInput)
	}

	r := &sess.rounds[req.RoundIndex]
	if r.answered || r.evaluating {
		return nil, fmt.Errorf("%w: round already answered or being evaluated", ErrConflict)
	}

	allSolutions := buildAllSolutionsReveal(*r)

	var (
		verdict         string
		feedback        string
		rejectCode      string
		isNovel         bool
		judgeTier       string
		matchedSolution *SolutionReveal
		chosenItem      string
	)

	if req.TimedOut {
		req.SelectedIndex = -1
		verdict = "incorrect"
		rejectCode = "timeout"
		feedback = localizedMsg(sess.lang, "timeout")
		judgeTier = "exact"
	} else {
		originalSelected := r.perm[req.SelectedIndex]
		chosenItem = r.puzzle.Items[originalSelected]

		if r.puzzle.Mode == "classic" {
			judgeTier = "exact"
			if originalSelected == r.puzzle.OddIndex {
				verdict = "correct"
				feedback = r.puzzle.Explanation
				if len(allSolutions) > 0 {
					sol := allSolutions[0]
					matchedSolution = &sol
				}
			} else {
				verdict = "incorrect"
				rejectCode = "wrong_pick"
				feedback = localizedMsg(sess.lang, "wrong_pick")
			}
		} else {
			hasValidOddPick := false
			for _, sol := range r.puzzle.ValidSolutions {
				if sol.OddIndex == originalSelected {
					hasValidOddPick = true
					break
				}
			}

			if !hasValidOddPick {
				verdict = "incorrect"
				rejectCode = "wrong_pick"
				feedback = localizedMsg(sess.lang, "wrong_pick")
				judgeTier = "exact"
			} else {
				var jRes JudgeResult
				if s.AIJudgeEnabled() {
					if req.SelectedReasonIndex != nil {
						return nil, fmt.Errorf("%w: selectedReasonIndex is not allowed when AI judge is enabled", ErrInvalidInput)
					}
					// Reserve this round, then release the session lock while Gemini/cache calls run.
					r.evaluating = true
					puzzle := r.puzzle
					lang := sess.lang
					managed.Unlock()
					jRes, err = s.judge.Evaluate(ctx, puzzle, originalSelected, req.ReasonText, lang)
					managed.Lock()
					r = &sess.rounds[req.RoundIndex]
					r.evaluating = false
					if sess.finished || r.answered || sess.currentRound != req.RoundIndex {
						return nil, fmt.Errorf("%w: session changed during evaluation", ErrConflict)
					}
					if err != nil && !errors.Is(err, ErrInvalidInput) {
						jRes, err = s.judge.EvaluateFallback(r.puzzle, originalSelected, nil, req.ReasonText, r.fallbackOptions, sess.lang)
					}
				} else {
					jRes, err = s.judge.EvaluateFallback(r.puzzle, originalSelected, req.SelectedReasonIndex, req.ReasonText, r.fallbackOptions, sess.lang)
				}
				if err != nil {
					return nil, err
				}

				verdict = jRes.Verdict
				feedback = jRes.Feedback
				rejectCode = jRes.RejectCode
				isNovel = jRes.IsNovelPattern
				judgeTier = jRes.JudgeTier

				if jRes.MatchedSolutionIndex >= 0 && jRes.MatchedSolutionIndex < len(allSolutions) {
					sol := allSolutions[jRes.MatchedSolutionIndex]
					matchedSolution = &sol
				} else if isNovel {
					matchedSolution = &SolutionReveal{
						OddIndex:    req.SelectedIndex,
						OddItem:     chosenItem,
						CommonTrait: localizedMsg(sess.lang, "novel_pattern"),
						Explanation: jRes.Feedback,
						Refs:        jRes.NovelRefs,
					}
				}
			}
		}
	}

	basePts := basePointsByDifficulty[r.puzzle.Difficulty]
	pointsAwarded := 0
	switch verdict {
	case "correct":
		sess.streak++
		if sess.streak > sess.maxStreak {
			sess.maxStreak = sess.streak
		}
		pointsAwarded, _ = soloengine.StandardPoints(basePts, sess.streak, r.hintUsed)
		if isNovel {
			pointsAwarded += novelBonus
		}
		sess.correctCount++
	case "partial":
		pointsAwarded = basePts / 2
		if r.hintUsed {
			pointsAwarded = int(float64(pointsAwarded) * hintMultiplier)
		}
		sess.streak = 0
		if isNovel {
			pointsAwarded += novelBonus
		}
		sess.partialCount++
	default:
		verdict = "incorrect"
		pointsAwarded = 0
		sess.streak = 0
		sess.incorrectCount++
	}

	sess.totalScore += pointsAwarded
	r.answered = true
	sess.currentRound++

	resp := &AnswerResponse{
		RoundIndex:      req.RoundIndex,
		Verdict:         verdict,
		PointsAwarded:   pointsAwarded,
		TotalScore:      sess.totalScore,
		Streak:          sess.streak,
		ChosenIndex:     req.SelectedIndex,
		ChosenItem:      chosenItem,
		MatchedSolution: matchedSolution,
		AllSolutions:    allSolutions,
		Feedback:        feedback,
		RejectCode:      rejectCode,
		IsNovelPattern:  isNovel,
		JudgeTier:       judgeTier,
	}

	if sess.currentRound >= len(sess.rounds) {
		sess.finished = true
		sess.finishedAt = s.store.Now()
		resp.Finished = true
		resp.Summary = &SessionSummary{
			TotalRounds:    len(sess.rounds),
			CorrectCount:   sess.correctCount,
			PartialCount:   sess.partialCount,
			IncorrectCount: sess.incorrectCount,
			TotalScore:     sess.totalScore,
			MaxStreak:      sess.maxStreak,
			HintsUsed:      sess.hintsUsed,
			Mode:           sess.mode,
			Lang:           sess.lang,
		}
	} else {
		next := sess.roundView(sess.currentRound)
		resp.NextRound = &next
	}

	return resp, nil
}

func (sess *sessionState) roundView(idx int) RoundView {
	r := sess.rounds[idx]
	var displayedItems [3]string
	for dispIdx := 0; dispIdx < 3; dispIdx++ {
		displayedItems[dispIdx] = r.puzzle.Items[r.perm[dispIdx]]
	}
	view := RoundView{
		RoundIndex:  idx,
		TotalRounds: len(sess.rounds),
		PuzzleID:    r.puzzle.ID,
		Difficulty:  r.puzzle.Difficulty,
		Category:    r.puzzle.Category,
		Mode:        r.puzzle.Mode,
		Items:       displayedItems,
		HasHint:     r.puzzle.Mode == "classic" && r.puzzle.Hint != "",
	}
	if r.puzzle.Mode == "open_reason" && !sess.aiEnabled && len(r.fallbackOptions) > 0 {
		opts := make([]FallbackReasonOption, len(r.fallbackOptions))
		for i, o := range r.fallbackOptions {
			opts[i] = FallbackReasonOption{
				Index: i,
				Text:  o.text,
			}
		}
		view.FallbackReasons = opts
	}
	return view
}

func buildRoundState(p Puzzle, rng *mathrand.Rand) roundState {
	perm := [3]int{0, 1, 2}
	rng.Shuffle(3, func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })
	var invPerm [3]int
	for dispIdx, origIdx := range perm {
		invPerm[origIdx] = dispIdx
	}

	rs := roundState{
		puzzle:  p,
		perm:    perm,
		invPerm: invPerm,
	}

	if p.Mode == "open_reason" {
		opts := make([]fallbackOptionInternal, 0, len(p.ValidSolutions)+len(p.FallbackDistractors))
		for i, sol := range p.ValidSolutions {
			opts = append(opts, fallbackOptionInternal{
				text:          sol.CommonTrait,
				solutionIndex: i,
			})
		}
		for _, dist := range p.FallbackDistractors {
			opts = append(opts, fallbackOptionInternal{
				text:          dist,
				solutionIndex: -1,
			})
		}
		rng.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
		rs.fallbackOptions = opts
	}

	return rs
}

func buildAllSolutionsReveal(r roundState) []SolutionReveal {
	if r.puzzle.Mode == "classic" {
		dispOdd := r.invPerm[r.puzzle.OddIndex]
		return []SolutionReveal{
			{
				OddIndex:    dispOdd,
				OddItem:     r.puzzle.Items[r.puzzle.OddIndex],
				CommonTrait: r.puzzle.CommonTrait,
				Explanation: r.puzzle.Explanation,
				Refs:        r.puzzle.Refs,
			},
		}
	}

	out := make([]SolutionReveal, len(r.puzzle.ValidSolutions))
	for i, sol := range r.puzzle.ValidSolutions {
		dispOdd := r.invPerm[sol.OddIndex]
		out[i] = SolutionReveal{
			OddIndex:    dispOdd,
			OddItem:     r.puzzle.Items[sol.OddIndex],
			CommonTrait: sol.CommonTrait,
			Explanation: sol.Explanation,
			Refs:        sol.Refs,
		}
	}
	return out
}

func (sess *sessionState) isEvaluating() bool {
	for i := range sess.rounds {
		if sess.rounds[i].evaluating {
			return true
		}
	}
	return false
}

func (sess *sessionState) buildClaim(now time.Time) *soloengine.ClaimPayload {
	return soloengine.BuildClaim(
		sess.finished,
		sess.currentRound,
		sess.mode,
		sess.totalScore,
		sess.correctCount,
		sess.startedAt,
		sess.finishedAt,
		now,
		map[string]any{
			"correctCount":   sess.correctCount,
			"partialCount":   sess.partialCount,
			"totalQuestions": len(sess.rounds),
			"maxStreak":      sess.maxStreak,
			"hintsUsed":      sess.hintsUsed,
			"lang":           sess.lang,
			"mode":           sess.mode,
		},
	)
}

// Builtin returns a soloengine.BuiltinGame adapter for unified HTTP routing.
func (s *Service) Builtin() soloengine.BuiltinGame {
	return &builtinAdapter{
		svc: s,
		SessionAdapter: &soloengine.SessionAdapter[sessionState]{
			Store:        s.store,
			IsEvaluating: (*sessionState).isEvaluating,
			ForceFinish: func(st *sessionState, now time.Time) any {
				st.finished = true
				if st.finishedAt.IsZero() {
					st.finishedAt = now
				}
				return nil
			},
			BuildClaim: (*sessionState).buildClaim,
		},
	}
}

type builtinAdapter struct {
	svc *Service
	*soloengine.SessionAdapter[sessionState]
}

func (b *builtinAdapter) Definition() soloengine.BuiltinMeta {
	itemCount := 0
	if meta, err := b.svc.Meta("en"); err == nil {
		itemCount = meta.Counts["total"]
	}
	return soloengine.BuiltinMeta{
		Slug:               "odd-one-out",
		GameType:           "odd_one_out",
		DefaultTitle:       "Bible Odd One Out",
		DefaultDescription: "Spot the one biblical person, book, place, or event that does not fit.",
		SortOrder:          20,
		DefaultBoards:      []string{"ladder", "easy", "medium", "hard", "very_subtle", "expert"},
		ItemCount:          itemCount,
	}
}

func (b *builtinAdapter) Meta(lang string, _ map[string]string) (any, error) {
	return b.svc.Meta(lang)
}

func (b *builtinAdapter) CreateSession(ctx context.Context, rawReq json.RawMessage) (string, string, any, error) {
	return soloengine.HandleCreateSession(rawReq, func(req CreateSessionRequest) (string, string, any, error) {
		if req.Lang == "" {
			req.Lang = "en"
		}
		if req.Mode == "" {
			req.Mode = "ladder"
		}
		resp, err := b.svc.CreateSession(ctx, req)
		if err != nil {
			return "", "", nil, err
		}
		return resp.SessionID, resp.SessionToken, resp, nil
	})
}

func (b *builtinAdapter) UseHint(_ context.Context, sessionID, token string, rawReq json.RawMessage) (any, error) {
	return soloengine.HandleUseHint(rawReq, func(req HintRequest) (any, error) {
		return b.svc.UseHint(sessionID, token, req.RoundIndex)
	})
}

func (b *builtinAdapter) SubmitAnswer(ctx context.Context, sessionID, token string, rawReq json.RawMessage) (any, *soloengine.ClaimPayload, error) {
	return soloengine.SubmitAnswer(b.SessionAdapter, sessionID, token, rawReq, func(req AnswerRequest) (any, bool, error) {
		resp, err := b.svc.SubmitAnswer(ctx, sessionID, token, req)
		if err != nil {
			return nil, false, err
		}
		return resp, resp.Finished, nil
	})
}
