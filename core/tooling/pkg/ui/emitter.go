package ui

import (
	"context"

	"github.com/joeblew999/infra/core/tooling/pkg/deployment"
)

// DeploymentEmitter implements deployment.ProgressEmitter and updates the UI store.
// This bridges the deployment system with the reactive UI.
type DeploymentEmitter struct {
	store *Store
	ctx   context.Context
}

// NewDeploymentEmitter creates a new deployment emitter for the store.
func NewDeploymentEmitter(store *Store, ctx context.Context) *DeploymentEmitter {
	return &DeploymentEmitter{
		store: store,
		ctx:   ctx,
	}
}

// Emit implements deployment.ProgressEmitter.
func (e *DeploymentEmitter) Emit(evt deployment.ProgressEvent) {
	// Map deployment phases to UI state
	var level string
	switch evt.Phase {
	case deployment.PhaseFailed:
		level = "error"
	case deployment.PhaseSucceeded:
		level = "success"
	default:
		level = "info"
	}

	// Update store with progress
	e.store.AddProgressEvent(string(evt.Phase), evt.Message, level)
	e.store.UpdateDeploymentPhase(string(evt.Phase), evt.Message)

	// Update details from event
	for key, value := range evt.Details {
		e.store.SetDetail(key, value)
	}

	// Update auth status if present
	if evt.Phase == deployment.PhaseFlyAuthCompleted {
		if user, ok := evt.Details["user"]; ok {
			org := evt.Details["org"]
			e.store.UpdateFlyAuth(true, user, org)
		}
	}

	if evt.Phase == deployment.PhaseCloudflareComplete {
		if user, ok := evt.Details["user"]; ok {
			e.store.UpdateCloudflareAuth(true, user, evt.Details)
		}
	}
}

// PromptEmitter handles prompts during deployment and updates the UI store.
type PromptEmitter struct {
	store *Store
	ctx   context.Context
}

// NewPromptEmitter creates a prompt emitter for the store.
func (s *Store) NewPromptEmitter() *PromptEmitter {
	return &PromptEmitter{
		store: s,
		ctx:   context.Background(),
	}
}

// Prompt adds a prompt to the UI and waits for user response.
// This is NOT YET implemented - prompts need to be handled via web UI.
func (p *PromptEmitter) Prompt(ctx context.Context, message string) (string, error) {
	// TODO: Implement prompt response handling via web UI
	// For now, just add to store so UI shows it
	p.store.AddPrompt("prompt-"+message, "input", message, "")
	return "", nil
}

// PromptYesNo adds a yes/no prompt to the UI.
func (p *PromptEmitter) PromptYesNo(ctx context.Context, message string) (bool, error) {
	// TODO: Implement via web UI
	p.store.AddPrompt("confirm-"+message, "confirm", message, "")
	return false, nil
}

// OpenBrowser adds a browser auth prompt to the UI.
func (p *PromptEmitter) OpenBrowser(url string) error {
	// Add to prompts so UI shows it
	p.store.AddPrompt("browser-"+url, "browser_auth", "Authentication required", url)
	return nil
}

// Status updates the status message.
func (p *PromptEmitter) Status(message string) {
	p.store.UpdateDeploymentPhase("status", message)
}
