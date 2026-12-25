package scriptureslip

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	mathrand "math/rand"
	"strings"
	"sync"
	"time"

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
	defaultLives        = 3
	basePointsAuthentic = 100
	basePointsFlaw      = 150
	streakStep          = 0.2
	maxStreakMultiplier = 3.0
	classicRoundCount   = 10
	maxSeenWindow       = 200
)

const (
	ResultCleanCorrect = "authentic_confirmed"
	ResultFlawFound    = "flaw_found"
	ResultFlawMissed   = "flaw_missed"
	ResultFalseFlaw    = "false_flaw"
	ResultWrongWord    = "wrong_word"
)

type roundState struct {
	puzzle   Puzzle
	words    []WordToken
	parts    []RenderPart
	answered bool
}

type sessionState struct {
	id           string
	lang         string
	translation  string
	mode         string
	difficulty   string
	lives        int
	maxLives     int
	totalRounds  int // 0 for endless
	deck         []Puzzle
	current      roundState
	currentIndex int
	seenIDs      []string
	totalScore   int
	streak       int
	maxStreak    int
	roundsPlayed int
	correctCount int
	wrongCount   int
	flawsFound   int
	history      []HistoryEntry
	finished     bool
	startedAt    time.Time
	finishedAt   time.Time
}

// Service manages Scripture Slip solo game sessions.
type Service struct {
	bank  *Bank
	store *soloengine.SessionStore[sessionState]
	mu    sync.Mutex
	rng   *mathrand.Rand
}

// NewServiceFromEnv loads the embedded gzipped puzzle bank and constructs a Service.
func NewServiceFromEnv() (*Service, error) {
	bank, err := LoadDefaultBank()
	if err != nil {
		return nil, err
	}
	return NewService(bank), nil
}

// NewService constructs a Service with an explicit Bank.
func NewService(bank *Bank) *Service {
	return &Service{
		bank:  bank,
		store: soloengine.NewSessionStore[sessionState](soloengine.DefaultSessionTTL),
		rng:   mathrand.New(mathrand.NewSource(time.Now().UnixNano())),
	}
}

// Meta returns language metadata and puzzle counts.
func (s *Service) Meta(lang string) (MetaResponse, error) {
	if s == nil || s.bank == nil {
		return MetaResponse{}, fmt.Errorf("service unavailable")
	}
	return s.bank.Meta(lang)
}

// CreateSession starts a new Scripture Slip session ("endless" or "classic") and deals the first verse.
func (s *Service) CreateSession(_ context.Context, req CreateSessionRequest) (*CreateSessionResponse, error) {
	if s == nil || s.bank == nil {
		return nil, fmt.Errorf("service unavailable")
	}
	lang := strings.TrimSpace(req.Lang)
	if lang == "" {
		lang = "en"
	}
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "endless"
	}
	if mode != "endless" && mode != "classic" {
		return nil, fmt.Errorf("%w: unsupported mode %q", ErrInvalidInput, mode)
	}
	diff := strings.TrimSpace(req.Difficulty)
	if diff == "" {
		diff = "all"
	}
	if diff != "all" && diff != "easy" && diff != "medium" && diff != "hard" {
		return nil, fmt.Errorf("%w: unsupported difficulty %q", ErrInvalidInput, diff)
	}

	s.mu.Lock()
	var (
		firstPuzzle Puzzle
		deck        []Puzzle
		err         error
	)
	if mode == "classic" {
		count := req.RoundCount
		if count <= 0 || count > classicRoundCount {
			count = classicRoundCount
		}
		deck, err = s.bank.PickClassicDeck(lang, diff, count, s.rng)
		if err == nil && len(deck) > 0 {
			firstPuzzle = deck[0]
		}
	} else {
		wantModified := s.rng.Intn(2) == 0
		var ok bool
		firstPuzzle, ok, err = s.bank.PickRandom(lang, diff, nil, wantModified, s.rng)
		if err == nil && !ok {
			err = fmt.Errorf("no puzzles available for %s", lang)
		}
	}
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}

	now := s.store.Now()
	lives := 0
	maxLives := 0
	totalRounds := len(deck)
	if mode == "endless" {
		lives = defaultLives
		maxLives = defaultLives
		totalRounds = 0
	}

	rs := buildRoundState(firstPuzzle)
	sess := &sessionState{
		lang:        lang,
		translation: s.bank.Translation(lang),
		mode:        mode,
		difficulty:  diff,
		lives:       lives,
		maxLives:    maxLives,
		totalRounds: totalRounds,
		deck:        deck,
		current:     rs,
		seenIDs:     []string{firstPuzzle.ID},
		startedAt:   now,
	}

	sessionID, token, err := s.store.Create("ss_", sess)
	if err != nil {
		return nil, err
	}
	sess.id = sessionID

	view := sess.roundView()
	return &CreateSessionResponse{
		SessionID:    sessionID,
		SessionToken: token,
		Lang:         sess.lang,
		Translation:  sess.translation,
		Mode:         sess.mode,
		Difficulty:   sess.difficulty,
		Lives:        sess.lives,
		MaxLives:     sess.maxLives,
		TotalRounds:  sess.totalRounds,
		Round:        &view,
	}, nil
}

// SubmitAnswer evaluates "authentic", "word", or "giveup" for the active verse and deals the next one if continuing.
func (s *Service) SubmitAnswer(_ context.Context, sessionID, token string, req AnswerRequest) (*AnswerResponse, error) {
	return soloengine.WithSession(s.store, sessionID, token, func(sess *sessionState, now time.Time) (*AnswerResponse, error) {

		if sess.finished {
			return nil, fmt.Errorf("%w: session already finished", ErrConflict)
		}
		if req.RoundIndex != sess.currentIndex {
			return nil, fmt.Errorf("%w: roundIndex %d does not match active round %d", ErrInvalidInput, req.RoundIndex, sess.currentIndex)
		}
		if sess.current.answered {
			return nil, fmt.Errorf("%w: round already answered", ErrConflict)
		}

		choice := strings.TrimSpace(req.Choice)
		if choice != "authentic" && choice != "word" && choice != "giveup" {
			return nil, fmt.Errorf("%w: choice must be 'authentic', 'word', or 'giveup'", ErrInvalidInput)
		}
		if choice == "word" && req.WordIndex == nil {
			return nil, fmt.Errorf("%w: wordIndex is required for word choice", ErrInvalidInput)
		}

		p := sess.current.puzzle
		words := sess.current.words
		var tappedWord string
		if req.WordIndex != nil {
			idx := *req.WordIndex
			if idx < 0 || idx >= len(words) {
				return nil, fmt.Errorf("%w: wordIndex %d out of range", ErrInvalidInput, idx)
			}
			tappedWord = words[idx].Text
		}

		correct := false
		gaveUp := choice == "giveup"
		result := ResultCleanCorrect

		switch choice {
		case "giveup":
			if p.IsModified {
				result = ResultFlawMissed
			} else {
				result = ResultCleanCorrect
			}
		case "authentic":
			if p.IsModified {
				result = ResultFlawMissed
			} else {
				correct = true
				result = ResultCleanCorrect
			}
		case "word":
			if !p.IsModified {
				result = ResultFalseFlaw
			} else {
				matched := false
				idx := *req.WordIndex
				if idx >= 0 && idx < len(words) {
					w := words[idx]
					if w.Start == p.FlawedStart && w.Text == p.FlawedWord {
						matched = true
					}
				}
				correct = matched
				if matched {
					result = ResultFlawFound
				} else {
					result = ResultWrongWord
				}
			}
		}

		points := 0
		sess.roundsPlayed++
		if correct {
			base := basePointsAuthentic
			if p.IsModified {
				base = basePointsFlaw
			}
			points = soloengine.MultiplierPoints(base, sess.streak, streakStep, maxStreakMultiplier)
			sess.totalScore += points
			sess.streak++
			if sess.streak > sess.maxStreak {
				sess.maxStreak = sess.streak
			}
			sess.correctCount++
			if p.IsModified {
				sess.flawsFound++
			}
		} else {
			sess.wrongCount++
			sess.streak = 0
			if sess.mode == "endless" && sess.lives > 0 {
				sess.lives--
			}
		}

		sess.current.answered = true
		ref := fmt.Sprintf("%s %d:%d", p.Book, p.Chapter, p.Verse)
		sess.history = append(sess.history, HistoryEntry{
			Reference:    ref,
			Result:       result,
			Correct:      correct,
			Points:       points,
			OriginalText: p.OriginalText,
			DisplayText:  p.DisplayText,
			OriginalWord: p.OriginalWord,
			FlawedWord:   p.FlawedWord,
		})
		if sess.mode == "endless" && len(sess.history) > 100 {
			sess.history = sess.history[len(sess.history)-100:]
		}

		finished := false
		if sess.mode == "endless" {
			finished = sess.lives <= 0
		} else {
			finished = sess.roundsPlayed >= len(sess.deck)
		}
		sess.finished = finished
		if finished && sess.finishedAt.IsZero() {
			sess.finishedAt = s.store.Now()
		}

		mult := math.Min(1.0+float64(sess.streak)*streakStep, maxStreakMultiplier)
		resp := &AnswerResponse{
			RoundIndex:    req.RoundIndex,
			Result:        result,
			Correct:       correct,
			GaveUp:        gaveUp,
			PointsAwarded: points,
			TotalScore:    sess.totalScore,
			Streak:        sess.streak,
			MaxStreak:     sess.maxStreak,
			Multiplier:    math.Round(mult*100) / 100,
			Lives:         sess.lives,
			RoundsPlayed:  sess.roundsPlayed,
			CorrectCount:  sess.correctCount,
			FlawsFound:    sess.flawsFound,
			OriginalText:  p.OriginalText,
			DisplayText:   p.DisplayText,
			OriginalWord:  p.OriginalWord,
			FlawedWord:    p.FlawedWord,
			TappedWord:    tappedWord,
			Finished:      finished,
		}
		if p.IsModified {
			resp.Highlight = &HighlightSpan{Start: p.FlawedStart, End: p.FlawedEnd}
		}

		if !finished {
			sess.currentIndex++
			var nextPuzzle Puzzle
			if sess.mode == "classic" {
				nextPuzzle = sess.deck[sess.currentIndex]
			} else {
				exclude := make(map[string]bool, len(sess.seenIDs))
				for _, id := range sess.seenIDs {
					exclude[id] = true
				}
				s.mu.Lock()
				wantModified := s.rng.Intn(2) == 0
				picked, ok, pickErr := s.bank.PickRandom(sess.lang, sess.difficulty, exclude, wantModified, s.rng)
				s.mu.Unlock()
				if pickErr != nil || !ok {
					sess.finished = true
					resp.Finished = true
					resp.FinalSummary = sess.finalSummary()
					return resp, nil
				}
				nextPuzzle = picked
				sess.seenIDs = append(sess.seenIDs, nextPuzzle.ID)
				if len(sess.seenIDs) > maxSeenWindow {
					sess.seenIDs = sess.seenIDs[len(sess.seenIDs)-maxSeenWindow:]
				}
			}
			sess.current = buildRoundState(nextPuzzle)
			nextView := sess.roundView()
			resp.NextRound = &nextView
		} else {
			resp.FinalSummary = sess.finalSummary()
		}

		return resp, nil
	})
}

func buildRoundState(p Puzzle) roundState {
	return roundState{
		puzzle: p,
		words:  SplitWords(p.DisplayText),
		parts:  RenderParts(p.DisplayText),
	}
}

func (sess *sessionState) roundView() RoundView {
	p := sess.current.puzzle
	return RoundView{
		RoundIndex:  sess.currentIndex,
		TotalRounds: sess.totalRounds,
		PuzzleID:    p.ID,
		Book:        p.Book,
		Chapter:     p.Chapter,
		Verse:       p.Verse,
		Reference:   fmt.Sprintf("%s %d:%d", p.Book, p.Chapter, p.Verse),
		Translation: sess.translation,
		Difficulty:  p.Difficulty,
		DisplayText: p.DisplayText,
		Words:       sess.current.words,
		Parts:       sess.current.parts,
	}
}

func (sess *sessionState) finalSummary() *FinalSummary {
	acc := 0
	if sess.roundsPlayed > 0 {
		acc = int(math.Round(float64(sess.correctCount) * 100.0 / float64(sess.roundsPlayed)))
	}
	histCopy := make([]HistoryEntry, len(sess.history))
	copy(histCopy, sess.history)
	return &FinalSummary{
		TotalScore:   sess.totalScore,
		RoundsPlayed: sess.roundsPlayed,
		CorrectCount: sess.correctCount,
		WrongCount:   sess.wrongCount,
		FlawsFound:   sess.flawsFound,
		Accuracy:     acc,
		MaxStreak:    sess.maxStreak,
		Mode:         sess.mode,
		Difficulty:   sess.difficulty,
		Lang:         sess.lang,
		History:      histCopy,
	}
}

func (sess *sessionState) buildClaim(now time.Time) *soloengine.ClaimPayload {
	return soloengine.BuildClaim(
		sess.finished,
		sess.roundsPlayed,
		sess.mode,
		sess.totalScore,
		sess.correctCount,
		sess.startedAt,
		sess.finishedAt,
		now,
		map[string]any{
			"correctCount":   sess.correctCount,
			"totalQuestions": sess.roundsPlayed,
			"maxStreak":      sess.maxStreak,
			"flawsFound":     sess.flawsFound,
			"lang":           sess.lang,
			"mode":           sess.mode,
			"difficulty":     sess.difficulty,
		},
	)
}

// Builtin returns a soloengine.BuiltinGame adapter for unified HTTP routing.
func (s *Service) Builtin() soloengine.BuiltinGame {
	return &builtinAdapter{
		svc: s,
		SessionAdapter: &soloengine.SessionAdapter[sessionState]{
			Store: s.store,
			ForceFinish: func(st *sessionState, now time.Time) any {
				st.finished = true
				if st.finishedAt.IsZero() {
					st.finishedAt = now
				}
				return map[string]any{
					"finished":     true,
					"finalSummary": st.finalSummary(),
				}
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
		itemCount = meta.TotalPuzzles
	}
	return soloengine.BuiltinMeta{
		Slug:               "scripture-slip",
		GameType:           "scripture_slip",
		DefaultTitle:       "Scripture Slip",
		DefaultDescription: "Spot the single subtle word change in a Bible verse—or confirm it is authentic.",
		SortOrder:          50,
		DefaultBoards:      []string{"endless", "classic"},
		ItemCount:          itemCount,
	}
}

func (b *builtinAdapter) Meta(lang string, _ map[string]string) (any, error) {
	return b.svc.Meta(lang)
}

func (b *builtinAdapter) CreateSession(ctx context.Context, rawReq json.RawMessage) (string, string, any, error) {
	return soloengine.HandleCreateSession(rawReq, func(req CreateSessionRequest) (string, string, any, error) {
		resp, err := b.svc.CreateSession(ctx, req)
		if err != nil {
			return "", "", nil, err
		}
		return resp.SessionID, resp.SessionToken, resp, nil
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
