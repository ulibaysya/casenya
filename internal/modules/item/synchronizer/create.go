package synchronizer

import (
	"context"
	"fmt"
	"strings"

	"github.com/ulibaysya/casenya/internal/modules/item"
	"github.com/ulibaysya/casenya/pkg/db"
)

// TODO complete
// TODO possible optimization with CTE insert (insert into items table in CTE, then use item ID from CTE to insert to items_syncdata)
func (s *synchronization) createItem(ctx context.Context, extItem item.ExternalItem) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning tx: %w", err)
	}
	defer db.Rollback(ctx, tx, s.logger)

	const itemInsertSQL = `
		INSERT INTO items (name, image_url, added_at)
		VALUES ($1, $2, $3)
		RETURNING id;
	`
	var itemID int64
	if err = tx.QueryRow(ctx, itemInsertSQL, extItem.Name, extItem.ImageURL, s.syncStart).Scan(&itemID); err != nil {
		return fmt.Errorf("inserting item: %w", err)
	}

	const syncdataInsertSQL = `
		INSERT INTO items_syncdata (item_id, external_id, last_synced_at, hash)
		VALUES ($1, $2, $3, $4);
	`
	if _, err = tx.Exec(ctx, syncdataInsertSQL, itemID, extItem.ID, s.syncStart, extItem.Hash()); err != nil {
		return fmt.Errorf("inserting item sync data: %w", err)
	}

	if len(extItem.Tags) != 0 {
		tagsValuesInsertSQL, tagsValuesInsertArgs := buildTagsValuesInsertSQL(extItem.Tags)
		if _, err = tx.Exec(ctx, tagsValuesInsertSQL, tagsValuesInsertArgs...); err != nil {
			return fmt.Errorf("inserting item tag values: %w", err)
		}
		tagsRelationsInsertSQL, tagsRelationsInsertArgs := buildTagsRealtionsInsertSQL(itemID, extItem.Tags)
		if _, err = tx.Exec(ctx, tagsRelationsInsertSQL, tagsRelationsInsertArgs...); err != nil {
			return fmt.Errorf("inserting item tag relations: %w", err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing tx: %w", err)
	}

	return nil
}

// Make sure that len(tags) != 0 and each tag len(Values) != 0
func buildTagsValuesInsertSQL(tags []item.Tag) (string, []any) {
	tagsValues, tagsArgs := buildTagsValues(tags)

	return fmt.Sprintf(`
		INSERT INTO item_tag_values (key_id, name)
		SELECT
			k.id,
			t.value_name
		FROM item_tag_keys AS k
		JOIN (
			%v
		) as t (key_name, value_name) on t.key_name = k.name
		ON CONFLICT DO NOTHING;
	`, tagsValues), tagsArgs
}

// Make sure that len(tags) != 0
func buildTagsRealtionsInsertSQL(itemID int64, tags []item.Tag) (string, []any) {
	tagsValues, tagsArgs := buildTagsValues(tags)
	latestIndex := len(tagsArgs) + 1
	tagsArgs = append(tagsArgs, itemID)
	return fmt.Sprintf(`
		INSERT INTO item_tag_relations (item_id, key_id, value_id)
		SELECT
			$%d,
			k.id,
			v.id
		FROM item_tag_values AS v
		JOIN (
			%s
		) AS t (key_name, value_name) ON t.value_name = v.name
		JOIN item_tag_keys AS k
			ON
				k.name = t.key_name
				AND k.id = v.key_id;
	`, latestIndex, tagsValues), tagsArgs
}

// Make sure that len(tags) != 0
func buildTagsValues(tags []item.Tag) (string, []any) {
	b := &strings.Builder{}

	b.WriteString(`
		VALUES
		($1, $2)
	`)
	args := []any{tags[0].Key, tags[0].Value}

	keyIndex := 3
	valueIndex := keyIndex + 1
	for _, tag := range tags[1:] {
		args = append(args, tag.Key, tag.Value)
		fmt.Fprintf(b, `
			, ($%d, $%d)
		`, keyIndex, valueIndex)
		keyIndex += 2
		valueIndex = keyIndex + 1
	}

	return b.String(), args
}
