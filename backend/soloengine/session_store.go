package soloengine

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

const (
	DefaultSessionTTL = 2 * time.Hour
	MaxSessions       = 10_000 // Maximum active or not-yet-pruned sessions per store.
)

type sessionClock struct {
	now func() time.Time
}

// ManagedSession wraps a game-specific session state with thread-safe locking and auth metadata.
type ManagedSession[S any] struct {
	mu         sync.Mutex
	id         string
	token      string
	lastActive time.Time
	claimed    bool
	State      *S
}

// ID returns the immutable session ID.
func (m *ManagedSession[S]) ID() string { return m.id }

// Lock acquires the per-session mutex.
func (m *ManagedSession[S]) Lock() { m.mu.Lock() }

// Unlock releases the per-session mutex.
func (m *ManagedSession[S]) Unlock() { m.mu.Unlock() }

// Touch updates lastActive under the session mutex. Caller must hold m.Lock().
func (m *ManagedSession[S]) Touch(now time.Time) {
	m.lastActive = now
}

// Claimed reports whether the session's final score has been claimed. Caller must hold m.Lock().
func (m *ManagedSession[S]) Claimed() bool {
	return m.claimed
}

// MarkClaimed marks the session as claimed, returning false if it was already claimed.
// Caller must hold m.Lock().
func (m *ManagedSession[S]) MarkClaimed() bool {
	if m.claimed {
		return false
	}
	m.claimed = true
	return true
}

// UnmarkClaimed resets the claimed flag (used to roll back on transient persistence failure).
// Caller must hold m.Lock().
func (m *ManagedSession[S]) UnmarkClaimed() {
	m.claimed = false
}

// SessionStore manages ephemeral in-memory game sessions with TTL pruning and constant-time token auth.
type SessionStore[S any] struct {
	mu            sync.Mutex
	sessions      map[string]*ManagedSession[S]
	ttl           time.Duration
	now           atomic.Pointer[sessionClock]
	sweeperActive bool
	sweepWake     chan struct{}
}

// NewSessionStore constructs a SessionStore with the given TTL (defaulting to 2h if <= 0).
func NewSessionStore[S any](ttl time.Duration) *SessionStore[S] {
	if ttl <= 0 {
		ttl = DefaultSessionTTL
	}
	s := &SessionStore[S]{
		sessions:  make(map[string]*ManagedSession[S]),
		ttl:       ttl,
		sweepWake: make(chan struct{}, 1),
	}
	s.now.Store(&sessionClock{now: time.Now})
	return s
}

// SetNow overrides the clock function (intended for deterministic tests).
func (s *SessionStore[S]) SetNow(fn func() time.Time) {
	if fn != nil {
		s.now.Store(&sessionClock{now: fn})
	}
}

// Now returns the current time according to the store's clock.
func (s *SessionStore[S]) Now() time.Time {
	return s.now.Load().now()
}

// WithSession fetches, locks, and touches a managed session before invoking fn with the state and store timestamp.
func WithSession[S any, R any](
	store *SessionStore[S],
	sessionID, token string,
	fn func(sess *S, now time.Time) (R, error),
) (R, error) {
	var zero R
	managed, err := store.Get(sessionID, token)
	if err != nil {
		return zero, err
	}
	managed.Lock()
	defer managed.Unlock()
	now := store.Now()
	managed.Touch(now)
	return fn(managed.State, now)
}

// Create allocates a new session ID and bearer token and stores state. Expiration cleanup is
// handled by the background sweeper; creation never scans or locks existing sessions.
func (s *SessionStore[S]) Create(prefix string, state *S) (id, token string, err error) {
	hexPart, err := RandomHex(16)
	if err != nil {
		return "", "", err
	}
	id = prefix + hexPart
	token, err = RandomBase64URL(32)
	if err != nil {
		return "", "", err
	}

	now := s.Now()
	s.mu.Lock()
	if len(s.sessions) >= MaxSessions {
		s.mu.Unlock()
		return "", "", ErrSessionCapacity
	}
	s.sessions[id] = &ManagedSession[S]{
		id:         id,
		token:      token,
		lastActive: now,
		State:      state,
	}
	s.startSweeperLocked()
	s.mu.Unlock()

	return id, token, nil
}

// Get authenticates sessionID and token and returns the ManagedSession. It never holds the store
// mutex while acquiring a session mutex.
func (s *SessionStore[S]) Get(sessionID, token string) (*ManagedSession[S], error) {
	if sessionID == "" {
		return nil, fmt.Errorf("%w: sessionID required", ErrInvalidInput)
	}
	if token == "" {
		return nil, ErrUnauthorized
	}

	s.mu.Lock()
	entry, ok := s.sessions[sessionID]
	s.mu.Unlock()
	if !ok {
		return nil, ErrNotFound
	}

	now := s.Now()
	entry.mu.Lock()
	expired := now.Sub(entry.lastActive) > s.ttl
	entry.mu.Unlock()
	if expired {
		s.removeIfSame(sessionID, entry)
		return nil, ErrNotFound
	}
	if subtle.ConstantTimeCompare([]byte(entry.token), []byte(token)) != 1 {
		return nil, ErrUnauthorized
	}
	return entry, nil
}

// PruneExpired removes all expired sessions without holding the store and session mutexes together.
func (s *SessionStore[S]) PruneExpired() {
	now := s.Now()
	s.mu.Lock()
	entries := make(map[string]*ManagedSession[S], len(s.sessions))
	for id, entry := range s.sessions {
		entries[id] = entry
	}
	s.mu.Unlock()

	expiredIDs := make([]string, 0)
	for id, entry := range entries {
		entry.mu.Lock()
		expired := now.Sub(entry.lastActive) > s.ttl
		entry.mu.Unlock()
		if expired {
			expiredIDs = append(expiredIDs, id)
		}
	}

	s.mu.Lock()
	for _, id := range expiredIDs {
		if s.sessions[id] == entries[id] {
			delete(s.sessions, id)
		}
	}
	if len(s.sessions) == 0 {
		s.notifySweeperLocked()
	}
	s.mu.Unlock()
}

func (s *SessionStore[S]) removeIfSame(id string, entry *ManagedSession[S]) {
	s.mu.Lock()
	if s.sessions[id] == entry {
		delete(s.sessions, id)
		if len(s.sessions) == 0 {
			s.notifySweeperLocked()
		}
	}
	s.mu.Unlock()
}

func (s *SessionStore[S]) notifySweeperLocked() {
	select {
	case s.sweepWake <- struct{}{}:
	default:
	}
}

func (s *SessionStore[S]) startSweeperLocked() {
	if s.sweeperActive {
		return
	}
	s.sweeperActive = true
	interval := s.ttl / 4
	if interval < 100*time.Millisecond {
		interval = 100 * time.Millisecond
	}
	if interval > time.Minute {
		interval = time.Minute
	}
	go s.sweepLoop(interval)
}

func (s *SessionStore[S]) sweepLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.PruneExpired()
		case <-s.sweepWake:
		}
		s.mu.Lock()
		if len(s.sessions) == 0 {
			s.sweeperActive = false
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
	}
}

// RandomHex returns nBytes of crypto-random data encoded as lowercase hex.
func RandomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// RandomBase64URL returns nBytes of crypto-random data encoded as unpadded URL-safe base64.
func RandomBase64URL(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
