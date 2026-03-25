package deployment

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	sharedcfg "github.com/joeblew999/infra/core/pkg/shared/config"
	profiles "github.com/joeblew999/infra/core/tooling/pkg/profiles"
	flylib "github.com/joeblew999/infra/core/tooling/pkg/fly"
	flyprefs "github.com/joeblew999/infra/core/tooling/pkg/fly"
	types "github.com/joeblew999/infra/core/tooling/pkg/types"
)

// internalDeployer implements the Deployer interface by calling config generation
// and release pipeline. This consolidates what was in pkg/deploy/service.go.
type internalDeployer struct {
	profile     sharedcfg.ToolingProfile
	profileName string
	repoRoot    string
	coreDir     string
}

func newInternalDeployer(profile sharedcfg.ToolingProfile, profileName, repoRoot, coreDir string) *internalDeployer {
	return &internalDeployer{
		profile:     profile,
		profileName: profileName,
		repoRoot:    repoRoot,
		coreDir:     coreDir,
	}
}

func (d *internalDeployer) Deploy(ctx context.Context, opts types.DeployRequest) (*types.DeployResult, error) {
	out := opts.Stdout
	if out == nil {
		out = io.Discard
	}

	// Resolve settings
	appName := strings.TrimSpace(profiles.FirstNonEmpty(opts.AppName, d.profile.FlyApp))
	if appName == "" {
		return nil, fmt.Errorf("missing Fly app name")
	}

	flySettings, _ := flyprefs.LoadSettings()
	orgSlug := strings.TrimSpace(profiles.FirstNonEmpty(opts.OrgSlug, flySettings.OrgSlug, d.profile.FlyOrg))
	region := strings.TrimSpace(profiles.FirstNonEmpty(opts.Region, flySettings.RegionCode, d.profile.FlyRegion))

	repo := strings.TrimSpace(opts.Repo)
	if repo == "" {
		repo = strings.TrimSpace(d.profile.KORepository)
	}
	if repo == "" {
		repo = fmt.Sprintf("registry.fly.io/%s", appName)
	}

	importPath := profiles.FirstNonEmpty(d.profile.ImportPath, "./cmd/core")
	koOutput := filepath.Join(d.coreDir, profiles.FirstNonEmpty(d.profile.KoConfig, ".ko.yaml"))
	flyOutput := filepath.Join(d.repoRoot, profiles.FirstNonEmpty(d.profile.FlyConfig, "fly.toml"))

	// Generate config
	fmt.Fprintln(out, "⚙️  Generating configuration files...")
	_, err := Run(ctx, ConfigOptions{
		Profile:     d.profile,
		ProfileName: d.profileName,
		RepoRoot:    d.repoRoot,
		CoreDir:     d.coreDir,
		AppName:     appName,
		OrgSlug:     orgSlug,
		Region:      region,
		Repository:  repo,
		Force:       true,
		SkipPrompt:  true,
		KoOutput:    koOutput,
		FlyOutput:   flyOutput,
		Stdout:      out,
		Stderr:      opts.Stderr,
		Stdin:       opts.Stdin,
	})
	if err != nil {
		return nil, fmt.Errorf("config generation: %w", err)
	}
	fmt.Fprintln(out)

	tokenPath := profiles.FirstNonEmpty(d.profile.TokenPath, flyprefs.DefaultTokenPath())

	// Build and deploy
	fmt.Fprintln(out, "🏗️  Building and deploying...")
	fmt.Fprintln(out)
	result, err := flylib.RunPipeline(ctx, flylib.PipelineOptions{
		AppName:      appName,
		ConfigPath:   flyOutput,
		KoConfigPath: koOutput,
		ImportPath:   importPath,
		TokenFile:    tokenPath,
		Tags:         []string{"latest"},
		Verbose:      opts.Verbose,
		CoreDir:      d.coreDir,
		OrgSlug:      orgSlug,
		Profile:      d.profileName,
		Repository:   repo,
	})
	if err != nil {
		return nil, err
	}

	return &types.DeployResult{
		ImageReference: result.ImageReference,
		ReleaseSummary: result.ReleaseSummary,
		ReleaseID:      result.ReleaseID,
		Elapsed:        result.Elapsed,
		AppName:        appName,
		OrgSlug:        orgSlug,
	}, nil
}
