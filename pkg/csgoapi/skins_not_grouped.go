package csgoapi

import (
	"context"
)

type SkinNotGrouped struct {
	baseSkin
	SkinID         string `json:"skin_id"`
	Wear           Wear   `json:"wear"`
	MarketHashName string `json:"market_hash_name"`
	Style          Style  `json:"style"`
}

type Style struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (c *Client) SkinsNotGrouped(ctx context.Context) ([]SkinNotGrouped, error) {
	const path = `/skins_not_grouped.json`
	var skinsNotGrouped []SkinNotGrouped
	err := c.do(ctx, path, &skinsNotGrouped)
	return skinsNotGrouped, err
}
