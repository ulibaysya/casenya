package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/ulibaysya/casenya/internal/modules/item"
	"github.com/ulibaysya/casenya/pkg/db"
)

// TODO test
//
// extItem.ID is updated too if it is not empty
func (s *Storage) UpdateExteralItemEntirely(ctx context.Context, date time.Time, itemID int64, extItem item.ExternalItem) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning tx: %w", err)
	}
	defer db.Rollback(ctx, tx, s.logger)
	strg := New(s.logger, db.NoopAcquireDB{DB: tx})

	if err = strg.UnassignSyncManagedTags(ctx, itemID); err != nil {
		return err
	}

	if err = strg.CreateTagsValues(ctx, extItem.Tags); err != nil {
		return err
	}

	if err = strg.ApplyItemTags(ctx, itemID, extItem.Tags); err != nil {
		return err
	}

	// 4. Update name

	if err = strg.UpdateExteralItemSyncData(ctx, date, itemID, extItem.ID); err != nil {
		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing tx: %w", err)
	}

	return nil
}
