package truename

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

var basePointsByDifficulty = map[string]int{
	"easy":   100,
	"medium": 150,
	"hard":   225,
}

type roundState struct {
	item     Item
	answered bool
}

type sessionState struct {
	id             string
	lang           string
	translation    string
	topic          string
	mode           string
	rounds         []roundState
	currentRound   int
	totalScore     int
	streak         int
	maxStreak      int
	correctCount   int
	incorrectCount int
	history        []HistoryEntry
	finished       bool
	startedAt      time.Time
	finishedAt     time.Time
}

// Service manages Bible True Name game sessions and evaluation.
type Service struct {
	bank  *Bank
	store *soloengine.SessionStore[sessionState]
	mu    sync.Mutex
	rng   *mathrand.Rand
}

// NewServiceFromEnv loads the embedded item bank and constructs a Service.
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

// Meta returns language metadata and item counts for the requested topic.
func (s *Service) Meta(lang, topic string) (MetaResponse, error) {
	if s == nil || s.bank == nil {
		return MetaResponse{}, fmt.Errorf("service unavailable")
	}
	return s.bank.Meta(lang, topic)
}

// CreateSession creates a new shuffled game session and returns the initial round.
func (s *Service) CreateSession(_ context.Context, req CreateSessionRequest) (*CreateSessionResponse, error) {
	if s == nil || s.bank == nil {
		return nil, fmt.Errorf("service unavailable")
	}

	req.Lang = strings.TrimSpace(req.Lang)
	req.Mode = strings.TrimSpace(req.Mode)
	if req.Lang == "" {
		req.Lang = "en"
	}
	if req.Mode == "" {
		req.Mode = "ladder"
	}
	normTopic, err := normalizeTopic(req.Topic)
	if err != nil {
		return nil, err
	}

	if req.RoundCount <= 0 || req.RoundCount > defaultRoundCount {
		req.RoundCount = defaultRoundCount
	}

	s.mu.Lock()
	deck, err := s.bank.PickDeck(req.Lang, normTopic, req.Mode, req.RoundCount, s.rng)
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if len(deck) == 0 {
		return nil, fmt.Errorf("%w: no items available for %s/%s/%s", ErrInvalidInput, req.Lang, normTopic, req.Mode)
	}

	rounds := make([]roundState, len(deck))
	for i, item := range deck {
		rounds[i] = roundState{item: item}
	}

	now := s.store.Now()
	sess := &sessionState{
		lang:        req.Lang,
		translation: s.bank.Translation(req.Lang),
		topic:       normTopic,
		mode:        req.Mode,
		rounds:      rounds,
		history:     make([]HistoryEntry, 0, len(rounds)),
		startedAt:   now,
	}

	sessionID, token, err := s.store.Create("tn_", sess)
	if err != nil {
		return nil, err
	}
	sess.id = sessionID

	firstRound := sess.roundView(0)
	return &CreateSessionResponse{
		SessionID:    sessionID,
		SessionToken: token,
		Lang:         sess.lang,
		Translation:  sess.translation,
		Topic:        sess.topic,
		Mode:         sess.mode,
		TotalRounds:  len(sess.rounds),
		Round:        &firstRound,
	}, nil
}

// SubmitAnswer evaluates the player's guess for the active round, updates score/streak, and advances.
func (s *Service) SubmitAnswer(_ context.Context, sessionID, token string, req AnswerRequest) (*AnswerResponse, error) {
	if req.Guess == nil {
		return nil, fmt.Errorf("%w: guess is required", ErrInvalidInput)
	}
	return soloengine.WithSession(s.store, sessionID, token, func(sess *sessionState, now time.Time) (*AnswerResponse, error) {

		if sess.finished || req.RoundIndex < sess.currentRound {
			return nil, fmt.Errorf("%w: round already answered", ErrConflict)
		}
		if req.RoundIndex != sess.currentRound || req.RoundIndex < 0 || req.RoundIndex >= len(sess.rounds) {
			return nil, fmt.Errorf("%w: out-of-order roundIndex %d", ErrInvalidInput, req.RoundIndex)
		}

		r := &sess.rounds[req.RoundIndex]
		if r.answered {
			return nil, fmt.Errorf("%w: round already answered", ErrConflict)
		}

		guess := *req.Guess
		isCorrect := guess == r.item.IsTrue
		basePts := basePointsByDifficulty[r.item.Difficulty]
		pointsAwarded := 0
		streakBonus := 0

		if isCorrect {
			sess.streak++
			if sess.streak > sess.maxStreak {
				sess.maxStreak = sess.streak
			}
			pointsAwarded, streakBonus = soloengine.StandardPoints(basePts, sess.streak, false)
			sess.totalScore += pointsAwarded
			sess.correctCount++
		} else {
			sess.streak = 0
			sess.incorrectCount++
		}

		refs := make([]string, len(r.item.Refs))
		copy(refs, r.item.Refs)

		sess.history = append(sess.history, HistoryEntry{
			Name:       r.item.Name,
			IsTrue:     r.item.IsTrue,
			Guess:      guess,
			IsCorrect:  isCorrect,
			Summary:    r.item.Summary,
			Refs:       refs,
			Difficulty: r.item.Difficulty,
		})

		r.answered = true
		sess.currentRound++

		resp := &AnswerResponse{
			RoundIndex:    req.RoundIndex,
			Guess:         guess,
			IsTrue:        r.item.IsTrue,
			IsCorrect:     isCorrect,
			PointsAwarded: pointsAwarded,
			StreakBonus:   streakBonus,
			TotalScore:    sess.totalScore,
			Streak:        sess.streak,
			MaxStreak:     sess.maxStreak,
			Name:          r.item.Name,
			Summary:       r.item.Summary,
			Refs:          refs,
		}

		if sess.currentRound >= len(sess.rounds) {
			sess.finished = true
			sess.finishedAt = s.store.Now()
			resp.Finished = true
			accuracy := 0
			if len(sess.rounds) > 0 {
				accuracy = int(math.Round(float64(sess.correctCount) * 100.0 / float64(len(sess.rounds))))
			}
			historyCopy := make([]HistoryEntry, len(sess.history))
			copy(historyCopy, sess.history)
			resp.FinalSummary = &FinalSummary{
				TotalScore:     sess.totalScore,
				CorrectCount:   sess.correctCount,
				IncorrectCount: sess.incorrectCount,
				TotalRounds:    len(sess.rounds),
				Accuracy:       accuracy,
				MaxStreak:      sess.maxStreak,
				History:        historyCopy,
			}
		} else {
			next := sess.roundView(sess.currentRound)
			resp.NextRound = &next
		}

		return resp, nil
	})
}

func (sess *sessionState) roundView(idx int) RoundView {
	r := sess.rounds[idx]
	return RoundView{
		RoundIndex:  idx,
		TotalRounds: len(sess.rounds),
		Name:        r.item.Name,
		Difficulty:  r.item.Difficulty,
		Category:    r.item.Category,
	}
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
			"totalQuestions": len(sess.rounds),
			"maxStreak":      sess.maxStreak,
			"lang":           sess.lang,
			"topic":          sess.topic,
			"mode":           sess.mode,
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
	if meta, err := b.svc.Meta("en", TopicPeople); err == nil {
		itemCount = meta.TotalItems
	}
	return soloengine.BuiltinMeta{
		Slug:               "true-name",
		GameType:           "true_name",
		DefaultTitle:       "Is the Name True?",
		DefaultDescription: "Spot real biblical people and places from clever look-alikes.",
		SortOrder:          30,
		DefaultBoards:      []string{"ladder", "random", "easy", "medium", "hard"},
		ItemCount:          itemCount,
	}
}

func (b *builtinAdapter) Meta(lang string, extra map[string]string) (any, error) {
	return b.svc.Meta(lang, extra["topic"])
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
