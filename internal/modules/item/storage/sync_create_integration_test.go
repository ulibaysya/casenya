//go:build integration

package storage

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

	strg := New(pkgslog.DiscardLogger, db)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	someDate := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	someExternalItem := item.ExternalItem{
		Name:     "some-name",
		ImageURL: "some-image-url",
	}
	_, err := strg.CreateExternalItem(ctx, someDate, someExternalItem)
	r.NoError(err, "creating external item")

	checkItem(t, db, someDate, someExternalItem)

	exists := false
	r.NoError(db.QueryRow(ctx, `SELECT NOT EXISTS (SELECT * FROM item_tag_relations)`).Scan(&exists), "selecting item tag relations after insert")
	r.True(exists, "some item tag relations exist after insert")
}

func TestItemCreate_WithTags(t *testing.T) {
	r := require.New(t)

	db := postgres.NewTestDB(t)

	strg := New(pkgslog.DiscardLogger, db)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	someDate := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	someExternalItem := item.ExternalItem{
		Name:     "some-name",
		ImageURL: "some-image-url",
		Tags: []item.Tag{
			{
				Key:   string(itemtag.KeyCategory),
				Value: string(itemtag.CategoryWeapon),
			},
			{
				Key:   string(itemtag.KeyWeaponCategory),
				Value: "rifles",
			},
			{
				Key:   string(itemtag.KeyWear),
				Value: string(itemtag.WearFT),
			},
			{
				Key:   string(itemtag.KeyPattern),
				Value: "dragon_lore",
			},
		},
	}
	itemID, err := strg.CreateExternalItem(ctx, someDate, someExternalItem)
	r.NoError(err, "creating external item")

	checkItem(t, db, someDate, someExternalItem)
	checkTags(t, db, itemID)
}

func checkItem(t *testing.T, db postgres.TestDB, date time.Time, extItem item.ExternalItem) {
	t.Helper()
	r := require.New(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	type checkRow struct {
		ID           int64
		ImageURL     string
		CreatedAt    time.Time
		ExternalID   string
		LastSyncedAt time.Time
		Hash         []byte
	}
	rows, err := db.Query(ctx, `
		SELECT
			i.id,
			i.image_url,
			i.created_at,
			s.external_id,
			s.last_synced_at,
			s.hash
		FROM items AS i
		JOIN items_sync_data AS s ON s.item_id = i.id;
	`)
	r.NoError(err, "querying item after insert")
	gotCheckRow, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[checkRow])
	r.NoError(err, "collecting exactly one item after insert")

	r.Equal(int64(1), gotCheckRow.ID, "item id")
	r.Equal(extItem.ImageURL, gotCheckRow.ImageURL, "image url")
	r.WithinDuration(date, gotCheckRow.CreatedAt, 0, "created at")
	r.Equal(extItem.ID, gotCheckRow.ExternalID, "external id")
	r.WithinDuration(date, gotCheckRow.LastSyncedAt, 0, "last synced at")
	r.Equal(extItem.Hash(), gotCheckRow.Hash, "hash")
}

func checkTags(t *testing.T, db postgres.TestDB, itemID int64) {
	t.Helper()
	r := require.New(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Second*5)
	defer cancel()

	type checkRow struct {
		ItemID int64
		Key    string
		Value  string
	}
	rows, err := db.Query(ctx, `
		SELECT r.item_id, k.name, v.name
		FROM item_tag_relations AS r
		JOIN item_tag_values AS v ON v.id = r.value_id
		JOIN item_tag_keys AS k ON k.id = v.key_id;
	`)
	r.NoError(err, "querying item tags")
	checkRows, err := pgx.CollectRows(rows, pgx.RowToStructByPos[checkRow])
	r.NoError(err, "collecting item tag rows")

	tags := map[string]string{
		string(itemtag.KeyCategory):       string(itemtag.CategoryWeapon),
		string(itemtag.KeyWeaponCategory): "rifles",
		string(itemtag.KeyWear):           string(itemtag.WearFT),
		string(itemtag.KeyPattern):        "dragon_lore",
	}
	for _, checkRow := range checkRows {
		r.Equal(itemID, checkRow.ItemID)
		_, found := tags[checkRow.Key]
		r.Truef(found, "got unexpcted key: %v", checkRow.Key)
		delete(tags, checkRow.Key)
	}
	r.Len(tags, 0, "some expected tags were not found in database after insert")
}
