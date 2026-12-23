//go:build integration

package synchronizer

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/tests/integration/postgres"
)

func TestUpdateSyncdata_WithoutExternalID(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	var itemID int64
	r.NoError(db.QueryRow(ctx, "INSERT INTO items (name) VALUES ('i1') RETURNING id").Scan(&itemID), "creating item")

	const someExternalID = "foo"
	someHash := []byte{1, 2, 3, 4, 5}
	res, err := db.Exec(ctx, `
		INSERT INTO items_syncdata (item_id, external_id, last_synced_at, hash)
		VALUES ($1, $2, '-infinity', $3)
	`, itemID, someExternalID, someHash)
	r.NoError(err, "inserting item syncdata")
	r.Equal(int64(1), res.RowsAffected(), "affected row when inserting item syncdata")

	someLastSyncedAt := time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC)
	sync := &synchronization{
		conn:  db,
		start: someLastSyncedAt,
	}

	r.NoError(sync.updateSyncData(ctx, itemID, emptyExternalID), "updating syncdata")

	type checkRow struct {
		ItemID       int64
		ExternalID   string
		LastSyncedAt time.Time
		Hash         []byte
	}
	rows, err := db.Query(ctx, `
		SELECT item_id, external_id, last_synced_at, hash
		FROM items_syncdata
	`)
	r.NoError(err, "selecting item syncdata")
	gotRow, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[checkRow])
	r.NoError(err, "collecting item syncdata rows")
	r.Equal(itemID, gotRow.ItemID)
	r.Equal(someExternalID, gotRow.ExternalID)
	r.WithinDuration(someLastSyncedAt, gotRow.LastSyncedAt, 0)
	r.Equal(someHash, gotRow.Hash)
}

func TestUpdateSyncdata_WithExternalID(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	var itemID int64
	r.NoError(db.QueryRow(ctx, "INSERT INTO items (name) VALUES ('i1') RETURNING id").Scan(&itemID), "creating item")

	someHash := []byte{1, 2, 3, 4, 5}
	res, err := db.Exec(ctx, `
		INSERT INTO items_syncdata (item_id, external_id, last_synced_at, hash)
		VALUES ($1, 'old-external-id', '-infinity', $2)
	`, itemID, someHash)
	r.NoError(err, "inserting item syncdata")
	r.Equal(int64(1), res.RowsAffected(), "affected row when inserting item syncdata")

	someLastSyncedAt := time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC)
	sync := &synchronization{
		conn:  db,
		start: someLastSyncedAt,
	}

	const someExternalID = "foo"
	r.NoError(sync.updateSyncData(ctx, itemID, someExternalID), "updating syncdata")

	type checkRow struct {
		ItemID       int64
		ExternalID   string
		LastSyncedAt time.Time
		Hash         []byte
	}
	rows, err := db.Query(ctx, `
		SELECT item_id, external_id, last_synced_at, hash
		FROM items_syncdata
	`)
	r.NoError(err, "selecting item syncdata")
	gotRow, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[checkRow])
	r.NoError(err, "collecting item syncdata rows")
	r.Equal(itemID, gotRow.ItemID)
	r.Equal(someExternalID, gotRow.ExternalID)
	r.WithinDuration(someLastSyncedAt, gotRow.LastSyncedAt, 0)
	r.Equal(someHash, gotRow.Hash)
}
