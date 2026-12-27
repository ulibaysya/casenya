package storage

import (
	"context"
	"fmt"
	"strings"

	"github.com/ulibaysya/casenya/internal/modules/item"
)

func (s *Storage) ApplyItemTags(ctx context.Context, itemID int64, tags []item.Tag) error {
	if len(tags) == 0 {
		return nil
	}
	sql, args := buildRealtionsInsertSQL(itemID, tags)
	if _, err := s.db.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("inserting item tag relations: %w", err)
	}
	return nil
}

// Make sure that len(tags) != 0
func buildRealtionsInsertSQL(itemID int64, tags []item.Tag) (string, []any) {
	tagsValues, tagsArgs := buildTagsSQLValues(tags)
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

// Silently drops values if they already exist or keys don't exist.
func (s *Storage) CreateTagsValues(ctx context.Context, tags []item.Tag) error {
	if len(tags) == 0 {
		return nil
	}
	sql, args := buildValuesInsertSQL(tags)
	if _, err := s.db.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("inserting item tag values: %w", err)
	}
	return nil
}

// Make sure that len(tags) != 0 and each tag len(Values) != 0
func buildValuesInsertSQL(tags []item.Tag) (string, []any) {
	tagsValues, tagsArgs := buildTagsSQLValues(tags)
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
func buildTagsSQLValues(tags []item.Tag) (string, []any) {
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

func (s *Storage) UnassignSyncManagedTags(ctx context.Context, itemID int64) error {
	sql := `
		DELETE FROM item_tag_relations AS r
		USING item_tag_keys AS k
		WHERE k.is_sync_managed
		  AND k.id = r.key_id
		  AND r.item_id = $1;
	`
	_, err := s.db.Exec(ctx, sql, itemID)
	if err != nil {
		return fmt.Errorf("deleting sync managed item tag relations: %w", err)
	}
	return nil
}
