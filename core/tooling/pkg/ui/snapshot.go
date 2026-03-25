package ui

import "time"

// Snapshot represents the aggregate state for tooling UI.
// This follows the same pattern as core's pkg/runtime/ui/snapshot.go
type Snapshot struct {
	// Deployment state
	Phase       string              // Current deployment phase
	Status      string              // Status message
	Details     map[string]string   // Key-value details (app, org, region, etc)
	Progress    []ProgressEvent     // Progress event history
	Prompts     []PromptState       // Active prompts awaiting response

	// Auth status
	FlyAuth         AuthStatus
	CloudflareAuth  AuthStatus

	// System info
	GeneratedAt time.Time
	Environment string
	Profile     string
}

// ProgressEvent captures a deployment progress event.
type ProgressEvent struct {
	Timestamp time.Time
	Phase     string
	Message   string
	Level     string // "info", "success", "warning", "error"
}

// PromptState represents an active prompt awaiting user response.
type PromptState struct {
	ID       string
	Type     string // "browser_auth", "input", "confirm"
	Message  string
	URL      string // For browser auth prompts
	Created  time.Time
}

// AuthStatus captures authentication state for a provider.
type AuthStatus struct {
	Valid       bool
	User        string
	Organization string
	Details     map[string]string
	LastChecked time.Time
}

// InitialSnapshot returns a fresh snapshot for tooling startup.
func InitialSnapshot() Snapshot {
	return Snapshot{
		Phase:       "idle",
		Status:      "Ready",
		Details:     make(map[string]string),
		Progress:    []ProgressEvent{},
		Prompts:     []PromptState{},
		GeneratedAt: time.Now(),
		Environment: "tooling",
	}
}

// CloneSnapshot performs a deep copy of the snapshot.
// This follows core's immutable snapshot pattern.
func CloneSnapshot(src Snapshot) Snapshot {
	dst := src

	// Deep copy Details map
	if src.Details != nil {
		dst.Details = make(map[string]string, len(src.Details))
		for k, v := range src.Details {
			dst.Details[k] = v
		}
	}

	// Deep copy Progress slice
	if src.Progress != nil {
		dst.Progress = make([]ProgressEvent, len(src.Progress))
		copy(dst.Progress, src.Progress)
	}

	// Deep copy Prompts slice
	if src.Prompts != nil {
		dst.Prompts = make([]PromptState, len(src.Prompts))
		copy(dst.Prompts, src.Prompts)
	}

	// Deep copy auth details
	if src.FlyAuth.Details != nil {
		dst.FlyAuth.Details = make(map[string]string, len(src.FlyAuth.Details))
		for k, v := range src.FlyAuth.Details {
			dst.FlyAuth.Details[k] = v
		}
	}

	if src.CloudflareAuth.Details != nil {
		dst.CloudflareAuth.Details = make(map[string]string, len(src.CloudflareAuth.Details))
		for k, v := range src.CloudflareAuth.Details {
			dst.CloudflareAuth.Details[k] = v
		}
	}

	return dst
}
