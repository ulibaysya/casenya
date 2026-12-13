package source

import (
	"context"

	"github.com/ulibaysya/casenya/pkg/csgoapi"
)

type CSGOAPIClient interface {
	SkinsNotGrouped(ctx context.Context) ([]csgoapi.SkinNotGrouped, error)
}

type Source struct {
	c CSGOAPIClient
}

func New(c CSGOAPIClient) *Source {
	return &Source{
		c: c,
	}
}
