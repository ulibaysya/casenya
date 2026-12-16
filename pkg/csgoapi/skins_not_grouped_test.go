package csgoapi

import (
	_ "embed"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	//go:embed skin_not_grouped.json
	skinNotGroupedJSON string
	skinNotGrouped     = SkinNotGrouped{
		ID:          "some-id",
		SkinID:      "some-skin-id",
		Name:        "some-name",
		Description: "some-desc",
		Weapon: Weapon{
			ID:       "some-weapon-id",
			WeaponID: 7,
			Name:     "some-weapon-name",
		},
		Category: Category{
			ID:   "some-category-id",
			Name: "some-category-name",
		},
		Pattern: Pattern{
			ID:   "some-pattern-id",
			Name: "some-pattern-name",
		},
		MinFloat: "0.1",
		MaxFloat: "0.7",
		Wear: Wear{
			ID:   "some-wear-id",
			Name: "some-wear-name",
		},
		Stattrak:   true,
		Souvenir:   false,
		PaintIndex: "some-paint-index",
		Rarity: Rarity{
			ID:    "some-rarity-id",
			Name:  "some-rarity-name",
			Color: "some-rarity-color",
		},
		MarketHashName: "some-market_hash_name",
		SpecialNotes: []SpecialNote{
			{
				Source: "some-special_note-source",
				Text:   "some-special_note-text",
			},
		},
		Team: Team{
			ID:   "some-team-id",
			Name: "some-team-name",
		},
		Style: Style{
			ID:   7,
			Name: "some-style-name",
			URL:  "some-style-url",
		},
		LegacyModel: true,
		Image:       "some-image",
		Original: Original{
			Name:           "some-original-name",
			ImageInventory: "some-original-image_inventory",
		},
	}
)

func TestSkinsNotGrouped_JSON(t *testing.T) {
	r := require.New(t)

	httpClient := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, skinNotGroupedJSON) //nolint:errcheck
	})).Client()
	apiClient := NewClient(ClientConfig{
		HTTPClient: httpClient,
	})

	gotSkinsNotGrouped, err := apiClient.SkinsNotGrouped(t.Context())
	r.NoError(err, "getting skins not grouped")

	r.Len(gotSkinsNotGrouped, 1)
	r.Equal(skinNotGrouped, gotSkinsNotGrouped[0])
}
