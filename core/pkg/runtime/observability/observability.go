package observability

import shared "github.com/joeblew999/infra/core/pkg/shared/observability"

// Re-export shared observability types and functions for runtime convenience.

// Event types
type (
	Event     = shared.Event
	EventType = shared.EventType
	Severity  = shared.Severity
)

// Event type constants
const (
	EventTypeStarted       = shared.EventTypeStarted
	EventTypeStopped       = shared.EventTypeStopped
	EventTypeCrashed       = shared.EventTypeCrashed
	EventTypeRestarted     = shared.EventTypeRestarted
	EventTypeHealthy       = shared.EventTypeHealthy
	EventTypeUnhealthy     = shared.EventTypeUnhealthy
	EventTypeStatusChanged = shared.EventTypeStatusChanged
	EventTypeLog           = shared.EventTypeLog
)

// Severity constants
const (
	SeverityDebug   = shared.SeverityDebug
	SeverityInfo    = shared.SeverityInfo
	SeverityWarning = shared.SeverityWarning
	SeverityError   = shared.SeverityError
)

// Consumer for subscribing to events
type Consumer = shared.Consumer

// Adapter for publishing events
type Adapter = shared.Adapter

// Config for adapter
type Config = shared.Config

// Functions
var (
	NewConsumer     = shared.NewConsumer
	NewAdapter      = shared.NewAdapter
	SubjectPattern  = shared.SubjectPattern
	AllEvents       = shared.AllEvents
	ForProcess      = shared.ForProcess
	ForEventType    = shared.ForEventType
	ForProcessAndType = shared.ForProcessAndType
)
