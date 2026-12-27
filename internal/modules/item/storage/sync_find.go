package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/ulibaysya/casenya/internal/modules/item"
)

func (s *Storage) FindExternalItem(ctx context.Context, extItem item.ExternalItem) (item.ExternalItemRef, error) {
	ref := item.ExternalItemRef{}

	const byIDSQL = `
		SELECT i.id, s.hash
		FROM items_sync_data AS s
		JOIN items AS i ON i.id = s.item_id
		WHERE s.external_id = $1;
	`
	err := s.db.QueryRow(ctx, byIDSQL, extItem.ID).Scan(&ref.ID, &ref.Hash)
	if !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			return item.ExternalItemRef{}, fmt.Errorf("selecting item hash by external id: %w", err)
		}
		ref.MatchedByExternalID = true
		return ref, nil
	}

	const byHashSQL = `
		SELECT i.id, s.hash
		FROM items_sync_data AS s
		JOIN items AS i ON i.id = s.item_id
		WHERE hash = $1;
	`
	if err = s.db.QueryRow(ctx, byHashSQL, extItem.Hash()).Scan(&ref.ID, &ref.Hash); !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			return item.ExternalItemRef{}, fmt.Errorf("selecting item hash by hash: %w", err)
		}
		return ref, nil
	}

	const byNameSQL = `
		SELECT i.id, s.hash
		FROM items_sync_data AS s
		JOIN items AS i ON i.id = s.item_id
		WHERE i.name = $1;
	`
	if err = s.db.QueryRow(ctx, byNameSQL, extItem.Name).Scan(&ref.ID, &ref.Hash); !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			return item.ExternalItemRef{}, fmt.Errorf("selecting item hash by hash: %w", err)
		}
		return ref, nil
	}

	return item.ExternalItemRef{}, item.ErrNotFound
}
