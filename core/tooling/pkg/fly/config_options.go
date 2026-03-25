package fly

import (
	"context"
	"errors"
	"io"

	flyapi "github.com/superfly/fly-go"
)

var (
	ErrConfigMissingContext = errors.New("config: context is required")
	ErrConfigMissingClient  = errors.New("config: fly API client is required")
	ErrConfigMissingOutput  = errors.New("config: output writer is required")
)

// ConfigOptions contains parameters for Fly configuration operations.
type ConfigOptions struct {
	Context       context.Context
	Client        *flyapi.Client
	Out           io.Writer
	DefaultOrg    string
	DefaultRegion string
}

// Validate checks that all required fields are present.
func (opts ConfigOptions) Validate() error {
	if opts.Context == nil {
		return ErrConfigMissingContext
	}
	if opts.Client == nil {
		return ErrConfigMissingClient
	}
	if opts.Out == nil {
		return ErrConfigMissingOutput
	}
	return nil
}
