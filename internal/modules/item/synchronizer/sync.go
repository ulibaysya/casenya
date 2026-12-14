package synchronizer

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"

	"github.com/ulibaysya/casenya/internal/modules/item"
)

func (s *synchronization) Sync(ctx context.Context, extItem item.ExternalItem) error {
	l := s.logger.With(slog.String("item_external_id", extItem.ID))

	extItemHash := extItem.Hash()

	foundItemData, err := s.searchItem(ctx, extItem.ID, extItemHash, extItem.Name)
	if errors.Is(err, item.ErrNotFound) {
		l.DebugContext(ctx, "creating item")
		if err = s.createItem(ctx, extItem); err != nil {
			return fmt.Errorf("creating item: %w", err)
		}
		l.DebugContext(ctx, "successfully created item")
		return nil
	} else if err != nil {
		return fmt.Errorf("searching item: %w", err)
	}

	if foundItemData.byExtID {
		extItem.ID = ""
	} else {
		l.DebugContext(ctx, "item was found not by external id",
			slog.String("hash", hex.EncodeToString(extItemHash)),
			slog.String("name", extItem.Name),
		)
	}

	if bytes.Equal(extItemHash, foundItemData.hash) {
		l.DebugContext(ctx, "hashes are equal, updating syncdata")
		if err = s.updateSyncData(ctx, foundItemData.id, extItem.ID); err != nil {
			return fmt.Errorf("updating item sync data: %w", err)
		}
		l.DebugContext(ctx, "successfully updated syncdata")
	} else {
		l.DebugContext(ctx, "hashes are not equal, updating entirely")
		if err = s.updateEntirely(ctx, foundItemData.id, extItem); err != nil {
			return fmt.Errorf("completely updating item: %w", err)
		}
		l.DebugContext(ctx, "successfully updated entirely")
	}

	return nil
}
