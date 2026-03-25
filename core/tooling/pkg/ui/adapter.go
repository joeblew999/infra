package ui

import (
	"fmt"

	coreui "github.com/joeblew999/infra/core/pkg/runtime/ui"
)

// ToCore converts a tooling Snapshot to a core UI Snapshot.
// This allows us to reuse core's templates and web server!
func (snap Snapshot) ToCore() coreui.Snapshot {
	// Create core snapshot
	core := coreui.Snapshot{
		Environment: "tooling",
		DataDir:     "",
		GeneratedAt: snap.GeneratedAt,
		Build: coreui.BuildInfo{
			Version:   "dev",
			Revision:  "tooling",
			BuildTime: snap.GeneratedAt.Format("2006-01-02"),
			Dirty:     false,
		},
	}

	// Convert progress events to core's event log format
	core.Events = make([]coreui.EventLog, len(snap.Progress))
	for i, evt := range snap.Progress {
		core.Events[i] = coreui.EventLog{
			Timestamp: evt.Timestamp.Format("15:04:05"),
			Message:   evt.Message,
			Level:     evt.Level,
		}
	}

	// Create deployment status card
	statusCard := coreui.ServiceCard{
		ID:          "deployment",
		Status:      snap.Phase,
		Command:     snap.Status,
		Ports:       []string{},
		Health:      "—",
		LastEvent:   "",
		Description: "Deployment workflow",
	}

	// Add auth status cards
	flyCard := coreui.ServiceCard{
		ID:          "fly-auth",
		Status:      boolToStatus(snap.FlyAuth.Valid),
		Command:     snap.FlyAuth.User,
		Ports:       []string{snap.FlyAuth.Organization},
		Health:      "—",
		Description: "Fly.io authentication",
	}

	cfCard := coreui.ServiceCard{
		ID:          "cloudflare-auth",
		Status:      boolToStatus(snap.CloudflareAuth.Valid),
		Command:     snap.CloudflareAuth.User,
		Ports:       []string{},
		Health:      "—",
		Description: "Cloudflare authentication",
	}

	core.Services = []coreui.ServiceCard{statusCard, flyCard, cfCard}

	// Convert details to metrics
	core.Metrics = []coreui.MetricCard{
		{Label: "Phase", Value: snap.Phase, Hint: "Current deployment phase"},
		{Label: "Profile", Value: snap.Profile, Hint: "Active profile"},
	}

	for key, value := range snap.Details {
		core.Metrics = append(core.Metrics, coreui.MetricCard{
			Label: key,
			Value: value,
			Hint:  "",
		})
	}

	// Convert prompts to tips
	core.Tips = make([]string, len(snap.Prompts))
	for i, prompt := range snap.Prompts {
		msg := prompt.Message
		if prompt.URL != "" {
			msg = fmt.Sprintf("%s - %s", msg, prompt.URL)
		}
		core.Tips[i] = msg
	}

	return core
}

func boolToStatus(valid bool) string {
	if valid {
		return "authenticated"
	}
	return "pending"
}
