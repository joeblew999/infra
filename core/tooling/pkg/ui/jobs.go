package ui

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/joeblew999/infra/core/tooling/pkg/deployment"
	"github.com/joeblew999/infra/core/tooling/pkg/types"
)

// JobStatus represents the current state of an async job.
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
)

// Job represents an async operation (like deployment).
type Job struct {
	ID        string
	Type      string
	Status    JobStatus
	CreatedAt time.Time
	StartedAt *time.Time
	FinishedAt *time.Time
	Error     error
	Result    interface{}
}

// JobOrchestrator manages async job execution.
// It runs jobs in the background and updates the Store with progress.
type JobOrchestrator struct {
	mu       sync.RWMutex
	jobs     map[string]*Job
	nextID   int
	store    *Store
	deployer *deployment.Service
}

// NewJobOrchestrator creates a new job orchestrator.
func NewJobOrchestrator(store *Store, deployer *deployment.Service) *JobOrchestrator {
	return &JobOrchestrator{
		jobs:     make(map[string]*Job),
		store:    store,
		deployer: deployer,
	}
}

// GetJob retrieves a job by ID.
func (o *JobOrchestrator) GetJob(id string) (*Job, bool) {
	o.mu.RLock()
	defer o.mu.RUnlock()
	job, ok := o.jobs[id]
	return job, ok
}

// ListJobs returns all jobs (most recent first).
func (o *JobOrchestrator) ListJobs() []*Job {
	o.mu.RLock()
	defer o.mu.RUnlock()

	jobs := make([]*Job, 0, len(o.jobs))
	for _, job := range o.jobs {
		jobs = append(jobs, job)
	}

	// Sort by created time descending
	for i := 0; i < len(jobs)-1; i++ {
		for j := i + 1; j < len(jobs); j++ {
			if jobs[j].CreatedAt.After(jobs[i].CreatedAt) {
				jobs[i], jobs[j] = jobs[j], jobs[i]
			}
		}
	}

	return jobs
}

// StartDeployment launches an async deployment job.
func (o *JobOrchestrator) StartDeployment(ctx context.Context, req DeploymentRequest) (string, error) {
	o.mu.Lock()
	o.nextID++
	jobID := fmt.Sprintf("deploy-%d", o.nextID)

	job := &Job{
		ID:        jobID,
		Type:      "deployment",
		Status:    JobStatusPending,
		CreatedAt: time.Now(),
	}
	o.jobs[jobID] = job
	o.mu.Unlock()

	// Update store to show deployment starting
	o.store.UpdateDeploymentPhase("starting", fmt.Sprintf("Deployment %s queued", jobID))

	// Launch async deployment
	go o.runDeployment(ctx, jobID, req)

	return jobID, nil
}

// runDeployment executes a deployment job in the background.
func (o *JobOrchestrator) runDeployment(ctx context.Context, jobID string, req DeploymentRequest) {
	// Mark job as running
	o.mu.Lock()
	job := o.jobs[jobID]
	now := time.Now()
	job.Status = JobStatusRunning
	job.StartedAt = &now
	o.mu.Unlock()

	// Create emitter that updates our store
	emitter := NewDeploymentEmitter(o.store, ctx)

	// Build deployment options
	deployOpts := deployment.DeployOptions{
		ProfileOverride: req.Profile,
		RepoRoot:        req.RepoRoot,
		CoreDir:         req.CoreDir,
		Timeout:         30 * time.Minute,
		DeployRequest: types.DeployRequest{
			AppName:   req.AppName,
			OrgSlug:   req.OrgSlug,
			Region:    req.Region,
			NoBrowser: true, // Server mode - no browser popups
			Stdin:     nil,
			Stdout:    nil,
			Stderr:    nil,
		},
		Emitter:  emitter,
		Prompter: nil, // TODO: Add GUI-based prompter for interactive auth
	}

	// Launch deployment using the service's Launch method
	adapter, resultCh, errCh := o.deployer.Launch(ctx, deployOpts)
	defer adapter.Close()

	// Wait for completion
	select {
	case result := <-resultCh:
		// Success
		o.mu.Lock()
		finishedAt := time.Now()
		job.Status = JobStatusCompleted
		job.FinishedAt = &finishedAt
		job.Result = result
		o.mu.Unlock()

		o.store.UpdateDeploymentPhase("completed", fmt.Sprintf("✅ Deployment %s succeeded", jobID))

	case err := <-errCh:
		// Failure
		o.mu.Lock()
		finishedAt := time.Now()
		job.Status = JobStatusFailed
		job.FinishedAt = &finishedAt
		job.Error = err
		o.mu.Unlock()

		o.store.UpdateDeploymentPhase("failed", fmt.Sprintf("❌ Deployment %s failed: %v", jobID, err))

	case <-ctx.Done():
		// Cancelled
		o.mu.Lock()
		finishedAt := time.Now()
		job.Status = JobStatusFailed
		job.FinishedAt = &finishedAt
		job.Error = ctx.Err()
		o.mu.Unlock()

		o.store.UpdateDeploymentPhase("cancelled", fmt.Sprintf("Deployment %s cancelled", jobID))
	}
}

// DeploymentRequest is the HTTP request body for starting a deployment.
type DeploymentRequest struct {
	AppName  string `json:"app_name"`
	OrgSlug  string `json:"org_slug"`
	Region   string `json:"region"`
	Profile  string `json:"profile,omitempty"`
	RepoRoot string `json:"repo_root,omitempty"`
	CoreDir  string `json:"core_dir,omitempty"`
}
