package cloudflare

import (
	"context"
	"errors"
	"io"

	cf "github.com/cloudflare/cloudflare-go"
	sharedcfg "github.com/joeblew999/infra/core/pkg/shared/config"
)

var (
	ErrConfigMissingContext = errors.New("config: context is required")
	ErrConfigMissingAPI     = errors.New("config: cloudflare API client is required")
	ErrConfigMissingInput   = errors.New("config: input reader is required")
	ErrConfigMissingOutput  = errors.New("config: output writer is required")
)

// ConfigOptions contains parameters for Cloudflare configuration operations.
type ConfigOptions struct {
	Context context.Context
	API     *cf.API
	Profile sharedcfg.ToolingProfile
	In      io.Reader
	Out     io.Writer
}

// Validate checks that all required fields are present.
func (opts ConfigOptions) Validate() error {
	if opts.Context == nil {
		return ErrConfigMissingContext
	}
	if opts.API == nil {
		return ErrConfigMissingAPI
	}
	if opts.In == nil {
		return ErrConfigMissingInput
	}
	if opts.Out == nil {
		return ErrConfigMissingOutput
	}
	return nil
}
