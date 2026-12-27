package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/ulibaysya/casenya/internal/modules/item"
	"github.com/ulibaysya/casenya/pkg/db"
)

// TODO possible optimization with CTE insert (insert into items table in CTE,
// then use item ID from CTE to insert to items_sync_data)
//
// TODO should this logic lie here or be exported to Service layer? And Storage
// layer just executing unit of work func and commiting tx
//
// Doesn't return any info about did items/tags already exist, no domain errors
func (s *Storage) CreateExternalItem(ctx context.Context, date time.Time, extItem item.ExternalItem) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("beginning tx: %w", err)
	}
	defer db.Rollback(ctx, tx, s.logger)
	strg := New(s.logger, db.NoopAcquireDB{DB: tx})

	itemID, err := strg.CreateItem(ctx, extItem.Name, extItem.ImageURL, date)
	if err != nil {
		return 0, err
	}

	if err = strg.CreateItemSyncData(ctx, itemID, extItem.ID, date, extItem.Hash()); err != nil {
		return 0, err
	}

	if len(extItem.Tags) != 0 {
		if err = strg.CreateTagsValues(ctx, extItem.Tags); err != nil {
			return 0, err
		}
		if err = strg.ApplyItemTags(ctx, itemID, extItem.Tags); err != nil {
			return 0, err
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("committing tx: %w", err)
	}

	return itemID, nil
}
