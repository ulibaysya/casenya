//go:build integration

package storage

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/tests/integration/postgres"
)

func setupItem(t *testing.T, db postgres.TestDB, name string) int64 {
	t.Helper()
	r := require.New(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	var someItemID int64
	r.NoError(db.QueryRow(ctx, "INSERT INTO items (name) VALUES ($1) RETURNING id", name).Scan(&someItemID), "creating some item")

	return someItemID
}

func setupItemSyncData(t *testing.T, db postgres.TestDB, itemID int64, externalID string, hash []byte) {
	t.Helper()
	r := require.New(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	aff, err := db.Exec(ctx, "INSERT INTO items_sync_data (item_id, external_id, hash) VALUES ($1, $2, $3)", itemID, externalID, hash)
	r.NoError(err, "creating item sync data")

	r.Equal(int64(1), aff.RowsAffected(), "rows affected after creating item sync data")
}
