package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"strings"

	corerender "github.com/joeblew999/infra/core/pkg/runtime/ui/render"
	coretmpl "github.com/joeblew999/infra/core/pkg/runtime/ui/templates/web"
	"github.com/joeblew999/infra/core/tooling/pkg/deployment"
)

// Server encapsulates the web GUI server with job orchestration.
type Server struct {
	store        *Store
	orchestrator *JobOrchestrator
	tmpl         *template.Template
}

// NewServer creates a new GUI server with job orchestration.
func NewServer(store *Store) *Server {
	deployer := deployment.NewService()
	orchestrator := NewJobOrchestrator(store, deployer)

	return &Server{
		store:        store,
		orchestrator: orchestrator,
	}
}

// Run starts the server and handles HTTP requests.
func (s *Server) Run(ctx context.Context, listener net.Listener) error {
	// Load core's templates
	tmpl, err := coretmpl.Parse()
	if err != nil {
		return fmt.Errorf("parse templates: %w", err)
	}
	s.tmpl = tmpl

	// Setup routes
	mux := http.NewServeMux()

	// Main page handler
	mux.HandleFunc("/", s.handleIndex)

	// SSE live updates endpoint
	mux.HandleFunc("/live", s.handleLive(ctx))

	// API endpoints
	mux.HandleFunc("/api/status", s.handleAPIStatus)
	mux.HandleFunc("/api/auth/reload", s.handleAuthReload)
	mux.HandleFunc("/api/deploy/start", s.handleDeployStart(ctx))
	mux.HandleFunc("/api/jobs/", s.handleJobStatus)
	mux.HandleFunc("/api/jobs", s.handleJobsList)

	// Serve
	server := &http.Server{
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		server.Close()
	}()

	return server.Serve(listener)
}

// handleIndex serves the main GUI page.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Get tooling snapshot and convert to core format
	toolingSnap := s.store.Snapshot()
	coreSnap := toolingSnap.ToCore()

	// Create view model using core's renderer
	model := corerender.NewViewModel("Tooling GUI", coreSnap, "overview", true)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.Execute(w, model); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// handleLive streams real-time updates via SSE.
func (s *Server) handleLive(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		// Subscribe to store updates
		snapshots, cancel := s.store.Subscribe()
		defer cancel()

		for {
			select {
			case <-r.Context().Done():
				return
			case <-ctx.Done():
				return
			case snap := <-snapshots:
				// Convert to core snapshot
				coreSnap := snap.ToCore()

				// Create view model
				model := corerender.NewViewModel("Tooling GUI", coreSnap, "overview", true)

				// Render the core_page template to HTML
				var buf bytes.Buffer
				if err := s.tmpl.ExecuteTemplate(&buf, "core_page", model); err != nil {
					continue
				}

				// Send as Datastar patch event
				// Format: fragments <selector> <mode>\n<html>\n
				patchData := fmt.Sprintf("fragments #core-page morph\n%s", buf.String())
				_, _ = fmt.Fprintf(w, "event: datastar-patch-elements\ndata: %s\n\n", patchData)
				flusher.Flush()
			}
		}
	}
}

// handleAPIStatus returns the current snapshot as JSON.
func (s *Server) handleAPIStatus(w http.ResponseWriter, r *http.Request) {
	snap := s.store.Snapshot()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(snap)
}

// handleDeployStart starts an async deployment job.
func (s *Server) handleDeployStart(ctx context.Context) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse JSON body
		var req DeploymentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("invalid JSON: %v", err), http.StatusBadRequest)
			return
		}

		// Validate required fields
		if req.AppName == "" {
			http.Error(w, "app_name is required", http.StatusBadRequest)
			return
		}
		if req.OrgSlug == "" {
			http.Error(w, "org_slug is required", http.StatusBadRequest)
			return
		}
		if req.Region == "" {
			http.Error(w, "region is required", http.StatusBadRequest)
			return
		}

		// Start async deployment
		jobID, err := s.orchestrator.StartDeployment(ctx, req)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to start deployment: %v", err), http.StatusInternalServerError)
			return
		}

		// Return job ID
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{
			"job_id": jobID,
			"status": "started",
		})
	}
}

// handleJobStatus returns the status of a specific job.
func (s *Server) handleJobStatus(w http.ResponseWriter, r *http.Request) {
	// Extract job ID from path: /api/jobs/{id}
	path := strings.TrimPrefix(r.URL.Path, "/api/jobs/")
	jobID := strings.TrimSuffix(path, "/")

	if jobID == "" {
		http.Error(w, "job ID required", http.StatusBadRequest)
		return
	}

	job, ok := s.orchestrator.GetJob(jobID)
	if !ok {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}

// handleJobsList returns all jobs.
func (s *Server) handleJobsList(w http.ResponseWriter, r *http.Request) {
	jobs := s.orchestrator.ListJobs()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jobs)
}

// handleAuthReload reloads auth state from disk and returns updated snapshot.
// This allows CLI changes (go run . auth fly) to be reflected in the GUI.
func (s *Server) handleAuthReload(w http.ResponseWriter, r *http.Request) {
	// Reload auth from disk
	if err := s.store.ReloadAuthFromDisk(); err != nil {
		http.Error(w, fmt.Sprintf("failed to reload auth: %v", err), http.StatusInternalServerError)
		return
	}

	// Return updated snapshot
	snap := s.store.Snapshot()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(snap)
}

// RunServer starts the tooling web GUI server.
// This reuses core's template system and Datastar integration!
func RunServer(ctx context.Context, listener net.Listener, store *Store) error {
	srv := NewServer(store)
	return srv.Run(ctx, listener)
}
