package syncservice

import (
	"context"
	"fmt"

	pkgslog "github.com/ulibaysya/casenya/pkg/slog"
)

func (s *SyncService) Sync(ctx context.Context) error {
	extItems, err := s.src.Items(ctx)
	if err != nil {
		return fmt.Errorf("error while getting items from source: %w", err)
	}

	sync, err := s.syncer.StartSync(ctx)
	if err != nil {
		return fmt.Errorf("error syncing items at storage: %w", err)
	}
	defer func() {
		if err = sync.End(ctx); err != nil {
			pkgslog.Error(ctx, s.logger, "error while ending synchronization", err)
		}
	}()

	for _, extItem := range extItems {
		if err = sync.Sync(ctx, extItem); err != nil {
			return fmt.Errorf("syncing item %v: %w", extItem, err)
		}
	}

	return nil
}
