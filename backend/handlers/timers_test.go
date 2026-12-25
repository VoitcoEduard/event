package handlers

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/models"
)

func strPtr(s string) *string { return &s }

func TestApplyTimerTransition_CountdownLifecycle(t *testing.T) {
	base := time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC)
	initial := models.ScreenState{
		CurrentView: "slide",
		Version:     3,
		ActiveSlide: &models.Slide{ID: "slide-1", Name: "Welcome"},
	}

	// Start countdown
	started, err := applyTimerTransition(initial, timerActionRequest{
		Action: "start",
		Payload: timerActionPayload{
			Mode:        models.EventTimerModeCountdown,
			Style:       models.EventTimerStyleNeon,
			Title:       strPtr("Break"),
			DurationSec: 300,
		},
	}, base)
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if started.CurrentView != "timer" || started.ActiveTimer == nil {
		t.Fatalf("expected timer view and activeTimer")
	}
	if started.PreviousState == nil || started.PreviousState.CurrentView != "slide" || started.PreviousState.ActiveSlide.ID != "slide-1" {
		t.Fatalf("expected previousState snapshot to be saved, got %+v", started.PreviousState)
	}
	if started.Version != 4 {
		t.Fatalf("version = %d, want 4", started.Version)
	}

	// Pause after 60s
	paused, err := applyTimerTransition(started, timerActionRequest{Action: "pause"}, base.Add(60*time.Second))
	if err != nil {
		t.Fatalf("pause failed: %v", err)
	}
	if paused.ActiveTimer.Status != models.EventTimerStatusPaused || paused.ActiveTimer.PausedMs != 240_000 {
		t.Fatalf("unexpected paused state: %+v", paused.ActiveTimer)
	}

	// Adjust +60s while paused
	adjusted, err := applyTimerTransition(paused, timerActionRequest{
		Action:  "adjust",
		Payload: timerActionPayload{DeltaSec: 60},
	}, base.Add(70*time.Second))
	if err != nil {
		t.Fatalf("adjust failed: %v", err)
	}
	if adjusted.ActiveTimer.PausedMs != 300_000 {
		t.Fatalf("pausedMs = %d, want 300000", adjusted.ActiveTimer.PausedMs)
	}

	// Resume
	resumed, err := applyTimerTransition(adjusted, timerActionRequest{Action: "resume"}, base.Add(80*time.Second))
	if err != nil {
		t.Fatalf("resume failed: %v", err)
	}
	if resumed.ActiveTimer.Status != models.EventTimerStatusRunning || resumed.ActiveTimer.EndsAt == nil {
		t.Fatalf("expected running timer with endsAt")
	}

	// Update copy without resetting endsAt
	origEndsAt := *resumed.ActiveTimer.EndsAt
	updated, err := applyTimerTransition(resumed, timerActionRequest{
		Action: "update",
		Payload: timerActionPayload{
			Title: strPtr("Extended Break"),
			Style: models.EventTimerStyleBold,
		},
	}, base.Add(90*time.Second))
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if !updated.ActiveTimer.EndsAt.Equal(origEndsAt) {
		t.Fatalf("update changed endsAt: got %v, want %v", updated.ActiveTimer.EndsAt, origEndsAt)
	}
	if updated.ActiveTimer.Title != "Extended Break" || updated.ActiveTimer.Style != models.EventTimerStyleBold {
		t.Fatalf("update did not apply fields: %+v", updated.ActiveTimer)
	}

	// Start over an already-finished timer must succeed (server computes EffectiveStatus)
	restarted, err := applyTimerTransition(updated, timerActionRequest{
		Action: "start",
		Payload: timerActionPayload{
			Mode:        models.EventTimerModeCountdown,
			DurationSec: 120,
		},
	}, origEndsAt.Add(10*time.Second))
	if err != nil {
		t.Fatalf("start over finished timer failed: %v", err)
	}
	if restarted.PreviousState == nil || restarted.PreviousState.ActiveSlide.ID != "slide-1" {
		t.Fatalf("expected original previousState to be preserved across restart")
	}

	// Reset goes to idle and keeps initial duration
	resetState, err := applyTimerTransition(restarted, timerActionRequest{Action: "reset"}, origEndsAt.Add(20*time.Second))
	if err != nil {
		t.Fatalf("reset failed: %v", err)
	}
	if resetState.ActiveTimer.Status != models.EventTimerStatusIdle || resetState.ActiveTimer.PausedMs != 120_000 {
		t.Fatalf("unexpected reset state: %+v", resetState.ActiveTimer)
	}

	// Dismiss restores previousState
	dismissed, err := applyTimerTransition(resetState, timerActionRequest{Action: "dismiss"}, origEndsAt.Add(30*time.Second))
	if err != nil {
		t.Fatalf("dismiss failed: %v", err)
	}
	if dismissed.CurrentView != "slide" || dismissed.ActiveSlide == nil || dismissed.ActiveSlide.ID != "slide-1" || dismissed.ActiveTimer != nil || dismissed.PreviousState != nil {
		t.Fatalf("dismiss did not restore previousState: %+v", dismissed)
	}
}

func TestApplyTimerTransition_TargetTimeTimezoneAndRestrictions(t *testing.T) {
	// 2026-12-25 17:00 UTC == 19:00 Europe/Chisinau (UTC+2 in winter)
	now := time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC)
	started, err := applyTimerTransition(models.ScreenState{CurrentView: "screensaver"}, timerActionRequest{
		Action: "start",
		Payload: timerActionPayload{
			Mode:       models.EventTimerModeTargetTime,
			TargetTime: "19:30",
			TimeZone:   "Europe/Chisinau",
		},
	}, now)
	if err != nil {
		t.Fatalf("target_time start failed: %v", err)
	}
	wantEnds := time.Date(2026, 12, 25, 17, 30, 0, 0, time.UTC)
	if !started.ActiveTimer.EndsAt.Equal(wantEnds) {
		t.Fatalf("endsAt = %v, want %v", started.ActiveTimer.EndsAt, wantEnds)
	}

	// Pause and adjust must be rejected for target_time
	if _, err := applyTimerTransition(started, timerActionRequest{Action: "pause"}, now.Add(time.Minute)); err == nil {
		t.Fatalf("expected error pausing target_time")
	}
	if _, err := applyTimerTransition(started, timerActionRequest{Action: "adjust", Payload: timerActionPayload{DeltaSec: 60}}, now.Add(time.Minute)); err == nil {
		t.Fatalf("expected error adjusting target_time")
	}

	// Midnight rollover: 19:00 local -> target 18:30 should land next day
	rollover, _, err := resolveTargetEndsAt("18:30", "Europe/Chisinau", now)
	if err != nil {
		t.Fatalf("rollover failed: %v", err)
	}
	wantRoll := time.Date(2026, 12, 26, 16, 30, 0, 0, time.UTC)
	if !rollover.Equal(wantRoll) {
		t.Fatalf("rollover = %v, want %v", rollover, wantRoll)
	}
}

func TestApplyTimerTransition_StopwatchRestrictions(t *testing.T) {
	now := time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC)
	started, err := applyTimerTransition(models.ScreenState{CurrentView: "screensaver"}, timerActionRequest{
		Action: "start",
		Payload: timerActionPayload{
			Mode: models.EventTimerModeStopwatch,
		},
	}, now)
	if err != nil {
		t.Fatalf("stopwatch start failed: %v", err)
	}
	if started.ActiveTimer.PulseEnabled || started.ActiveTimer.SoundEnabled {
		t.Fatalf("stopwatch must disable pulse and sound")
	}
	if _, err := applyTimerTransition(started, timerActionRequest{Action: "adjust", Payload: timerActionPayload{DeltaSec: 60}}, now.Add(time.Second)); err == nil {
		t.Fatalf("expected error adjusting stopwatch")
	}
}

func TestScreenSubscribersFanout150WithSlowConsumer(t *testing.T) {
	eventID := fmt.Sprintf("fanout-test-%d", time.Now().UnixNano())
	const total = 150
	subs := make([]chan models.ScreenStateEnvelope, total)
	for i := 0; i < total; i++ {
		subs[i] = addScreenSubscriber(eventID)
	}
	// Subscriber 0 never reads (slow consumer). Others drain concurrently.
	var wg sync.WaitGroup
	for i := 1; i < total; i++ {
		wg.Add(1)
		go func(ch chan models.ScreenStateEnvelope) {
			defer wg.Done()
			for range ch {
			}
		}(subs[i])
	}

	// Send more than buffer size to force eviction of slow subscriber 0.
	for n := 1; n <= screenSubscriberBuffer+5; n++ {
		notifyScreenSubscribers(eventID, wrapScreenState(models.ScreenState{
			CurrentView: "timer",
			Version:     int64(n),
		}, time.Now()))
	}

	// Removing already-evicted subscriber 0 must NOT panic (no double-close).
	removeScreenSubscriber(eventID, subs[0])
	for i := 1; i < total; i++ {
		removeScreenSubscriber(eventID, subs[i])
	}
	wg.Wait()
	if screenSubscriberKeyExists(eventID) {
		t.Fatalf("expected screenSubscribers[%q] to be cleaned up", eventID)
	}
}
