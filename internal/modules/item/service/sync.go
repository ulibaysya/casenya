package service

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/ulibaysya/casenya/internal/modules/item"
	pkgslog "github.com/ulibaysya/casenya/pkg/slog"
)

// TODO method that show synchronization start date

// TODO consider items_synchronization.start_date
func (s *Service) SyncItems(ctx context.Context) error {
	extItems, err := s.src.Items(ctx)
	if err != nil {
		return fmt.Errorf("error while getting items from source: %w", err)
	}

	// TODO maybe we should acquire lock before fetching items from source?
	syncLock, err := s.strg.LockItemsSynchronization(ctx)
	if err != nil {
		return fmt.Errorf("error acquiring items synchronization lock: %w", err)
	}
	defer func() {
		if err = syncLock.Unlock(ctx); err != nil {
			pkgslog.Error(ctx, s.logger, "error while releasing synchronization lock", err)
		}
	}()

	syncer := &syncer{
		logger: s.logger,
		strg:   s.strg,
		date:   syncLock.AcquiredAt,
	}
	for _, extItem := range extItems {
		if err = syncer.syncItem(ctx, extItem); err != nil {
			return fmt.Errorf("syncing item %v: %w", extItem, err)
		}
	}

	return nil
}

type syncStorage interface {
	FindExternalItem(ctx context.Context, extItem item.ExternalItem) (item.ExternalItemRef, error)
	CreateExternalItem(ctx context.Context, date time.Time, extItem item.ExternalItem) (int64, error)
	UpdateExteralItemSyncData(ctx context.Context, date time.Time, itemID int64, externalID string) error
	UpdateExteralItemEntirely(ctx context.Context, date time.Time, itemID int64, extItem item.ExternalItem) error
}

type syncer struct {
	logger *slog.Logger
	strg   syncStorage
	date   time.Time
}

func (s *syncer) syncItem(ctx context.Context, extItem item.ExternalItem) error {
	extItemRef, err := s.strg.FindExternalItem(ctx, extItem)
	if err != nil {
		if errors.Is(err, item.ErrNotFound) {
			_, err = s.strg.CreateExternalItem(ctx, s.date, extItem)
			if err != nil {
				return fmt.Errorf("creating external item: %w", err)
			}
			return nil
		}
		return fmt.Errorf("finding external item: %w", err)
	}

	extItemHash := extItem.Hash()
	if extItemRef.MatchedByExternalID {
		extItem.ID = ""
	} else {
		s.logger.InfoContext(ctx, "item was found not by external id",
			slog.String("hash", hex.EncodeToString(extItemHash)),
			slog.String("name", extItem.Name),
		)
	}

	if bytes.Equal(extItemHash, extItemRef.Hash) {
		s.logger.DebugContext(ctx, "hashes are equal, updating syncdata")
		if err = s.strg.UpdateExteralItemSyncData(ctx, s.date, extItemRef.ID, extItem.ID); err != nil {
			return fmt.Errorf("updating item sync data: %w", err)
		}
		s.logger.DebugContext(ctx, "successfully updated syncdata")
	} else {
		s.logger.DebugContext(ctx, "hashes are not equal, updating entirely")
		if err = s.strg.UpdateExteralItemEntirely(ctx, s.date, extItemRef.ID, extItem); err != nil {
			return fmt.Errorf("completely updating item: %w", err)
		}
		s.logger.DebugContext(ctx, "successfully updated entirely")
	}

	return nil
}
