package synchronizer

import (
	"context"

	"github.com/ulibaysya/casenya/internal/modules/item"
)

// externalID is updated too if it is not empty
func (s *synchronization) updateSyncData(ctx context.Context, id int64, externalID string) error {
	return nil
}

// externalID is updated too if it is not empty
func (s *synchronization) updateEntirely(ctx context.Context, id int64, extItem item.ExternalItem) error {
	return nil
}
