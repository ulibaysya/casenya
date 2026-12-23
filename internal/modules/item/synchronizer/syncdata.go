package synchronizer

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// externalID is updated too if it is not empty
func (s *synchronization) updateSyncData(ctx context.Context, itemID int64, externalID string) error {
	sql, args := buildSyncDataUpdateSQL(s.start, itemID, externalID)
	res, err := s.conn.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("updating syncdata: %w", err)
	}
	if aff := res.RowsAffected(); aff != 1 {
		return fmt.Errorf("updating syncdata: not 1 row affected: %v", aff)
	}

	return nil
}

func buildSyncDataUpdateSQL(lastSyncedAt time.Time, itemID int64, externalID string) (string, []any) {
	b := &strings.Builder{}
	args := []any{lastSyncedAt, itemID}
	b.WriteString(`
		UPDATE items_syncdata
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
