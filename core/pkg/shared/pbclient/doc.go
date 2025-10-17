// Package pbclient provides a centralized PocketBase client wrapper.
//
// This package prevents PocketBase SDK code from spreading throughout the codebase
// by providing a single, consistent interface for PocketBase operations.
//
// # Design Principles
//
// 1. Single Source of Truth: All PocketBase client creation happens here
// 2. Configuration Integration: Uses runtime config for PocketBase URL
// 3. Common Operations: Provides helpers for frequent operations (auth, CRUD, files)
// 4. Error Handling: Consistent error wrapping and handling
// 5. Testing Support: Easy to mock for testing
//
// # Usage
//
//	import "github.com/joeblew999/infra/core/pkg/shared/pbclient"
//
//	// Create a client
//	client, err := pbclient.New(ctx, "http://127.0.0.1:8090")
//	if err != nil {
//	    return err
//	}
//
//	// Use for secrets
//	backend := secrets.NewPocketBaseDatabaseBackend(client)
//
//	// Use for custom operations
//	records, err := client.Collection("users").List(ctx)
//
// # Architecture
//
// This package is in the shared layer (pkg/shared/) and takes configuration
// as parameters. The runtime layer (pkg/runtime/pbclient/) provides convenience
// wrappers that auto-load configuration.
//
// DO NOT import PocketBase SDK directly in other packages. Always use this
// centralized client to prevent code duplication and inconsistent patterns.
package pbclient
