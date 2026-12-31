package handlers

import (
	"context"
	"sync"
	"time"

	"github.com/user/go-expo-sample/backend/cache"
	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/services"
)

const (
	eventTeamSnapshotTTL        = 15 * time.Second
	eventTeamSnapshotMaxEntries = 512
)

type cachedEventTeamSnapshot struct {
	snapshot  *services.EventTeamSnapshot
	expiresAt time.Time
}

type teamSnapshotFlight struct {
	done     chan struct{}
	snapshot *services.EventTeamSnapshot
	err      error
	stale    bool
}

type eventTeamSnapshotCache struct {
	mu       sync.Mutex
	entries  map[string]cachedEventTeamSnapshot
	inflight map[string]*teamSnapshotFlight
}

func newEventTeamSnapshotCache() *eventTeamSnapshotCache {
	return &eventTeamSnapshotCache{
		entries:  make(map[string]cachedEventTeamSnapshot),
		inflight: make(map[string]*teamSnapshotFlight),
	}
}

func (c *eventTeamSnapshotCache) invalidate(eventID string) {
	c.mu.Lock()
	delete(c.entries, eventID)
	if flight, ok := c.inflight[eventID]; ok {
		flight.stale = true
		delete(c.inflight, eventID)
	}
	c.mu.Unlock()
}

// getOrLoad coalesces concurrent team snapshot loads for the same event.
// It returns (snapshot, cacheable, err). When invalidation occurred while the
// flight was running, cacheable is false so callers do not cache stale JSON in
// per-user response caches, and post-invalidation callers start a fresh flight.
func (c *eventTeamSnapshotCache) getOrLoad(ctx context.Context, eventID string, load func(context.Context) (*services.EventTeamSnapshot, error)) (*services.EventTeamSnapshot, bool, error) {
	now := time.Now()
	c.mu.Lock()
	if entry, ok := c.entries[eventID]; ok && now.Before(entry.expiresAt) {
		c.mu.Unlock()
		return entry.snapshot, true, nil
	}
	if entry, ok := c.entries[eventID]; ok && !now.Before(entry.expiresAt) {
		delete(c.entries, eventID)
	}
	if flight, ok := c.inflight[eventID]; ok {
		c.mu.Unlock()
		select {
		case <-flight.done:
			if flight.err != nil {
				return nil, false, flight.err
			}
			c.mu.Lock()
			cacheable := !flight.stale
			c.mu.Unlock()
			return flight.snapshot, cacheable, nil
		case <-ctx.Done():
			return nil, false, ctx.Err()
		}
	}
	flight := &teamSnapshotFlight{done: make(chan struct{})}
	c.inflight[eventID] = flight
	c.mu.Unlock()

	loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	snapshot, err := load(loadCtx)
	cancel()

	c.mu.Lock()
	flight.snapshot = snapshot
	flight.err = err
	if c.inflight[eventID] == flight {
		delete(c.inflight, eventID)
	}
	cacheable := err == nil && !flight.stale
	if cacheable {
		if len(c.entries) >= eventTeamSnapshotMaxEntries {
			for k := range c.entries {
				delete(c.entries, k)
				break
			}
		}
		c.entries[eventID] = cachedEventTeamSnapshot{
			snapshot:  snapshot,
			expiresAt: time.Now().Add(eventTeamSnapshotTTL),
		}
	}
	close(flight.done)
	c.mu.Unlock()

	return snapshot, cacheable, err
}

var (
	eventResponseCache = cache.New(15 * time.Second)
	eventsListCache    = cache.New(2 * time.Second)
	eventTeamCache     = newEventTeamSnapshotCache()
)

func CloseEventCaches() {
	eventResponseCache.Close()
	eventsListCache.Close()
}

const eventsListCacheKey = "evt:list"

func eventCacheKey(eventID, userID string) string {
	return "evt:" + eventID + "|u:" + userID
}

func invalidateEventCache(eventID string) {
	eventResponseCache.DeletePrefix("evt:" + eventID + "|")
	eventTeamCache.invalidate(eventID)
	eventsListCache.Delete(eventsListCacheKey)
}

func invalidateParticipantStatus(eventID, userID string) {
	eventResponseCache.Delete(eventCacheKey(eventID, userID))
}

func (h *Handler) resolveParticipantTeam(ctx context.Context, event *models.Event, userID string) (*services.ParticipantTeamStatus, bool, error) {
	if event == nil || userID == "" || h.deps.DB == nil || !services.EventHasTeamsModule(event) {
		return nil, true, nil
	}
	snapshot, cacheable, err := eventTeamCache.getOrLoad(ctx, event.ID, func(loadCtx context.Context) (*services.EventTeamSnapshot, error) {
		freshEvent := event
		if h.deps.Events != nil {
			var getErr error
			freshEvent, getErr = h.deps.Events.Get(loadCtx, event.ID)
			if getErr != nil {
				return nil, getErr
			}
		}
		activities, err := h.deps.DB.TeamsActivities(loadCtx, event.ID)
		if err != nil {
			return nil, err
		}
		entries, err := h.deps.DB.TeamScoreEntries(loadCtx, event.ID)
		if err != nil {
			return nil, err
		}
		return services.BuildEventTeamSnapshot(freshEvent, activities, entries), nil
	})
	if err != nil {
		return nil, false, err
	}
	return snapshot.Resolve(userID), cacheable, nil
}

type ParticipantRelinkHint struct {
	RelinkID          string `json:"relinkId"`
	TargetDisplayName string `json:"targetDisplayName"`
}

type ParticipantStatusResponse struct {
	DisplayName string                          `json:"displayName"`
	TotalPoints float64                         `json:"totalPoints"`
	Team        *services.ParticipantTeamStatus `json:"team,omitempty"`
	Relink      *ParticipantRelinkHint          `json:"relink,omitempty"`
}

type EventWithStatus struct {
	models.Event
	ParticipantStatus *ParticipantStatusResponse `json:"participantStatus,omitempty"`
}
