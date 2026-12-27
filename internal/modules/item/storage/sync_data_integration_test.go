//go:build integration

package storage

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	pkgslog "github.com/ulibaysya/casenya/pkg/slog"
	"github.com/ulibaysya/casenya/tests/integration/postgres"
)

func TestUpdateSyncData_WithoutExternalID(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	itemID := setupItem(t, db, "some-name")

	const someExternalID = "some-external-id"
	someHash := []byte("some-hash")
	setupItemSyncData(t, db, itemID, someExternalID, someHash)

	strg := New(pkgslog.DiscardLogger, db)

	someDate := time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC)
	const emptyExternalID = ""
	r.NoError(strg.UpdateExteralItemSyncData(ctx, someDate, itemID, emptyExternalID), "updating sync data")

	checkSyncDataUpdate(t, db, itemID, someExternalID, someDate, someHash)
}

func TestUpdateSyncData_WithExternalID(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	itemID := setupItem(t, db, "some-name")

	const someExternalID = "some-external-id"
	someHash := []byte("some-hash")
	setupItemSyncData(t, db, itemID, someExternalID, someHash)

	strg := New(pkgslog.DiscardLogger, db)

	someDate := time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC)
	newExternalID := "new-external-id"
	r.NoError(strg.UpdateExteralItemSyncData(ctx, someDate, itemID, newExternalID), "updating sync data")

	checkSyncDataUpdate(t, db, itemID, newExternalID, someDate, someHash)
}

func checkSyncDataUpdate(t *testing.T, db postgres.TestDB, itemID int64, externalID string, date time.Time, hash []byte) {
	t.Helper()
	r := require.New(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	type checkRow struct {
		ItemID       int64
		ExternalID   string
		LastSyncedAt time.Time
		Hash         []byte
	}
	rows, err := db.Query(ctx, `
		SELECT item_id, external_id, last_synced_at, hash
		FROM items_sync_data
	`)
	r.NoError(err, "querying item after update")
	gotCheckRow, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[checkRow])
	r.NoError(err, "collecting exactly one item after update")

	r.Equal(itemID, gotCheckRow.ItemID)
	r.Equal(externalID, gotCheckRow.ExternalID)
	r.WithinDuration(date, gotCheckRow.LastSyncedAt, 0)
	r.Equal(hash, gotCheckRow.Hash)
}
