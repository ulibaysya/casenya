package item

import (
	"context"
	"time"
)

type SynchronizationLock struct {
	// Don't do anything with SynchronizationLock after Unlock returns nil error
	Unlock func(ctx context.Context) error
	AcquiredAt time.Time
}
