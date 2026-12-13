package source

import (
	"context"
	"fmt"

	"github.com/ulibaysya/casenya/internal/modules/item"
	"github.com/ulibaysya/casenya/internal/modules/item/source/adapt"
)

func (s *Source) Items(ctx context.Context) ([]item.ExternalItem, error) {
	skinsNotGrouped, err := s.c.SkinsNotGrouped(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting skins not grouped: %w", err)
	}
	return adapt.SkinsNotGrouped(skinsNotGrouped), nil
}
