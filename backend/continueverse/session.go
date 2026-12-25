package continueverse

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	mathrand "math/rand"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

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
	hintMultiplier    = 0.5
	maxTypedTextRunes = 400
)

var basePointsByDifficulty = map[string]int{
	"easy":   100,
	"medium": 150,
	"hard":   250,
}

type roundState struct {
	item         VerseItem
	inputMode    string
	options      []string
	correctIndex int
	hintUsed     bool
	answered     bool
	evaluating   bool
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
	history        []HistoryEntry
	finished       bool
	startedAt      time.Time
	finishedAt     time.Time
}

// Service manages Continue the Verse solo game sessions and evaluation.
type Service struct {
	bank    *Bank
	aiJudge *AIJudge
	store   *soloengine.SessionStore[sessionState]
	mu      sync.Mutex
	rng     *mathrand.Rand
}

// NewServiceFromEnv loads the embedded verse bank and configures the ML judge from environment variables.
func NewServiceFromEnv() (*Service, error) {
	return NewServiceWithML(mljudge.NewProviderFromEnv(), mljudge.NewTieredCache(nil))
}

// NewServiceWithML loads the embedded verse bank and configures the shared ML judge provider and cache.
func NewServiceWithML(provider mljudge.Provider, cache *mljudge.TieredCache) (*Service, error) {
	bank, err := LoadDefaultBank()
	if err != nil {
		return nil, err
	}
	return NewService(bank, NewAIJudge(provider, cache)), nil
}

// NewService constructs a Service with an explicit Bank and optional AIJudge.
func NewService(bank *Bank, aiJudge *AIJudge) *Service {
	return &Service{
		bank:    bank,
		aiJudge: aiJudge,
		store:   soloengine.NewSessionStore[sessionState](soloengine.DefaultSessionTTL),
		rng:     mathrand.New(mathrand.NewSource(time.Now().UnixNano())),
	}
}

// AIJudgeEnabled reports whether the AI judge is configured and active.
func (s *Service) AIJudgeEnabled() bool {
	return s != nil && s.aiJudge != nil && s.aiJudge.Enabled()
}

// Meta returns language metadata and item counts.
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

	if req.RoundCount <= 0 || req.RoundCount > 10 {
		req.RoundCount = 10
	}

	s.mu.Lock()
	deck, translation, err := s.bank.PickDeck(req.Lang, req.Mode, req.RoundCount, s.rng)
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}

	rounds := make([]roundState, len(deck))
	for i, item := range deck {
		rs := roundState{item: item}
		if item.Difficulty == "hard" {
			rs.inputMode = "type"
			rs.correctIndex = -1
		} else {
			rs.inputMode = "choice"
			opts, correctIdx := buildShuffledOptions(item, s.rng)
			rs.options = opts
			rs.correctIndex = correctIdx
		}
		rounds[i] = rs
	}
	s.mu.Unlock()

	now := s.store.Now()
	sess := &sessionState{
		lang:        req.Lang,
		translation: translation,
		mode:        req.Mode,
		rounds:      rounds,
		history:     make([]HistoryEntry, 0, len(rounds)),
		startedAt:   now,
	}

	sessionID, token, err := s.store.Create("cv_", sess)
	if err != nil {
		return nil, err
	}
	sess.id = sessionID

	firstRound := buildRoundView(0, len(rounds), &rounds[0])
	return &CreateSessionResponse{
		SessionID:      sessionID,
		SessionToken:   token,
		Lang:           req.Lang,
		Translation:    translation,
		Mode:           req.Mode,
		TotalRounds:    len(rounds),
		AIJudgeEnabled: s.AIJudgeEnabled(),
		Round:          &firstRound,
	}, nil
}

// UseHint reveals the hint for the active round (idempotent per round).
func (s *Service) UseHint(sessionID, token string, roundIndex int) (*HintResponse, error) {
	return soloengine.WithSession(s.store, sessionID, token, func(sess *sessionState, _ time.Time) (*HintResponse, error) {

		if sess.finished {
			return nil, fmt.Errorf("%w: session already finished", ErrConflict)
		}
		if roundIndex != sess.currentRound || roundIndex < 0 || roundIndex >= len(sess.rounds) {
			return nil, fmt.Errorf("%w: roundIndex %d does not match active round %d", ErrInvalidInput, roundIndex, sess.currentRound)
		}

		rs := &sess.rounds[roundIndex]
		if rs.answered {
			return nil, fmt.Errorf("%w: round already answered", ErrConflict)
		}
		if rs.item.Difficulty == "easy" {
			return nil, fmt.Errorf("%w: hints are not available for easy rounds", ErrInvalidInput)
		}

		if !rs.hintUsed {
			rs.hintUsed = true
			sess.hintsUsed++
		}

		masked := ""
		if rs.inputMode == "type" {
			masked = BuildHintMask(rs.item.Missing)
		}

		return &HintResponse{
			RoundIndex:       roundIndex,
			Ref:              rs.item.Ref,
			Hint:             rs.item.Hint,
			MaskedText:       masked,
			PointsMultiplier: hintMultiplier,
		}, nil
	})
}

// SubmitAnswer evaluates the player's choice or typed answer for the active round.
func (s *Service) SubmitAnswer(ctx context.Context, sessionID, token string, req AnswerRequest) (*AnswerResponse, error) {
	managed, err := s.store.Get(sessionID, token)
	if err != nil {
		return nil, err
	}

	managed.Lock()
	defer managed.Unlock()
	managed.Touch(s.store.Now())
	sess := managed.State

	if sess.finished {
		return nil, fmt.Errorf("%w: session already finished", ErrConflict)
	}
	if req.RoundIndex != sess.currentRound || req.RoundIndex < 0 || req.RoundIndex >= len(sess.rounds) {
		return nil, fmt.Errorf("%w: roundIndex %d does not match active round %d", ErrInvalidInput, req.RoundIndex, sess.currentRound)
	}

	rs := &sess.rounds[req.RoundIndex]
	if rs.answered || rs.evaluating {
		return nil, fmt.Errorf("%w: round already answered or being evaluated", ErrConflict)
	}

	var (
		verdict       string
		similarity    float64
		judgeTier     string
		feedback      string
		wordDiff      []WordDiff
		selectedIdx   *int
		correctIdx    *int
		typedText     string
		userAnswerStr string
	)

	if rs.inputMode == "choice" {
		if req.SelectedIndex == nil {
			return nil, fmt.Errorf("%w: selectedIndex is required", ErrInvalidInput)
		}
		idx := *req.SelectedIndex
		if idx < 0 || idx >= len(rs.options) {
			return nil, fmt.Errorf("%w: selectedIndex %d out of range", ErrInvalidInput, idx)
		}
		selectedIdx = &idx
		cIdx := rs.correctIndex
		correctIdx = &cIdx
		judgeTier = "choice"
		userAnswerStr = rs.options[idx]

		if idx == rs.correctIndex {
			verdict = "correct"
			similarity = 1.0
			feedback = localizedContinueVerseMsg(sess.lang, "choice_correct")
		} else {
			verdict = "incorrect"
			similarity = 0.0
			feedback = localizedContinueVerseMsg(sess.lang, "choice_wrong")
		}
	} else {
		typedText = strings.TrimSpace(req.TypedText)
		if typedText == "" {
			return nil, fmt.Errorf("%w: typedText is required", ErrInvalidInput)
		}
		if utf8.RuneCountInString(typedText) > maxTypedTextRunes {
			return nil, fmt.Errorf("%w: typedText exceeds %d characters", ErrInvalidInput, maxTypedTextRunes)
		}
		userAnswerStr = typedText

		local := EvaluateTypedAnswer(rs.item, typedText)
		verdict = local.Verdict
		similarity = local.Similarity
		judgeTier = local.JudgeTier
		wordDiff = local.WordDiff

		switch verdict {
		case "correct":
			feedback = localizedContinueVerseMsg(sess.lang, "typed_correct")
		case "partial":
			feedback = localizedContinueVerseMsg(sess.lang, "typed_partial")
		default:
			feedback = localizedContinueVerseMsg(sess.lang, "typed_incorrect")
		}

		if verdict != "correct" && s.AIJudgeEnabled() {
			// Reserve this round, then release the session lock while Gemini/cache calls run.
			rs.evaluating = true
			lang, translation, item := sess.lang, sess.translation, rs.item
			managed.Unlock()
			aiRes, aiErr := s.aiJudge.EvaluateVerseAnswer(ctx, lang, translation, item, typedText)
			managed.Lock()
			rs = &sess.rounds[req.RoundIndex]
			rs.evaluating = false
			if sess.finished || rs.answered || sess.currentRound != req.RoundIndex {
				return nil, fmt.Errorf("%w: session changed during evaluation", ErrConflict)
			}
			if aiErr == nil && aiRes != nil {
				if aiRes.IsPromptInjection {
					verdict = "incorrect"
					judgeTier = "ai"
					feedback = aiRes.Feedback
				} else if aiRes.Verdict == "correct" || (aiRes.Verdict == "partial" && verdict == "incorrect") {
					verdict = aiRes.Verdict
					judgeTier = "ai"
					feedback = aiRes.Feedback
				}
			}
		}
	}

	base := basePointsByDifficulty[rs.item.Difficulty]
	pointsAwarded := 0
	streakBonus := 0

	switch verdict {
	case "correct":
		sess.streak++
		if sess.streak > sess.maxStreak {
			sess.maxStreak = sess.streak
		}
		pointsAwarded, streakBonus = soloengine.StandardPoints(base, sess.streak, rs.hintUsed)
		sess.correctCount++
	case "partial":
		effBase := base
		if rs.hintUsed {
			effBase = int(math.Round(float64(effBase) * hintMultiplier))
		}
		pointsAwarded = int(math.Round(float64(effBase) * 0.5))
		sess.partialCount++
	default:
		sess.streak = 0
		sess.incorrectCount++
	}

	sess.totalScore += pointsAwarded
	rs.answered = true

	sess.history = append(sess.history, HistoryEntry{
		Prompt:        rs.item.Prompt,
		Missing:       rs.item.Missing,
		Suffix:        rs.item.Suffix,
		Ref:           rs.item.Ref,
		Difficulty:    rs.item.Difficulty,
		InputMode:     rs.inputMode,
		Verdict:       verdict,
		UserAnswer:    userAnswerStr,
		PointsAwarded: pointsAwarded,
		Context:       rs.item.Context,
	})

	sess.currentRound++
	finished := sess.currentRound >= len(sess.rounds)
	sess.finished = finished
	if finished && sess.finishedAt.IsZero() {
		sess.finishedAt = s.store.Now()
	}

	resp := &AnswerResponse{
		RoundIndex:    req.RoundIndex,
		InputMode:     rs.inputMode,
		Verdict:       verdict,
		PointsAwarded: pointsAwarded,
		StreakBonus:   streakBonus,
		TotalScore:    sess.totalScore,
		Streak:        sess.streak,
		MaxStreak:     sess.maxStreak,
		SelectedIndex: selectedIdx,
		CorrectIndex:  correctIdx,
		TypedText:     typedText,
		Similarity:    similarity,
		JudgeTier:     judgeTier,
		Feedback:      feedback,
		WordDiff:      wordDiff,
		Prompt:        rs.item.Prompt,
		Missing:       rs.item.Missing,
		Suffix:        rs.item.Suffix,
		Ref:           rs.item.Ref,
		Context:       rs.item.Context,
		Finished:      finished,
	}

	if !finished {
		next := buildRoundView(sess.currentRound, len(sess.rounds), &sess.rounds[sess.currentRound])
		resp.NextRound = &next
	} else {
		totalRounds := len(sess.rounds)
		accuracy := 0
		if totalRounds > 0 {
			accuracy = int(math.Round((float64(sess.correctCount) + 0.5*float64(sess.partialCount)) * 100.0 / float64(totalRounds)))
		}
		historyCopy := make([]HistoryEntry, len(sess.history))
		copy(historyCopy, sess.history)
		resp.FinalSummary = &FinalSummary{
			TotalScore:     sess.totalScore,
			CorrectCount:   sess.correctCount,
			PartialCount:   sess.partialCount,
			IncorrectCount: sess.incorrectCount,
			TotalRounds:    totalRounds,
			Accuracy:       accuracy,
			MaxStreak:      sess.maxStreak,
			HintsUsed:      sess.hintsUsed,
			Mode:           sess.mode,
			Lang:           sess.lang,
			History:        historyCopy,
		}
	}

	return resp, nil
}

func buildShuffledOptions(item VerseItem, rng *mathrand.Rand) ([]string, int) {
	type taggedOption struct {
		text      string
		isCorrect bool
	}
	pool := make([]taggedOption, 0, 4)
	pool = append(pool, taggedOption{text: item.Missing, isCorrect: true})
	for _, d := range item.Distractors {
		pool = append(pool, taggedOption{text: d, isCorrect: false})
	}
	if rng != nil {
		rng.Shuffle(len(pool), func(i, j int) {
			pool[i], pool[j] = pool[j], pool[i]
		})
	}
	opts := make([]string, len(pool))
	correctIdx := 0
	for i, p := range pool {
		opts[i] = p.text
		if p.isCorrect {
			correctIdx = i
		}
	}
	return opts, correctIdx
}

func buildRoundView(roundIndex, totalRounds int, rs *roundState) RoundView {
	view := RoundView{
		RoundIndex:  roundIndex,
		TotalRounds: totalRounds,
		Difficulty:  rs.item.Difficulty,
		Category:    rs.item.Category,
		InputMode:   rs.inputMode,
		Prompt:      rs.item.Prompt,
		Suffix:      rs.item.Suffix,
		HasHint:     rs.item.Difficulty != "easy",
	}

	if rs.item.Difficulty == "easy" {
		view.Ref = rs.item.Ref
	}
	if rs.inputMode == "type" {
		view.WordCount = len(strings.Fields(rs.item.Missing))
	} else {
		opts := make([]OptionView, len(rs.options))
		for i, text := range rs.options {
			opts[i] = OptionView{
				Index: i,
				Text:  text,
			}
		}
		view.Options = opts
	}

	return view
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
		itemCount = meta.TotalItems
	}
	return soloengine.BuiltinMeta{
		Slug:               "continue-verse",
		GameType:           "continue_verse",
		DefaultTitle:       "Continue the Verse",
		DefaultDescription: "Complete memorable Scripture verses by choosing or typing the missing continuation.",
		SortOrder:          40,
		DefaultBoards:      []string{"ladder", "easy", "medium", "hard"},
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
