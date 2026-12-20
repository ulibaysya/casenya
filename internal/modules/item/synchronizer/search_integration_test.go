//go:build integration

package synchronizer

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/internal/modules/item"
	"github.com/ulibaysya/casenya/tests/integration/postgres"
)

const (
	emptyExternalID = ""
	emptyName       = ""
)

func TestSearch_ByExternalID(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)
	defer db.Close()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	var someItemID int64
	r.NoError(db.QueryRow(ctx, "INSERT INTO items(name) VALUES ('some-name') RETURNING id").Scan(&someItemID), "creating some item")
	someItemExternalID := "some-external-item-id"
	someItemHash := []byte("some-item-hash")
	_, err := db.Exec(ctx, "INSERT INTO items_syncdata(item_id, external_id, hash) VALUES ($1, $2, $3)", someItemID, someItemExternalID, someItemHash[:])
	r.NoError(err, "creating some item sync data")

	sync := synchronization{
		conn: db,
	}

	gotFoundItem, err := sync.searchItem(ctx, someItemExternalID, nil, emptyName)
	r.NoError(err, "searchin item")
	r.Equal(foundItem{
		id:      someItemID,
		hash:    someItemHash[:],
		byExtID: true,
	}, gotFoundItem)
}

func TestSearch_ByHash(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)
	defer db.Close()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	var someItemID int64
	r.NoError(db.QueryRow(ctx, "INSERT INTO items(name) VALUES ('some-name') RETURNING id").Scan(&someItemID), "creating some item")
	someItemExternalID := "some-external-item-id"
	someItemHash := []byte("some-item-hash")
	_, err := db.Exec(ctx, "INSERT INTO items_syncdata(item_id, external_id, hash) VALUES ($1, $2, $3)", someItemID, someItemExternalID, someItemHash[:])
	r.NoError(err, "creating some item sync data")

	sync := synchronization{
		conn: db,
	}

	gotFoundItem, err := sync.searchItem(ctx, emptyExternalID, someItemHash[:], emptyName)
	r.NoError(err, "searching item")
	r.Equal(foundItem{
		id:      someItemID,
		hash:    someItemHash[:],
		byExtID: false,
	}, gotFoundItem)
}

func TestSearch_ByName(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)
	defer db.Close()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	var someItemID int64
	someName := "some-name"
	r.NoError(db.QueryRow(ctx, "INSERT INTO items(name) VALUES ($1) RETURNING id", someName).Scan(&someItemID), "creating some item")
	someItemExternalID := "some-external-item-id"
	someItemHash := []byte("some-item-hash")
	_, err := db.Exec(ctx, "INSERT INTO items_syncdata(item_id, external_id, hash) VALUES ($1, $2, $3)", someItemID, someItemExternalID, someItemHash[:])
	r.NoError(err, "creating some item sync data")

	sync := synchronization{
		conn: db,
	}

	gotFoundItem, err := sync.searchItem(ctx, emptyExternalID, nil, someName)
	r.NoError(err)
	r.Equal(foundItem{
		id:      someItemID,
		hash:    someItemHash[:],
		byExtID: false,
	}, gotFoundItem)
}

func TestSearch_NotFound(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)
	defer db.Close()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	sync := synchronization{
		conn: db,
	}

	gotFoundItem, err := sync.searchItem(ctx, emptyExternalID, nil, emptyName)
	r.ErrorIs(err, item.ErrNotFound)
	r.Equal(foundItem{}, gotFoundItem)
}
