package synchronizer

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/ulibaysya/casenya/internal/modules/item"
)

type foundItem struct {
	id      int64
	hash    []byte
	byExtID bool
}

func (s *synchronization) searchItem(ctx context.Context, extID string, hash []byte, name string) (foundItem, error) {
	wantedItem := foundItem{}

	const selectItemByIDSQL = `
		SELECT i.id, s.hash
		FROM items_syncdata AS s
		JOIN items AS i ON i.id = s.item_id
		WHERE s.external_id = $1;
	`
	err := s.conn.QueryRow(ctx, selectItemByIDSQL, extID).Scan(&wantedItem.id, &wantedItem.hash)
	if !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			return foundItem{}, fmt.Errorf("selecting item hash by external id: %w", err)
		}
		wantedItem.byExtID = true
		return wantedItem, nil
	}

	const selectItemByHashSQL = `
		SELECT i.id, s.hash
		FROM items_syncdata AS s
		JOIN items AS i ON i.id = s.item_id
		WHERE hash = $1;
	`
	if err = s.conn.QueryRow(ctx, selectItemByHashSQL, hash).Scan(&wantedItem.id, &wantedItem.hash); !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			return foundItem{}, fmt.Errorf("selecting item hash by hash: %w", err)
		}
		return wantedItem, nil
	}

	const selectItemByNameSQL = `
		SELECT i.id, s.hash
		FROM items_syncdata AS s
		JOIN items AS i ON i.id = s.item_id
		WHERE i.name = $1;
	`
	if err = s.conn.QueryRow(ctx, selectItemByNameSQL, name).Scan(&wantedItem.id, &wantedItem.hash); !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			return foundItem{}, fmt.Errorf("selecting item hash by hash: %w", err)
		}
		return wantedItem, nil
	}

	return foundItem{}, item.ErrNotFound
}
