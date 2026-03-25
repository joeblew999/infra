package ui

import (
	"context"
	"sync"
	"time"

	"github.com/joeblew999/infra/core/tooling/pkg/cloudflare"
	"github.com/joeblew999/infra/core/tooling/pkg/fly"
)

// Store maintains reactive state for tooling UI.
// This follows the same pattern as core's pkg/runtime/ui/live/store.go
type Store struct {
	mu       sync.RWMutex
	snapshot Snapshot

	subs   map[int]chan Snapshot
	nextID int
}

// NewStore constructs a store with an initial snapshot.
func NewStore(initial Snapshot) *Store {
	return &Store{
		snapshot: CloneSnapshot(initial),
		subs:     make(map[int]chan Snapshot),
	}
}

// Snapshot returns a cloned snapshot suitable for read-only consumers.
func (s *Store) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return CloneSnapshot(s.snapshot)
}

// Subscribe registers a listener for snapshot updates.
// The returned cancel function must be called to release resources.
func (s *Store) Subscribe() (<-chan Snapshot, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan Snapshot, 1)
	ch <- CloneSnapshot(s.snapshot)

	id := s.nextID
	s.nextID++
	s.subs[id] = ch

	cancel := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if sub, ok := s.subs[id]; ok {
			delete(s.subs, id)
			close(sub)
		}
	}
	return ch, cancel
}

// Update applies a mutation function to the snapshot and notifies subscribers.
func (s *Store) Update(fn func(*Snapshot)) {
	s.mu.Lock()
	next := CloneSnapshot(s.snapshot)
	fn(&next)
	s.snapshot = next

	subs := make([]chan Snapshot, 0, len(s.subs))
	for _, ch := range s.subs {
		subs = append(subs, ch)
	}
	s.mu.Unlock()

	// Broadcast to all subscribers (non-blocking)
	for _, ch := range subs {
		select {
		case ch <- CloneSnapshot(next):
		default:
			// Drop if subscriber is slow
		}
	}
}

// UpdateDeploymentPhase updates the deployment phase and status.
func (s *Store) UpdateDeploymentPhase(phase, status string) {
	s.Update(func(snap *Snapshot) {
		snap.Phase = phase
		snap.Status = status
		snap.GeneratedAt = time.Now()
	})
}

// AddProgressEvent appends a progress event to the history.
func (s *Store) AddProgressEvent(phase, message, level string) {
	s.Update(func(snap *Snapshot) {
		event := ProgressEvent{
			Timestamp: time.Now(),
			Phase:     phase,
			Message:   message,
			Level:     level,
		}
		snap.Progress = append(snap.Progress, event)
		snap.GeneratedAt = time.Now()
	})
}

// SetDetail sets a key-value detail (app name, region, etc).
func (s *Store) SetDetail(key, value string) {
	s.Update(func(snap *Snapshot) {
		if snap.Details == nil {
			snap.Details = make(map[string]string)
		}
		snap.Details[key] = value
		snap.GeneratedAt = time.Now()
	})
}

// AddPrompt adds an active prompt awaiting user response.
func (s *Store) AddPrompt(id, promptType, message, url string) {
	s.Update(func(snap *Snapshot) {
		prompt := PromptState{
			ID:      id,
			Type:    promptType,
			Message: message,
			URL:     url,
			Created: time.Now(),
		}
		snap.Prompts = append(snap.Prompts, prompt)
		snap.GeneratedAt = time.Now()
	})
}

// RemovePrompt removes a prompt by ID.
func (s *Store) RemovePrompt(id string) {
	s.Update(func(snap *Snapshot) {
		filtered := make([]PromptState, 0, len(snap.Prompts))
		for _, p := range snap.Prompts {
			if p.ID != id {
				filtered = append(filtered, p)
			}
		}
		snap.Prompts = filtered
		snap.GeneratedAt = time.Now()
	})
}

// UpdateFlyAuth updates Fly authentication status.
func (s *Store) UpdateFlyAuth(valid bool, user, org string) {
	s.Update(func(snap *Snapshot) {
		snap.FlyAuth = AuthStatus{
			Valid:        valid,
			User:         user,
			Organization: org,
			LastChecked:  time.Now(),
		}
		snap.GeneratedAt = time.Now()
	})
}

// UpdateCloudflareAuth updates Cloudflare authentication status.
func (s *Store) UpdateCloudflareAuth(valid bool, user string, details map[string]string) {
	s.Update(func(snap *Snapshot) {
		snap.CloudflareAuth = AuthStatus{
			Valid:       valid,
			User:        user,
			Details:     details,
			LastChecked: time.Now(),
		}
		snap.GeneratedAt = time.Now()
	})
}

// Reset resets the store to initial state.
func (s *Store) Reset() {
	s.Update(func(snap *Snapshot) {
		*snap = InitialSnapshot()
	})
}

// StartDeploymentWatcher watches a deployment and updates the store.
// This integrates with pkg/deployment's ProgressEmitter pattern.
func (s *Store) StartDeploymentWatcher(ctx context.Context) *DeploymentEmitter {
	return &DeploymentEmitter{
		store: s,
		ctx:   ctx,
	}
}

// ReloadAuthFromDisk reads current auth state from disk and updates the store.
// This allows CLI changes to be reflected in the GUI after calling /api/auth/reload.
func (s *Store) ReloadAuthFromDisk() error {
	// Try to load Fly settings
	if flySettings, err := fly.LoadSettings(); err == nil {
		// Check if token exists and is valid
		if flyToken, tokenErr := fly.LoadToken(""); tokenErr == nil && flyToken != "" {
			s.UpdateFlyAuth(true, "", flySettings.OrgSlug)
			s.SetDetail("fly_org", flySettings.OrgSlug)
			s.SetDetail("fly_region", flySettings.RegionCode)
		} else {
			s.UpdateFlyAuth(false, "", "")
		}
	} else {
		s.UpdateFlyAuth(false, "", "")
	}

	// Try to load Cloudflare settings
	if cfSettings, err := cloudflare.LoadSettings(); err == nil {
		// Check if token exists and is valid
		if cfToken, tokenErr := cloudflare.LoadToken(""); tokenErr == nil && cfToken != "" {
			details := map[string]string{
				"account_id": cfSettings.AccountID,
				"zone_name":  cfSettings.ZoneName,
			}
			s.UpdateCloudflareAuth(true, "", details)
			s.SetDetail("cf_account", cfSettings.AccountID)
			s.SetDetail("cf_zone", cfSettings.ZoneName)
		} else {
			s.UpdateCloudflareAuth(false, "", nil)
		}
	} else {
		s.UpdateCloudflareAuth(false, "", nil)
	}

	return nil
}
