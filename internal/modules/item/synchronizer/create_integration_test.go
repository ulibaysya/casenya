//go:build integration

package synchronizer

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/internal/modules/item"
	"github.com/ulibaysya/casenya/internal/modules/itemtag"
	pkgslog "github.com/ulibaysya/casenya/pkg/slog"
	"github.com/ulibaysya/casenya/tests/integration/postgres"
)

func TestItemCreate_EmptyTags(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)
	defer db.Close()

	syncStart := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	sync := &synchronization{
		logger:    pkgslog.DiscardLogger,
		conn:      db,
		syncStart: syncStart,
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	extItem := item.ExternalItem{
		Name:     "some-name",
		ImageURL: "some-image-url",
	}
	r.NoError(sync.createItem(ctx, extItem), "creating item")

	checkQuery := struct {
		ID           int64
		ImageURL     string
		AddedAt      time.Time
		ExternalID   string
		LastSyncedAt time.Time
		Hash         []byte
	}{}
	r.NoError(db.QueryRow(ctx, `
		SELECT
			i.id,
			i.image_url,
			i.added_at,
			s.external_id,
			s.last_synced_at,
			s.hash
		FROM items AS i
		JOIN items_syncdata AS s ON s.item_id = i.id;
	`).Scan(&checkQuery.ID, &checkQuery.ImageURL, &checkQuery.AddedAt, &checkQuery.ExternalID, &checkQuery.LastSyncedAt, &checkQuery.Hash), "querying item after insert")
	// 1 because db is empty, sequence is resetted. We require empty database with all the migrations applied when running integration tests
	r.Equal(int64(1), checkQuery.ID, "item id")
	r.Equal(extItem.ImageURL, checkQuery.ImageURL, "image url")
	r.WithinDuration(syncStart, checkQuery.AddedAt, 0, "created at")
	r.Equal(extItem.ID, checkQuery.ExternalID, "external id")
	r.WithinDuration(syncStart, checkQuery.LastSyncedAt, 0, "last synced at")
	r.Equal(extItem.Hash(), checkQuery.Hash, "hash")
}

func TestItemCreate_SomeTags(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)
	defer db.Close()

	syncStart := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	sync := &synchronization{
		logger:    pkgslog.DiscardLogger,
		conn:      db,
		syncStart: syncStart,
	}

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	extItem := item.ExternalItem{
		Name:     "some-name",
		ImageURL: "some-image-url",
		Tags: []item.Tag{
			{
				Key:    string(itemtag.KeyCategory),
				Values: []string{string(itemtag.CategoryWeapon)},
			},
			{
				Key:    string(itemtag.KeyWeaponCategory),
				Values: []string{"rifles"},
			},
			{
				Key:    string(itemtag.KeyWear),
				Values: []string{string(itemtag.WearFT)},
			},
			{
				Key:    string(itemtag.KeyPattern),
				Values: []string{"dragon_lore"},
			},
		},
	}
	r.NoError(sync.createItem(ctx, extItem), "creating item")

	itemRow := struct {
		ID           int64
		ImageURL     string
		AddedAt      time.Time
		ExternalID   string
		LastSyncedAt time.Time
		Hash         []byte
	}{}
	r.NoError(db.QueryRow(ctx, `
		SELECT
			i.id,
			i.image_url,
			i.added_at,
			s.external_id,
			s.last_synced_at,
			s.hash
		FROM items AS i
		JOIN items_syncdata AS s ON s.item_id = i.id;
	`).Scan(&itemRow.ID, &itemRow.ImageURL, &itemRow.AddedAt, &itemRow.ExternalID, &itemRow.LastSyncedAt, &itemRow.Hash), "querying item after insert")
	// 1 because db is empty, sequence is resetted. We require empty database with all the migrations applied when running integration tests
	const expectedItemID = int64(1)
	r.Equal(expectedItemID, itemRow.ID, "item id")
	r.Equal(extItem.ImageURL, itemRow.ImageURL, "image url")
	r.WithinDuration(syncStart, itemRow.AddedAt, 0, "created at")
	r.Equal(extItem.ID, itemRow.ExternalID, "external id")
	r.WithinDuration(syncStart, itemRow.LastSyncedAt, 0, "last synced at")
	r.Equal(extItem.Hash(), itemRow.Hash, "hash")

	type tagRow struct {
		ItemID int64
		Key    string
		Value  string
	}
	rows, err := db.Query(ctx, `
		SELECT r.item_id, k.name, v.name
		FROM item_tag_relations AS r 
		JOIN item_tag_values AS v ON v.id = r.item_tag_value_id 
		JOIN item_tag_keys AS k ON k.id = v.item_tag_key_id;
	`)
	r.NoError(err, "querying item tags")
	tagRows, err := pgx.CollectRows(rows, pgx.RowToStructByPos[tagRow])
	r.NoError(err, "collecting item tag rows")

	tags := map[string]string{
		string(itemtag.KeyCategory):       string(itemtag.CategoryWeapon),
		string(itemtag.KeyWeaponCategory): "rifles",
		string(itemtag.KeyWear):           string(itemtag.WearFT),
		string(itemtag.KeyPattern):        "dragon_lore",
	}
	for _, tagRow := range tagRows {
		r.Equal(expectedItemID, tagRow.ItemID)
		if _, found := tags[tagRow.Key]; !found {
			t.Fatalf("got unexpected key %v", tagRow.Key)
		}
		delete(tags, tagRow.Key)
	}
	r.Len(tags, 0, "some expected tags were not found in database after insert")
}
