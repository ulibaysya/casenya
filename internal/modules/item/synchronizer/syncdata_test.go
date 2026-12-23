package synchronizer

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBuildUpdateSyncDataSQL(t *testing.T) {
	r := require.New(t)

	someTime := time.Date(2000, 12, 1, 12, 12, 12, 12, time.UTC)
	someItemID := int64(12345)
	someExternalID := "aboba"

	tests := []struct {
		name         string
		lastSyncedAt time.Time
		itemID       int64
		externalID   string
		sql          string
		args         []any
	}{
		{
			name:         "WithoutExternalID",
			lastSyncedAt: someTime,
			itemID:       someItemID,
			sql: `
				UPDATE items_syncdata 
				SET last_synced_at = $1
				WHERE item_id = $2;
			`,
			args: []any{someTime, someItemID},
		},
		{
			name:         "WithtExternalID",
			lastSyncedAt: someTime,
			itemID:       someItemID,
			externalID:   someExternalID,
			sql: `
				UPDATE items_syncdata 
				SET last_synced_at = $1,
					external_id = $3
				WHERE item_id = $2;
			`,
			args: []any{someTime, someItemID, someExternalID},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sql, args := buildSyncDataUpdateSQL(test.lastSyncedAt, test.itemID, test.externalID)
			r.Equal(NormalizeSQL(test.sql), NormalizeSQL(sql))
			r.Equal(test.args, args)
		})
	}
}
