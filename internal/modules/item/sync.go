package item

import (
	"context"
)

type Synchronization interface {
	// Don't to anything with Synchronization after End returns nil error
	End(ctx context.Context) error

	// Sync shouldn't be called from several goroutines
	Sync(ctx context.Context, item ExternalItem) error
}
