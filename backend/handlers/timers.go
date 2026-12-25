package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/user/go-expo-sample/backend/models"
	"github.com/user/go-expo-sample/backend/postgres"
	"github.com/user/go-expo-sample/backend/utils"
)

const (
	maxTimerPresets       = 20
	maxTimerTextLen       = 160
	maxTimerDurationSec   = 24 * 3600
	maxTimerAdjustSec     = 3600
	defaultPulseThreshold = 15
	defaultSoundVolume    = 0.75
)

var (
	errInvalidTimerAction = errors.New("invalid timer action")
)

type timerActionError struct {
	status int
	msg    string
}

func (e timerActionError) Error() string { return e.msg }

func isValidTimerMode(mode models.EventTimerMode) bool {
	switch mode {
	case models.EventTimerModeCountdown, models.EventTimerModeTargetTime, models.EventTimerModeStopwatch:
		return true
	default:
		return false
	}
}

func isValidTimerStyle(style models.EventTimerStyle) bool {
	switch style {
	case models.EventTimerStyleMinimal, models.EventTimerStyleGlass, models.EventTimerStyleNeon, models.EventTimerStyleBold:
		return true
	default:
		return false
	}
}

func clampString(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) > maxLen {
		return string(r[:maxLen])
	}
	return s
}

func normalizeTimerVolume(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func normalizePulseThreshold(v int) int {
	if v <= 0 {
		return defaultPulseThreshold
	}
	if v > 300 {
		return 300
	}
	return v
}

func validateTimerPreset(p *models.EventTimerPreset) error {
	p.Name = clampString(p.Name, 80)
	if p.Name == "" {
		return errors.New("preset name is required")
	}
	if !isValidTimerMode(p.Mode) {
		return errors.New("invalid timer mode")
	}
	if p.Style == "" {
		p.Style = models.EventTimerStyleMinimal
	}
	if !isValidTimerStyle(p.Style) {
		return errors.New("invalid timer style")
	}
	p.Kicker = clampString(p.Kicker, 60)
	p.Title = clampString(p.Title, maxTimerTextLen)
	p.Subtitle = clampString(p.Subtitle, maxTimerTextLen)
	p.FinishText = clampString(p.FinishText, maxTimerTextLen)
	p.PulseThresholdSec = normalizePulseThreshold(p.PulseThresholdSec)
	p.SoundVolume = normalizeTimerVolume(p.SoundVolume)
	if p.ID == "" {
		p.ID = utils.NewID()
	}
	switch p.Mode {
	case models.EventTimerModeCountdown:
		if p.DurationSec < 1 || p.DurationSec > maxTimerDurationSec {
			return errors.New("durationSec must be between 1 and 86400")
		}
	case models.EventTimerModeTargetTime:
		if _, _, err := parseClockHHMM(p.TargetTime); err != nil {
			return err
		}
	case models.EventTimerModeStopwatch:
		p.DurationSec = 0
		p.TargetTime = ""
	}
	return nil
}

func parseClockHHMM(raw string) (int, int, error) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 2 {
		return 0, 0, errors.New("targetTime must be HH:MM")
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil || h < 0 || h > 23 {
		return 0, 0, errors.New("targetTime hour must be 00..23")
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 0 || m > 59 {
		return 0, 0, errors.New("targetTime minute must be 00..59")
	}
	return h, m, nil
}

func resolveTargetEndsAt(targetHHMM, tzName string, now time.Time) (time.Time, string, error) {
	h, m, err := parseClockHHMM(targetHHMM)
	if err != nil {
		return time.Time{}, "", err
	}
	tz := strings.TrimSpace(tzName)
	loc := time.UTC
	if tz != "" {
		loaded, loadErr := time.LoadLocation(tz)
		if loadErr != nil {
			tz = "UTC"
		} else {
			loc = loaded
		}
	} else {
		tz = "UTC"
	}
	localNow := now.In(loc)
	target := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), h, m, 0, 0, loc)
	if !target.After(localNow) {
		target = target.Add(24 * time.Hour)
	}
	delta := target.Sub(now)
	if delta < time.Second || delta > maxTimerDurationSec*time.Second {
		return time.Time{}, "", errors.New("targetTime must be between 1s and 24h in the future")
	}
	return target.UTC(), tz, nil
}

type timerActionPayload struct {
	Mode              models.EventTimerMode  `json:"mode,omitempty"`
	Style             models.EventTimerStyle `json:"style,omitempty"`
	Kicker            *string                `json:"kicker,omitempty"`
	Title             *string                `json:"title,omitempty"`
	Subtitle          *string                `json:"subtitle,omitempty"`
	FinishText        *string                `json:"finishText,omitempty"`
	DurationSec       int                    `json:"durationSec,omitempty"`
	TargetTime        string                 `json:"targetTime,omitempty"`
	TimeZone          string                 `json:"timeZone,omitempty"`
	PulseEnabled      *bool                  `json:"pulseEnabled,omitempty"`
	PulseThresholdSec *int                   `json:"pulseThresholdSec,omitempty"`
	SoundEnabled      *bool                  `json:"soundEnabled,omitempty"`
	SoundVolume       *float64               `json:"soundVolume,omitempty"`
	DeltaSec          int                    `json:"deltaSec,omitempty"`
}

type timerActionRequest struct {
	Action          string             `json:"action"`
	ExpectedVersion *int64             `json:"expectedVersion,omitempty"`
	Payload         timerActionPayload `json:"payload"`
}

func applyTimerTransition(current models.ScreenState, req timerActionRequest, now time.Time) (models.ScreenState, error) {
	now = now.UTC()
	next := current
	if next.CurrentView == "" {
		next.CurrentView = "screensaver"
	}

	switch req.Action {
	case "start":
		p := req.Payload
		if !isValidTimerMode(p.Mode) {
			return current, timerActionError{http.StatusBadRequest, "invalid timer mode"}
		}
		style := p.Style
		if style == "" {
			style = models.EventTimerStyleMinimal
		}
		if !isValidTimerStyle(style) {
			return current, timerActionError{http.StatusBadRequest, "invalid timer style"}
		}

		// Preserve previous screen snapshot if we weren't already in timer view.
		if current.CurrentView != "timer" {
			next.PreviousState = &models.ScreenSnapshot{
				CurrentView:    current.CurrentView,
				CustomText:     current.CustomText,
				ShowWelcomeQR:  current.ShowWelcomeQR,
				ActiveModuleID: current.ActiveModuleID,
				ActiveSlide:    current.ActiveSlide,
			}
		}

		pulseEnabled := true
		if p.PulseEnabled != nil {
			pulseEnabled = *p.PulseEnabled
		}
		pulseThreshold := defaultPulseThreshold
		if p.PulseThresholdSec != nil {
			pulseThreshold = normalizePulseThreshold(*p.PulseThresholdSec)
		}
		soundEnabled := true
		if p.SoundEnabled != nil {
			soundEnabled = *p.SoundEnabled
		}
		soundVolume := defaultSoundVolume
		if p.SoundVolume != nil {
			soundVolume = normalizeTimerVolume(*p.SoundVolume)
		}

		t := &models.EventTimerState{
			ID:                utils.NewID(),
			Mode:              p.Mode,
			Status:            models.EventTimerStatusRunning,
			Style:             style,
			PulseEnabled:      pulseEnabled,
			PulseThresholdSec: pulseThreshold,
			SoundEnabled:      soundEnabled,
			SoundVolume:       soundVolume,
			StartedAt:         &now,
			UpdatedAt:         now,
		}
		if p.Kicker != nil {
			t.Kicker = clampString(*p.Kicker, 60)
		}
		if p.Title != nil {
			t.Title = clampString(*p.Title, maxTimerTextLen)
		}
		if p.Subtitle != nil {
			t.Subtitle = clampString(*p.Subtitle, maxTimerTextLen)
		}
		if p.FinishText != nil {
			t.FinishText = clampString(*p.FinishText, maxTimerTextLen)
		}

		switch p.Mode {
		case models.EventTimerModeCountdown:
			if p.DurationSec < 1 || p.DurationSec > maxTimerDurationSec {
				return current, timerActionError{http.StatusBadRequest, "durationSec must be between 1 and 86400"}
			}
			t.DurationSec = p.DurationSec
			t.InitialDurationMs = int64(p.DurationSec) * 1000
			endsAt := now.Add(time.Duration(p.DurationSec) * time.Second)
			t.EndsAt = &endsAt
		case models.EventTimerModeTargetTime:
			endsAt, tz, err := resolveTargetEndsAt(p.TargetTime, p.TimeZone, now)
			if err != nil {
				return current, timerActionError{http.StatusBadRequest, err.Error()}
			}
			t.TargetTime = fmt.Sprintf("%s", strings.TrimSpace(p.TargetTime))
			t.TimeZone = tz
			t.EndsAt = &endsAt
			t.InitialDurationMs = endsAt.Sub(now).Milliseconds()
		case models.EventTimerModeStopwatch:
			t.PulseEnabled = false
			t.SoundEnabled = false
		}

		next.CurrentView = "timer"
		next.ActiveTimer = t
		next.Version = current.Version + 1
		return next, nil

	case "pause":
		if current.ActiveTimer == nil {
			return current, timerActionError{http.StatusBadRequest, "no active timer"}
		}
		t := *current.ActiveTimer
		if t.Mode == models.EventTimerModeTargetTime {
			return current, timerActionError{http.StatusBadRequest, "pause is not supported for target_time mode"}
		}
		if t.EffectiveStatus(now) != models.EventTimerStatusRunning {
			return current, timerActionError{http.StatusBadRequest, "timer is not running"}
		}
		if t.Mode == models.EventTimerModeCountdown && t.EndsAt != nil {
			rem := t.EndsAt.Sub(now).Milliseconds()
			if rem < 0 {
				rem = 0
			}
			t.PausedMs = rem
		} else if t.Mode == models.EventTimerModeStopwatch && t.StartedAt != nil {
			el := now.Sub(*t.StartedAt).Milliseconds()
			if el < 0 {
				el = 0
			}
			t.PausedMs = el
		}
		t.StartedAt = nil
		t.EndsAt = nil
		t.Status = models.EventTimerStatusPaused
		t.UpdatedAt = now
		next.ActiveTimer = &t
		next.Version = current.Version + 1
		return next, nil

	case "resume":
		if current.ActiveTimer == nil {
			return current, timerActionError{http.StatusBadRequest, "no active timer"}
		}
		t := *current.ActiveTimer
		if t.Mode == models.EventTimerModeTargetTime {
			return current, timerActionError{http.StatusBadRequest, "resume is not supported for target_time mode"}
		}
		if t.EffectiveStatus(now) != models.EventTimerStatusPaused {
			return current, timerActionError{http.StatusBadRequest, "timer is not paused"}
		}
		t.StartedAt = &now
		if t.Mode == models.EventTimerModeCountdown {
			endsAt := now.Add(time.Duration(t.PausedMs) * time.Millisecond)
			t.EndsAt = &endsAt
		} else if t.Mode == models.EventTimerModeStopwatch {
			startedAt := now.Add(-time.Duration(t.PausedMs) * time.Millisecond)
			t.StartedAt = &startedAt
		}
		t.Status = models.EventTimerStatusRunning
		t.UpdatedAt = now
		next.ActiveTimer = &t
		next.Version = current.Version + 1
		return next, nil

	case "adjust":
		if current.ActiveTimer == nil {
			return current, timerActionError{http.StatusBadRequest, "no active timer"}
		}
		t := *current.ActiveTimer
		if t.Mode != models.EventTimerModeCountdown {
			return current, timerActionError{http.StatusBadRequest, "adjust is only supported for countdown mode"}
		}
		eff := t.EffectiveStatus(now)
		if eff != models.EventTimerStatusRunning && eff != models.EventTimerStatusPaused {
			return current, timerActionError{http.StatusBadRequest, "timer cannot be adjusted in current status"}
		}
		delta := req.Payload.DeltaSec
		if delta == 0 || delta < -maxTimerAdjustSec || delta > maxTimerAdjustSec {
			return current, timerActionError{http.StatusBadRequest, "deltaSec must be between -3600 and 3600 (non-zero)"}
		}
		deltaDur := time.Duration(delta) * time.Second
		if eff == models.EventTimerStatusRunning && t.EndsAt != nil {
			newEnds := t.EndsAt.Add(deltaDur)
			minEnds := now.Add(time.Second)
			if newEnds.Before(minEnds) {
				newEnds = minEnds
			}
			t.EndsAt = &newEnds
			remMs := newEnds.Sub(now).Milliseconds()
			if remMs > t.InitialDurationMs {
				t.InitialDurationMs = remMs
			}
		} else {
			newMs := t.PausedMs + deltaDur.Milliseconds()
			if newMs < 1000 {
				newMs = 1000
			}
			t.PausedMs = newMs
			if newMs > t.InitialDurationMs {
				t.InitialDurationMs = newMs
			}
		}
		t.UpdatedAt = now
		next.ActiveTimer = &t
		next.Version = current.Version + 1
		return next, nil

	case "update":
		if current.ActiveTimer == nil {
			return current, timerActionError{http.StatusBadRequest, "no active timer"}
		}
		t := *current.ActiveTimer
		p := req.Payload
		if p.Style != "" {
			if !isValidTimerStyle(p.Style) {
				return current, timerActionError{http.StatusBadRequest, "invalid timer style"}
			}
			t.Style = p.Style
		}
		if p.Kicker != nil {
			t.Kicker = clampString(*p.Kicker, 60)
		}
		if p.Title != nil {
			t.Title = clampString(*p.Title, maxTimerTextLen)
		}
		if p.Subtitle != nil {
			t.Subtitle = clampString(*p.Subtitle, maxTimerTextLen)
		}
		if p.FinishText != nil {
			t.FinishText = clampString(*p.FinishText, maxTimerTextLen)
		}
		if p.PulseEnabled != nil && t.Mode != models.EventTimerModeStopwatch {
			t.PulseEnabled = *p.PulseEnabled
		}
		if p.PulseThresholdSec != nil {
			t.PulseThresholdSec = normalizePulseThreshold(*p.PulseThresholdSec)
		}
		if p.SoundEnabled != nil && t.Mode != models.EventTimerModeStopwatch {
			t.SoundEnabled = *p.SoundEnabled
		}
		if p.SoundVolume != nil {
			t.SoundVolume = normalizeTimerVolume(*p.SoundVolume)
		}
		t.UpdatedAt = now
		next.ActiveTimer = &t
		next.Version = current.Version + 1
		return next, nil

	case "reset":
		if current.ActiveTimer == nil {
			next.Version = current.Version + 1
			return next, nil
		}
		t := *current.ActiveTimer
		t.Status = models.EventTimerStatusIdle
		t.StartedAt = nil
		t.EndsAt = nil
		if t.Mode == models.EventTimerModeStopwatch {
			t.PausedMs = 0
		} else {
			t.PausedMs = t.InitialDurationMs
		}
		t.UpdatedAt = now
		next.ActiveTimer = &t
		next.Version = current.Version + 1
		return next, nil

	case "dismiss":
		if current.PreviousState != nil {
			next.CurrentView = current.PreviousState.CurrentView
			next.CustomText = current.PreviousState.CustomText
			next.ShowWelcomeQR = current.PreviousState.ShowWelcomeQR
			next.ActiveModuleID = current.PreviousState.ActiveModuleID
			next.ActiveSlide = current.PreviousState.ActiveSlide
		} else if current.CurrentView == "timer" {
			next.CurrentView = "screensaver"
		}
		next.ActiveTimer = nil
		next.PreviousState = nil
		next.Version = current.Version + 1
		return next, nil

	default:
		return current, errInvalidTimerAction
	}
}

func (h *Handler) GetTimerPresets(w http.ResponseWriter, r *http.Request) {
	eventID, err := extractEventID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	event, err := h.deps.DB.GetEvent(r.Context(), eventID)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	presets := event.TimerPresets
	if presets == nil {
		presets = []models.EventTimerPreset{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(presets)
}

func (h *Handler) SaveTimerPresets(w http.ResponseWriter, r *http.Request) {
	eventID, err := extractEventID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var input []models.EventTimerPreset
	if err := decodeJSON(w, r, &input); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}
	if len(input) > maxTimerPresets {
		http.Error(w, fmt.Sprintf("maximum %d presets allowed", maxTimerPresets), http.StatusBadRequest)
		return
	}
	for i := range input {
		if err := validateTimerPreset(&input[i]); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	if input == nil {
		input = []models.EventTimerPreset{}
	}
	if err := h.deps.DB.SetTimerPresets(r.Context(), eventID, input); err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}
	invalidateEventCache(eventID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(input)
}

func (h *Handler) TimerAction(w http.ResponseWriter, r *http.Request) {
	eventID, err := extractEventID(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var req timerActionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeRequestError(w, err, http.StatusBadRequest)
		return
	}

	now := time.Now().UTC()
	var versionConflict bool
	next, err := h.deps.DB.MutateScreenState(r.Context(), eventID, func(current models.ScreenState) (models.ScreenState, error) {
		if req.ExpectedVersion != nil && current.Version != *req.ExpectedVersion {
			versionConflict = true
			return current, postgres.ErrConflict
		}
		return applyTimerTransition(current, req, now)
	})
	if versionConflict {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(wrapScreenState(next, now))
		return
	}
	if err != nil {
		var taErr timerActionError
		if errors.As(err, &taErr) {
			http.Error(w, taErr.msg, taErr.status)
			return
		}
		if errors.Is(err, errInvalidTimerAction) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, postgres.ErrNotFound) {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		writeRequestError(w, err, http.StatusInternalServerError)
		return
	}

	invalidateEventCache(eventID)
	h.broadcastScreenState(eventID, next, now)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(wrapScreenState(next, now))
}
