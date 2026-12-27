//go:build integration

package storage

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/internal/modules/item"
	pkgslog "github.com/ulibaysya/casenya/pkg/slog"
	"github.com/ulibaysya/casenya/tests/integration/postgres"
)

func TestFindExternalItem_ByExtID(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	itemID := setupItem(t, db, "some-name")
	someExternalID := "some-external-id"
	someHash := []byte("some-hash")
	setupItemSyncData(t, db, itemID, someExternalID, someHash)

	strg := New(pkgslog.DiscardLogger, db)

	gotRef, err := strg.FindExternalItem(ctx, item.ExternalItem{
		ID: someExternalID,
	})
	r.NoError(err, "finding external item")
	r.Equal(item.ExternalItemRef{
		ID:                  itemID,
		Hash:                someHash[:],
		MatchedByExternalID: true,
	}, gotRef)
}

func TestFindExternalItem_ByHash(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	someItemID := setupItem(t, db, "some-name")
	someExternalID := "some-external-item-id"
	someExternalItem := item.ExternalItem{
		ID:   "not-some-external-id",
		Name: "some-name",
	}
	someHash := someExternalItem.Hash()
	setupItemSyncData(t, db, someItemID, someExternalID, someHash)

	strg := New(pkgslog.DiscardLogger, db)

	gotRef, err := strg.FindExternalItem(ctx, someExternalItem)
	r.NoError(err, "finding item")
	r.Equal(item.ExternalItemRef{
		ID:                  someItemID,
		Hash:                someHash[:],
		MatchedByExternalID: false,
	}, gotRef)
}

func TestFindExternalItem_ByName(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	someName := "some-name"
	someItemID := setupItem(t, db, someName)
	someExternalID := "some-external-item-id"
	someHash := []byte("some-hash")
	setupItemSyncData(t, db, someItemID, someExternalID, someHash)

	strg := New(pkgslog.DiscardLogger, db)

	gotRef, err := strg.FindExternalItem(ctx, item.ExternalItem{
		Name: someName,
	})
	r.NoError(err)
	r.Equal(item.ExternalItemRef{
		ID:                  someItemID,
		Hash:                someHash[:],
		MatchedByExternalID: false,
	}, gotRef)
}

func TestFindExternalItem_NotFound(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	strg := New(pkgslog.DiscardLogger, db)

	gotRef, err := strg.FindExternalItem(ctx, item.ExternalItem{})
	r.ErrorIs(err, item.ErrNotFound)
	r.Zero(gotRef)
}
