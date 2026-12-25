package bibleorder

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	mathrand "math/rand"
	"strings"
	"sync"
	"time"

	"github.com/user/go-expo-sample/backend/biblepack"
	"github.com/user/go-expo-sample/backend/soloengine"
)

var (
	// ErrInvalidInput indicates malformed or out-of-order client input (HTTP 400).
	ErrInvalidInput = soloengine.ErrInvalidInput
	// ErrUnauthorized indicates missing or invalid session token (HTTP 401).
	ErrUnauthorized = soloengine.ErrUnauthorized
	// ErrNotFound indicates unknown or expired session ID (HTTP 404).
	ErrNotFound = soloengine.ErrNotFound
	// ErrConflict indicates duplicate/already-answered step or finished session (HTTP 409).
	ErrConflict = soloengine.ErrConflict
)

const (
	defaultTimerSeconds = 15
	timerGracePeriod    = 3 * time.Second
	pointsPerBook       = 100
)

type sessionState struct {
	id           string
	lang         string
	scope        string
	orderVariant string
	timed        bool
	timerSeconds int
	orderedBooks []BookView
	placed       []BookView
	deck         []BookView
	stepIndex    int
	placedCount  int
	totalScore   int
	status       string
	finished     bool
	startedAt    time.Time
	finishedAt   time.Time
	stepStartAt  time.Time
}

// Service manages server-verified Bible Books Order solo sessions.
type Service struct {
	store *soloengine.SessionStore[sessionState]
	mu    sync.Mutex
	rng   *mathrand.Rand
}

// NewService constructs a Service for Bible Books Order.
func NewService() *Service {
	return &Service{
		store: soloengine.NewSessionStore[sessionState](soloengine.DefaultSessionTTL),
		rng:   mathrand.New(mathrand.NewSource(time.Now().UnixNano())),
	}
}

// Meta returns scope book counts and order variant for lang.
func (s *Service) Meta(lang string) (MetaResponse, error) {
	if strings.TrimSpace(lang) == "" {
		lang = "en"
	}
	variant := biblepack.OrderVariantForLocale(lang)
	all, err := biblepack.OrderedBooks("all", variant)
	if err != nil {
		return MetaResponse{}, err
	}
	ot, err := biblepack.OrderedBooks("ot", variant)
	if err != nil {
		return MetaResponse{}, err
	}
	nt, err := biblepack.OrderedBooks("nt", variant)
	if err != nil {
		return MetaResponse{}, err
	}
	return MetaResponse{
		Lang:         lang,
		OrderVariant: variant,
		TotalBooks:   len(all),
		Scopes: map[string]int{
			"all": len(all),
			"ot":  len(ot),
			"nt":  len(nt),
		},
		ScopeAnchors: map[string][2]BookView{
			"all": {all[0], all[len(all)-1]},
			"ot":  {ot[0], ot[len(ot)-1]},
			"nt":  {nt[0], nt[len(nt)-1]},
		},
		Boards: []string{"all", "ot", "nt"},
	}, nil
}

// CreateSession initializes a shuffled deck with first and last anchor books placed.
func (s *Service) CreateSession(_ context.Context, req CreateSessionRequest) (*CreateSessionResponse, error) {
	lang := strings.TrimSpace(req.Lang)
	if lang == "" {
		lang = "en"
	}
	scope := strings.ToLower(strings.TrimSpace(req.Scope))
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "ot" && scope != "nt" {
		return nil, fmt.Errorf("%w: unsupported scope %q", ErrInvalidInput, scope)
	}
	timerSec := req.TimerSeconds
	if timerSec <= 0 {
		timerSec = defaultTimerSeconds
	}
	if timerSec < 5 || timerSec > 120 {
		return nil, fmt.Errorf("%w: timerSeconds must be between 5 and 120", ErrInvalidInput)
	}

	variant := biblepack.OrderVariantForLocale(lang)
	ordered, err := biblepack.OrderedBooks(scope, variant)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	if len(ordered) < 3 {
		return nil, fmt.Errorf("insufficient books in scope %q", scope)
	}

	placed := []BookView{ordered[0], ordered[len(ordered)-1]}
	middle := make([]BookView, len(ordered)-2)
	copy(middle, ordered[1:len(ordered)-1])

	s.mu.Lock()
	s.rng.Shuffle(len(middle), func(i, j int) {
		middle[i], middle[j] = middle[j], middle[i]
	})
	s.mu.Unlock()

	now := s.store.Now()
	sess := &sessionState{
		lang:         lang,
		scope:        scope,
		orderVariant: variant,
		timed:        req.Timed,
		timerSeconds: timerSec,
		orderedBooks: ordered,
		placed:       placed,
		deck:         middle,
		status:       "playing",
		startedAt:    now,
		stepStartAt:  now,
	}

	sessionID, token, err := s.store.Create("bo_", sess)
	if err != nil {
		return nil, err
	}
	sess.id = sessionID

	placedCopy := make([]BookView, len(sess.placed))
	copy(placedCopy, sess.placed)
	firstBook := redactBookView(sess.deck[0])

	return &CreateSessionResponse{
		SessionID:    sessionID,
		SessionToken: token,
		Lang:         lang,
		Scope:        scope,
		OrderVariant: variant,
		Timed:        req.Timed,
		TimerSeconds: timerSec,
		TotalToPlace: len(sess.deck),
		PlacedCount:  0,
		Placed:       placedCopy,
		CurrentBook:  &firstBook,
		StepIndex:    0,
	}, nil
}

// SubmitAnswer validates a book placement step and advances or finishes the run.
func (s *Service) SubmitAnswer(_ context.Context, sessionID, token string, req AnswerRequest) (*AnswerResponse, error) {
	return soloengine.WithSession(s.store, sessionID, token, func(sess *sessionState, now time.Time) (*AnswerResponse, error) {

		if sess.finished {
			return nil, fmt.Errorf("%w: session already finished", ErrConflict)
		}
		if req.StepIndex != sess.stepIndex || req.StepIndex < 0 || req.StepIndex >= len(sess.deck) {
			return nil, fmt.Errorf("%w: stepIndex %d does not match active step %d", ErrInvalidInput, req.StepIndex, sess.stepIndex)
		}

		book := sess.deck[sess.stepIndex]
		correctSlot := findCorrectSlotIndex(sess.placed, book)
		neighbors := canonicalNeighbors(sess.orderedBooks, book)

		timedOut := req.TimedOut
		if sess.timed && !timedOut {
			limit := time.Duration(sess.timerSeconds)*time.Second + timerGracePeriod
			if now.Sub(sess.stepStartAt) > limit {
				timedOut = true
			}
		}

		if timedOut {
			sess.status = "timeout"
			sess.finished = true
			sess.finishedAt = now
			placedCopy := make([]BookView, len(sess.placed))
			copy(placedCopy, sess.placed)
			return &AnswerResponse{
				StepIndex:          req.StepIndex,
				Status:             "timeout",
				IsCorrect:          false,
				PointsAwarded:      0,
				TotalScore:         sess.totalScore,
				PlacedCount:        sess.placedCount,
				TotalToPlace:       len(sess.deck),
				Placed:             placedCopy,
				CorrectSlotIndex:   &correctSlot,
				CanonicalNeighbors: &neighbors,
				Finished:           true,
				FinalSummary:       sess.finalSummary(),
			}, nil
		}

		if req.SlotIndex < 0 || req.SlotIndex >= len(sess.placed)-1 {
			return nil, fmt.Errorf("%w: slotIndex %d out of range", ErrInvalidInput, req.SlotIndex)
		}

		if req.SlotIndex == correctSlot {
			nextPlaced := make([]BookView, 0, len(sess.placed)+1)
			nextPlaced = append(nextPlaced, sess.placed[:req.SlotIndex+1]...)
			nextPlaced = append(nextPlaced, book)
			nextPlaced = append(nextPlaced, sess.placed[req.SlotIndex+1:]...)
			sess.placed = nextPlaced
			sess.placedCount++

			pts := pointsPerBook
			if sess.timed && sess.timerSeconds <= 30 {
				pts += 25
			}
			sess.totalScore += pts
			sess.stepIndex++
			sess.stepStartAt = now

			placedCopy := make([]BookView, len(sess.placed))
			copy(placedCopy, sess.placed)

			if sess.stepIndex >= len(sess.deck) {
				sess.status = "won"
				sess.finished = true
				sess.finishedAt = now
				return &AnswerResponse{
					StepIndex:      req.StepIndex,
					Status:         "won",
					IsCorrect:      true,
					PointsAwarded:  pts,
					TotalScore:     sess.totalScore,
					PlacedCount:    sess.placedCount,
					TotalToPlace:   len(sess.deck),
					Placed:         placedCopy,
					InsertedBookID: book.ID,
					Finished:       true,
					FinalSummary:   sess.finalSummary(),
				}, nil
			}

			nextBook := redactBookView(sess.deck[sess.stepIndex])
			return &AnswerResponse{
				StepIndex:      req.StepIndex,
				Status:         "correct",
				IsCorrect:      true,
				PointsAwarded:  pts,
				TotalScore:     sess.totalScore,
				PlacedCount:    sess.placedCount,
				TotalToPlace:   len(sess.deck),
				Placed:         placedCopy,
				InsertedBookID: book.ID,
				NextBook:       &nextBook,
				Finished:       false,
			}, nil
		}

		// Wrong slot -> game ends
		sess.status = "wrong"
		sess.finished = true
		sess.finishedAt = now
		wrongIdx := req.SlotIndex
		placedCopy := make([]BookView, len(sess.placed))
		copy(placedCopy, sess.placed)

		return &AnswerResponse{
			StepIndex:          req.StepIndex,
			Status:             "wrong",
			IsCorrect:          false,
			PointsAwarded:      0,
			TotalScore:         sess.totalScore,
			PlacedCount:        sess.placedCount,
			TotalToPlace:       len(sess.deck),
			Placed:             placedCopy,
			WrongSlotIndex:     &wrongIdx,
			CorrectSlotIndex:   &correctSlot,
			CanonicalNeighbors: &neighbors,
			Finished:           true,
			FinalSummary:       sess.finalSummary(),
		}, nil
	})
}

func findCorrectSlotIndex(placed []BookView, book BookView) int {
	for i := 0; i < len(placed)-1; i++ {
		if placed[i].OrderIndex < book.OrderIndex && book.OrderIndex < placed[i+1].OrderIndex {
			return i
		}
	}
	return -1
}

func canonicalNeighbors(ordered []BookView, book BookView) CanonicalNeighbors {
	var out CanonicalNeighbors
	if book.OrderIndex-1 >= 0 && book.OrderIndex-1 < len(ordered) {
		p := ordered[book.OrderIndex-1]
		out.Prev = &p
	}
	if book.OrderIndex+1 >= 0 && book.OrderIndex+1 < len(ordered) {
		n := ordered[book.OrderIndex+1]
		out.Next = &n
	}
	return out
}

func (sess *sessionState) finalSummary() *FinalSummary {
	total := len(sess.deck)
	acc := 0
	if total > 0 {
		acc = int(math.Round(float64(sess.placedCount) * 100.0 / float64(total)))
	}
	return &FinalSummary{
		Status:       sess.status,
		TotalScore:   sess.totalScore,
		PlacedCount:  sess.placedCount,
		TotalToPlace: total,
		Accuracy:     acc,
		Scope:        sess.scope,
		OrderVariant: sess.orderVariant,
	}
}

func redactBookView(b BookView) BookView {
	b.OrderIndex = 0
	b.CanonicalNumber = 0
	return b
}

func (sess *sessionState) buildClaim(now time.Time) *soloengine.ClaimPayload {
	return soloengine.BuildClaim(
		sess.finished,
		sess.placedCount,
		sess.scope,
		sess.totalScore,
		sess.placedCount,
		sess.startedAt,
		sess.finishedAt,
		now,
		map[string]any{
			"correctCount":   sess.placedCount,
			"totalQuestions": len(sess.deck),
			"scope":          sess.scope,
			"orderVariant":   sess.orderVariant,
			"timed":          sess.timed,
			"status":         sess.status,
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
				if st.status == "playing" {
					st.status = "abandoned"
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
	return soloengine.BuiltinMeta{
		Slug:               "bible-books-order",
		GameType:           "bible_order",
		DefaultTitle:       "Place the Books in Order",
		DefaultDescription: "Place each Bible book in its exact canonical position between the anchors.",
		SortOrder:          10,
		DefaultBoards:      []string{"all", "ot", "nt"},
		ItemCount:          66,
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
