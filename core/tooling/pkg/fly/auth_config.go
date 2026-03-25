package fly

import (
	"context"
	"errors"
	"io"
	"time"

	sharedcfg "github.com/joeblew999/infra/core/pkg/shared/config"
	"github.com/joeblew999/infra/core/tooling/pkg/types"
)

// Common errors for authentication configuration validation.
var (
	ErrMissingContext = errors.New("auth config: context is required")
	ErrMissingInput   = errors.New("auth config: input reader is required")
	ErrMissingOutput  = errors.New("auth config: output writer is required")
)

// AuthConfig consolidates all parameters needed for Fly authentication.
//
// This replaces functions with 7-9 parameters by grouping related
// configuration into a single struct.
//
// Usage:
//
//	cfg := fly.AuthConfig{
//	    Context:   ctx,
//	    Profile:   profile,
//	    TokenPath: "/path/to/token",
//	    NoBrowser: false,
//	    Timeout:   5 * time.Minute,
//	    In:        os.Stdin,
//	    Out:       os.Stdout,
//	    Prompter:  myPrompter,
//	}
//	err := fly.RunFlyAuthWithConfig(cfg)
type AuthConfig struct {
	// Context for cancellation and timeouts
	Context context.Context

	// Profile contains Fly org, region, app settings
	Profile sharedcfg.ToolingProfile

	// Token is the API token (if already known, skips interactive flow)
	Token string

	// TokenPath is where to save/load the token
	TokenPath string

	// NoBrowser suppresses automatic browser opening
	NoBrowser bool

	// Timeout for the authentication flow
	Timeout time.Duration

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
		Timeout:   5 * time.Minute,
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
