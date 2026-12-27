package storage

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func (s *Storage) CreateItemSyncData(ctx context.Context, itemID int64, externalID string, syncedAt time.Time, hash []byte) error {
	const sql = `
		INSERT INTO items_sync_data (item_id, external_id, last_synced_at, hash)
		VALUES ($1, $2, $3, $4);
	`
	if _, err := s.db.Exec(ctx, sql, itemID, externalID, syncedAt, hash); err != nil {
		return fmt.Errorf("inserting item sync data: %w", err)
	}
	return nil
}

// Leave externalID empty so as not to update it
func (s *Storage) UpdateExteralItemSyncData(ctx context.Context, date time.Time, itemID int64, externalID string) error {
	sql, args := buildUpdateSyncDataSQL(date, itemID, externalID)
	res, err := s.db.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("updating sync data: %w", err)
	}
	if aff := res.RowsAffected(); aff != 1 {
		return fmt.Errorf("updating sync data: not 1 row affected: %v", aff)
	}

	return nil
}

func buildUpdateSyncDataSQL(lastSyncedAt time.Time, itemID int64, externalID string) (string, []any) {
	b := &strings.Builder{}
	args := []any{lastSyncedAt, itemID}
	b.WriteString(`
		UPDATE items_sync_data
		SET 
			last_synced_at = $1
	`)
	if externalID != "" {
		b.WriteString(`
			, external_id = $3
		`)
		args = append(args, externalID)
	}
	b.WriteString(`
		WHERE item_id = $2;
	`)
	return b.String(), args
}
