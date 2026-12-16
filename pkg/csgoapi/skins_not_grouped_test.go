package csgoapi

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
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

func TestSkinsNotGrouped_Encoded(t *testing.T) {
	r := require.New(t)
	a := assert.New(t)

	server := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.NoError(json.MarshalWrite(w, []SkinNotGrouped{skinNotGrouped})) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}))

	c := NewClient(ClientConfig{
		HTTPClient: server.Client(),
	})

	skinsNotGrouped, err := c.SkinsNotGrouped(t.Context())
	r.NoError(err, "getting skins not grouped")

	r.Len(skinsNotGrouped, 1)
	r.Equal(skinNotGrouped, skinsNotGrouped[0])
}

func TestSkinNotGrouped_Request(t *testing.T) {
	r := require.New(t)
	a := assert.New(t)

	server := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.NotNil(r.TLS) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if !a.Equal("raw.githubusercontent.com", r.Host) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if !a.Equal("/ByMykel/CSGO-API/main/public/api/en/skins_not_grouped.json", r.URL.String()) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, skinNotGroupedJSON) //nolint:errcheck
	}))
	server.URL = "https://raw.githubusercontent.com"

	apiClient := NewClient(ClientConfig{
		HTTPClient: server.Client(),
	})

	_, err := apiClient.SkinsNotGrouped(t.Context())
	r.NoError(err, "getting skins not grouped")
}
