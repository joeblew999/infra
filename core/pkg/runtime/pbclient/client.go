package pbclient

import (
	"context"

	"github.com/joeblew999/infra/core/pkg/runtime/config"
	shared "github.com/joeblew999/infra/core/pkg/shared/pbclient"
)

// Client re-exports the shared Client type.
type Client = shared.Client

// Collection re-exports the shared Collection type.
type Collection = shared.Collection

// New creates a new PocketBase client using the runtime configuration.
// This is a convenience wrapper around shared.New that automatically
// loads the PocketBase URL from config.Load().Services.PocketBase.
//
// Example:
//
//	client, err := pbclient.New(ctx)
//	if err != nil {
//	    return err
//	}
//	defer client.Close()
func New(ctx context.Context) (*Client, error) {
	cfg := config.Load()
	return shared.New(ctx, cfg.Services.PocketBase)
}
