package models

import (
	"time"
)

type ModuleType string

const (
	ModuleTypeForm          ModuleType = "form"
	ModuleTypeQuiz          ModuleType = "quiz"
	ModuleTypeWrongPictures ModuleType = "wrong_pictures"
	ModuleTypeSimpleQuiz    ModuleType = "simple_quiz"
	ModuleTypeTeams         ModuleType = "teams"
)

type ModuleInputBinding struct {
	TargetKey  string `json:"targetKey"`
	SourceType string `json:"sourceType"`
	SourceKey  string `json:"sourceKey,omitempty"`
	Required   bool   `json:"required"`
}

type ModuleOutputDefinition struct {
	Key       string `json:"key"`
	Scope     string `json:"scope"`
	ValueType string `json:"valueType"`
	Persist   bool   `json:"persist"`
}

type ActivationRule struct {
	Type           string `json:"type"`
	SourceModuleID string `json:"sourceModuleId,omitempty"`
	Key            string `json:"key,omitempty"`
	Operator       string `json:"operator,omitempty"`
	Value          any    `json:"value,omitempty"`
}

type Module struct {
	ID              string                   `json:"id"`
	Type            ModuleType               `json:"type"`
	IsActive        bool                     `json:"isActive"`
	Name            string                   `json:"name"`
	Data            map[string]any           `json:"data"`
	Inputs          []ModuleInputBinding     `json:"inputs,omitempty"`
	Outputs         []ModuleOutputDefinition `json:"outputs,omitempty"`
	ActivationRules []ActivationRule         `json:"activationRules,omitempty"`
}

const (
	EventKindEvent     = "event"
	EventKindQuickGame = "quick_game"

	TemplateVisibilityPublic  = "public"
	TemplateVisibilityPrivate = "private"
)

type Template struct {
	ID          string              `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	ModuleType  ModuleType          `json:"moduleType"`
	Data        map[string]any      `json:"data"`
	OwnerUserID string              `json:"ownerUserId,omitempty"`
	Visibility  string              `json:"visibility,omitempty"`
	SoloConfig  *TemplateSoloConfig `json:"soloConfig,omitempty"`
	CreatedAt   time.Time           `json:"createdAt"`
}

type ScreensaverConfig struct {
	ImageID  string `json:"imageId"`
	ImageURL string `json:"imageUrl"`
}

type CanvasElement struct {
	ID         string  `json:"id"`
	Type       string  `json:"type"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
	Content    string  `json:"content"`
	Color      string  `json:"color"`
	FontSize   int     `json:"fontSize"`
	TextAlign  string  `json:"textAlign"`
	FontWeight string  `json:"fontWeight"`
}

type Slide struct {
	ID              string          `json:"id"`
	Type            string          `json:"type"`
	Name            string          `json:"name"`
	BackgroundColor string          `json:"backgroundColor"`
	BackgroundImage string          `json:"backgroundImage"`
	Elements        []CanvasElement `json:"elements"`
}

type EventTimerMode string

const (
	EventTimerModeCountdown  EventTimerMode = "countdown"
	EventTimerModeTargetTime EventTimerMode = "target_time"
	EventTimerModeStopwatch  EventTimerMode = "stopwatch"
)

type EventTimerStatus string

const (
	EventTimerStatusIdle     EventTimerStatus = "idle"
	EventTimerStatusRunning  EventTimerStatus = "running"
	EventTimerStatusPaused   EventTimerStatus = "paused"
	EventTimerStatusFinished EventTimerStatus = "finished"
)

type EventTimerStyle string

const (
	EventTimerStyleMinimal EventTimerStyle = "minimal"
	EventTimerStyleGlass   EventTimerStyle = "glass"
	EventTimerStyleNeon    EventTimerStyle = "neon"
	EventTimerStyleBold    EventTimerStyle = "bold"
)

type EventTimerState struct {
	ID                string           `json:"id"`
	Mode              EventTimerMode   `json:"mode"`
	Status            EventTimerStatus `json:"status"`
	Style             EventTimerStyle  `json:"style"`
	Kicker            string           `json:"kicker,omitempty"`
	Title             string           `json:"title,omitempty"`
	Subtitle          string           `json:"subtitle,omitempty"`
	FinishText        string           `json:"finishText,omitempty"`
	DurationSec       int              `json:"durationSec,omitempty"`
	InitialDurationMs int64            `json:"initialDurationMs,omitempty"`
	TargetTime        string           `json:"targetTime,omitempty"`
	TimeZone          string           `json:"timeZone,omitempty"`
	StartedAt         *time.Time       `json:"startedAt,omitempty"`
	EndsAt            *time.Time       `json:"endsAt,omitempty"`
	PausedMs          int64            `json:"pausedMs,omitempty"`
	PulseEnabled      bool             `json:"pulseEnabled"`
	PulseThresholdSec int              `json:"pulseThresholdSec"`
	SoundEnabled      bool             `json:"soundEnabled"`
	SoundVolume       float64          `json:"soundVolume"`
	UpdatedAt         time.Time        `json:"updatedAt"`
}

func (t *EventTimerState) EffectiveStatus(now time.Time) EventTimerStatus {
	if t == nil {
		return EventTimerStatusIdle
	}
	if t.Status == EventTimerStatusRunning && t.Mode != EventTimerModeStopwatch && t.EndsAt != nil && !now.Before(*t.EndsAt) {
		return EventTimerStatusFinished
	}
	return t.Status
}

type EventTimerPreset struct {
	ID                string          `json:"id"`
	Name              string          `json:"name"`
	Mode              EventTimerMode  `json:"mode"`
	Style             EventTimerStyle `json:"style"`
	Kicker            string          `json:"kicker,omitempty"`
	Title             string          `json:"title,omitempty"`
	Subtitle          string          `json:"subtitle,omitempty"`
	FinishText        string          `json:"finishText,omitempty"`
	DurationSec       int             `json:"durationSec,omitempty"`
	TargetTime        string          `json:"targetTime,omitempty"`
	PulseEnabled      bool            `json:"pulseEnabled"`
	PulseThresholdSec int             `json:"pulseThresholdSec"`
	SoundEnabled      bool            `json:"soundEnabled"`
	SoundVolume       float64         `json:"soundVolume"`
}

type ScreenSnapshot struct {
	CurrentView    string `json:"currentView"`
	CustomText     string `json:"customText,omitempty"`
	ShowWelcomeQR  bool   `json:"showWelcomeQR,omitempty"`
	ActiveModuleID string `json:"activeModuleId,omitempty"`
	ActiveSlide    *Slide `json:"activeSlide,omitempty"`
}

type ScreenState struct {
	CurrentView    string           `json:"currentView"`
	CustomText     string           `json:"customText"`
	ShowWelcomeQR  bool             `json:"showWelcomeQR"`
	ActiveModuleID string           `json:"activeModuleId"`
	ActiveSlide    *Slide           `json:"activeSlide"`
	Version        int64            `json:"version,omitempty"`
	ActiveTimer    *EventTimerState `json:"activeTimer,omitempty"`
	PreviousState  *ScreenSnapshot  `json:"previousState,omitempty"`
}

// ScreenStateEnvelope adds transient serverNow to HTTP/SSE/WS responses without
// persisting it inside events.screen_state JSONB.
type ScreenStateEnvelope struct {
	ScreenState
	ServerNow string `json:"serverNow,omitempty"`
}

type ParticipantPolicy struct {
	IdentityMode      string   `json:"identityMode"`
	RequiredFields    []string `json:"requiredFields"`
	DedupeStrategy    string   `json:"dedupeStrategy"`
	ReconnectStrategy string   `json:"reconnectStrategy"`
}

type EventScoringPolicy struct {
	Aggregation     string             `json:"aggregation"`
	ModuleWeights   map[string]float64 `json:"moduleWeights"`
	RankingScope    string             `json:"rankingScope"`
	TieBreakerRules []string           `json:"tieBreakerRules"`
}

type Event struct {
	ID                string              `json:"id"`
	Pin               string              `json:"pin,omitempty"`
	Kind              string              `json:"kind,omitempty"`
	OwnerUserID       string              `json:"ownerUserId,omitempty"`
	SourceTemplateID  string              `json:"sourceTemplateId,omitempty"`
	Name              string              `json:"name"`
	Description       string              `json:"description"`
	Language          string              `json:"language"`
	IsActive          bool                `json:"isActive"`
	CreatedAt         time.Time           `json:"createdAt"`
	Modules           []Module            `json:"modules"`
	ScreensaverConfig *ScreensaverConfig  `json:"screensaverConfig"`
	ScreenState       *ScreenState        `json:"screenState"`
	Slides            []Slide             `json:"slides"`
	TimerPresets      []EventTimerPreset  `json:"timerPresets,omitempty"`
	ParticipantPolicy *ParticipantPolicy  `json:"participantPolicy,omitempty"`
	ScoringPolicy     *EventScoringPolicy `json:"scoringPolicy,omitempty"`
}
