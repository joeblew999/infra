package cloudflare

import (
	"context"
	"errors"
	"io"

	sharedcfg "github.com/joeblew999/infra/core/pkg/shared/config"
	"github.com/joeblew999/infra/core/tooling/pkg/types"
)

// Common errors for authentication configuration validation.
var (
	ErrMissingContext = errors.New("auth config: context is required")
	ErrMissingInput   = errors.New("auth config: input reader is required")
	ErrMissingOutput  = errors.New("auth config: output writer is required")
)

// AuthConfig consolidates all parameters needed for Cloudflare authentication.
//
// This replaces functions with 6-7 parameters by grouping related
// configuration into a single struct.
//
// Usage:
//
//	cfg := cloudflare.AuthConfig{
//	    Context:   ctx,
//	    Profile:   profile,
//	    TokenPath: "/path/to/token",
//	    NoBrowser: false,
//	    In:        os.Stdin,
//	    Out:       os.Stdout,
//	    Prompter:  myPrompter,
//	}
//	err := cloudflare.RunCloudflareAuth(cfg)
type AuthConfig struct {
	// Context for cancellation and timeouts
	Context context.Context

	// Profile contains Cloudflare zone, account settings
	Profile sharedcfg.ToolingProfile

	// Token is the API token (if already known, skips interactive flow)
	Token string

	// TokenPath is where to save/load the token
	TokenPath string

	// NoBrowser suppresses automatic browser opening
	NoBrowser bool

	// In is the input stream for prompts
	In io.Reader

	// Out is the output stream for messages
	Out io.Writer

	// Prompter handles interactive prompts (can be nil)
	Prompter types.Prompter
}

// DefaultAuthConfig returns an AuthConfig with sensible defaults.
//
// You must still set Context, Profile, In, and Out.
func DefaultAuthConfig() AuthConfig {
	return AuthConfig{
		TokenPath: DefaultTokenPath(),
	}
}

// Validate checks that required fields are set.
func (cfg AuthConfig) Validate() error {
	if cfg.Context == nil {
		return ErrMissingContext
	}
	if cfg.In == nil {
		return ErrMissingInput
	}
	if cfg.Out == nil {
		return ErrMissingOutput
	}
	return nil
}

// BootstrapOptions contains options for Cloudflare bootstrap authentication.
type BootstrapOptions struct {
	Email        string
	GlobalAPIKey string
	TokenName    string
	IncludeR2    bool
	TokenPath    string
}
