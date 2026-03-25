package ui

import "encoding/json"

// TestManifest provides structured test expectations that can be consumed by browser tests.
// This prevents drift between testdata.go and Playwright tests.
type TestManifest struct {
	ExpectedServices []ExpectedService `json:"expected_services"`
	ExpectedMetrics  []ExpectedMetric  `json:"expected_metrics"`
	ExpectedNav      []string          `json:"expected_nav"`
}

type ExpectedService struct {
	ID          string   `json:"id"`
	Status      string   `json:"status"` // RUNNING, READY, etc (uppercase in UI)
	Health      string   `json:"health"` // HEALTHY, INITIALISING, etc
	Ports       []string `json:"ports"`
	Description string   `json:"description"`
}

type ExpectedMetric struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// GetTestManifest returns structured expectations from LoadTestSnapshot().
// Browser tests can fetch this at /api/test-manifest to verify UI correctness.
func GetTestManifest() TestManifest {
	snap := LoadTestSnapshot()

	// Convert services to expectations (uppercase status/health to match UI rendering)
	services := make([]ExpectedService, len(snap.Services))
	for i, svc := range snap.Services {
		services[i] = ExpectedService{
			ID:          svc.ID,
			Status:      toUpperStatus(svc.Status), // Convert "running" -> "RUNNING"
			Health:      toUpperStatus(svc.Health), // Convert "healthy" -> "HEALTHY"
			Ports:       svc.Ports,
			Description: svc.Description,
		}
	}

	// Convert metrics
	metrics := make([]ExpectedMetric, len(snap.Metrics))
	for i, m := range snap.Metrics {
		metrics[i] = ExpectedMetric{
			Label: m.Label,
			Value: m.Value,
		}
	}

	// Extract nav titles
	nav := make([]string, len(snap.Navigation))
	for i, item := range snap.Navigation {
		nav[i] = item.Title
	}

	return TestManifest{
		ExpectedServices: services,
		ExpectedMetrics:  metrics,
		ExpectedNav:      nav,
	}
}

// GetTestManifestJSON returns JSON-encoded test manifest.
func GetTestManifestJSON() ([]byte, error) {
	manifest := GetTestManifest()
	return json.MarshalIndent(manifest, "", "  ")
}

// toUpperStatus converts status strings to UI display format.
// UI renders "RUNNING", "READY", "HEALTHY" etc in uppercase badges.
func toUpperStatus(s string) string {
	// Map lowercase status values to their uppercase UI equivalents
	switch s {
	case "running":
		return "RUNNING"
	case "ready":
		return "READY"
	case "healthy":
		return "HEALTHY"
	case "initialising":
		return "INITIALISING"
	default:
		// Fallback: just uppercase it
		return s
	}
}
