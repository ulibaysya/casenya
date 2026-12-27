package storage

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func (s *Storage) CreateItem(ctx context.Context, name string, imageURL string, createdAt time.Time) (int64, error) {
	const sql = `
		INSERT INTO items (name, image_url, created_at)
		VALUES ($1, $2, $3)
		RETURNING id;
	`
	var itemID int64
	if err := s.db.QueryRow(ctx, sql, name, imageURL, createdAt).Scan(&itemID); err != nil {
		return 0, fmt.Errorf("inserting item: %w", err)
	}
	return itemID, nil
}

func (s *Storage) UpdateItem(ctx context.Context, itemID int64, name string, imageURL string) error {
	// TODO return domain error that nothing was updated
	if itemID == 0 || (name == "" && imageURL == "") {
		return nil
	}
	sql, args := buildUpdateItemSQL(itemID, name, imageURL)
	_, err := s.db.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("updating item: %w", err)
	}
	return nil
}

func buildUpdateItemSQL(itemID int64, name string, imageURL string) (string, []any) {
	b := &strings.Builder{}

	b.WriteString(`
		UPDATE items
	`)
	args := []any{itemID}

	if name != "" {
		b.WriteString(`
			SET name = $2
		`)
		args = append(args, name)
	}
	if imageURL != "" {
		b.WriteString(`
			SET image_url = $3
		`)
		args = append(args, imageURL)
	}

	b.WriteString(`
		WHERE id = $1;
	`)

	return b.String(), args
}
