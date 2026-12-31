package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type teamsStreamEvent struct {
	revision int64
	scope    string
}

var teamsSubscribers = struct {
	sync.Mutex
	groups map[string]map[chan teamsStreamEvent]bool
}{groups: map[string]map[chan teamsStreamEvent]bool{}}

func teamsStreamKey(e, m string) string { b, _ := json.Marshal([]string{e, m}); return string(b) }
func notifyTeamsSubscribers(e, m string, revision int64) {
	notifyTeamsSubscribersScoped(e, m, revision, "all")
}
func notifyTeamsSubscribersScoped(e, m string, revision int64, scope string) {
	if scope == "" {
		scope = "all"
	}
	teamsSubscribers.Lock()
	defer teamsSubscribers.Unlock()
	for ch := range teamsSubscribers.groups[teamsStreamKey(e, m)] {
		ev := teamsStreamEvent{revision: revision, scope: scope}
		select {
		case ch <- ev:
		default:
			// Coalesce with any unread event so "all" is never lost behind "presentation".
			select {
			case prev := <-ch:
				if prev.scope != "presentation" {
					ev.scope = "all"
				}
				if prev.revision > ev.revision {
					ev.revision = prev.revision
				}
			default:
			}
			select {
			case ch <- ev:
			default:
			}
		}
	}
}
func (h *Handler) TeamsActivityStream(w http.ResponseWriter, r *http.Request) {
	if _, err := h.teamsModule(r); err != nil {
		teamsFailure(w, err)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unavailable", 500)
		return
	}
	e, m := teamsIDs(r)
	key := teamsStreamKey(e, m)
	ch := make(chan teamsStreamEvent, 1)
	teamsSubscribers.Lock()
	if teamsSubscribers.groups[key] == nil {
		teamsSubscribers.groups[key] = map[chan teamsStreamEvent]bool{}
	}
	teamsSubscribers.groups[key][ch] = true
	teamsSubscribers.Unlock()
	defer func() {
		teamsSubscribers.Lock()
		delete(teamsSubscribers.groups[key], ch)
		if len(teamsSubscribers.groups[key]) == 0 {
			delete(teamsSubscribers.groups, key)
		}
		teamsSubscribers.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	fmt.Fprint(w, "event: ready\ndata: {}\n\n")
	flusher.Flush()
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			if ev.scope != "" && ev.scope != "all" {
				fmt.Fprintf(w, "data: {\"eventId\":%q,\"moduleId\":%q,\"revision\":%d,\"scope\":%q}\n\n", e, m, ev.revision, ev.scope)
			} else {
				fmt.Fprintf(w, "data: {\"eventId\":%q,\"moduleId\":%q,\"revision\":%d}\n\n", e, m, ev.revision)
			}
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}
