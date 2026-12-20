package adapt

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/ulibaysya/casenya/internal/modules/item"
	"github.com/ulibaysya/casenya/internal/modules/itemtag"
	"github.com/ulibaysya/casenya/pkg/csgoapi"
)

func TestAsWeaponTags(t *testing.T) {
	r := require.New(t)

	weaponAsSkinNG := csgoapi.SkinNotGrouped{
		Category: csgoapi.Category{
			Name: "   some-weapon_category-name			",
		},
		Weapon: csgoapi.Weapon{
			Name: "SoMe WeApOn-Type name",
		},
		Pattern: csgoapi.Pattern{
			Name: "some pattern",
		},
		Wear: csgoapi.Wear{
			ID: "SFUI_InvTooltip_Wear_Amount_1",
		},
		Souvenir: true,
		Rarity: csgoapi.Rarity{
			Name: "some rarity",
		},
	}
	expectingTags := []item.Tag{
		{
			Key:   string(itemtag.KeyCategory),
			Value: string(itemtag.CategoryWeapon),
		},
		{
			Key:   string(itemtag.KeyWeaponCategory),
			Value: "some-weapon_category-name",
		},
		{
			Key:   string(itemtag.KeyWeaponType),
			Value: "some_weapon-type_name",
		},
		{
			Key:   string(itemtag.KeyPattern),
			Value: "some_pattern",
		},
		{
			Key:   string(itemtag.KeyWear),
			Value: string(itemtag.WearMW),
		},
		{
			Key:   string(itemtag.KeyVariant),
			Value: string(itemtag.VariantSV),
		},
		{
			Key:   string(itemtag.KeyWeaponRarity),
			Value: "some_rarity",
		},
	}

	r.Equal(expectingTags, AsWeaponTags(weaponAsSkinNG))
}

func TestAsKnifeTags(t *testing.T) {
	r := require.New(t)

	knifeAsSkinNG := csgoapi.SkinNotGrouped{
		Weapon: csgoapi.Weapon{
			Name: "  SoMe KnIfE-Type name  ",
		},
		Pattern: csgoapi.Pattern{
			Name: "  SoMe pattern",
		},
		Wear: csgoapi.Wear{
			ID: "SFUI_InvTooltip_Wear_Amount_2",
		},
		Souvenir: true,
		Rarity: csgoapi.Rarity{
			Name: "  SoMe RaRity",
		},
	}
	expectingTags := []item.Tag{
		{
			Key:   string(itemtag.KeyCategory),
			Value: string(itemtag.CategoryKnife),
		},
		{
			Key:   string(itemtag.KeyKnifeType),
			Value: "some_knife-type_name",
		},
		{
			Key:   string(itemtag.KeyPattern),
			Value: "some_pattern",
		},
		{
			Key:   string(itemtag.KeyWear),
			Value: string(itemtag.WearFT),
		},
		{
			Key:   string(itemtag.KeyVariant),
			Value: string(itemtag.VariantSV),
		},
	}

	r.Equal(expectingTags, AsKnifeTags(knifeAsSkinNG))
}

func TestAsGlovesTags(t *testing.T) {
	r := require.New(t)

	glovesAsSkinNG := csgoapi.SkinNotGrouped{
		Weapon: csgoapi.Weapon{
			Name: "  SoMe GlOvEs-Type name  ",
		},
		Pattern: csgoapi.Pattern{
			Name: "  SoMe pattern",
		},
		Wear: csgoapi.Wear{
			ID: "SFUI_InvTooltip_Wear_Amount_4",
		},
		Rarity: csgoapi.Rarity{
			Name: "  SoMe RaRity",
		},
	}
	expectingTags := []item.Tag{
		{
			Key:   string(itemtag.KeyCategory),
			Value: string(itemtag.CategoryGloves),
		},
		{
			Key:   string(itemtag.KeyGlovesType),
			Value: "some_gloves-type_name",
		},
		{
			Key:   string(itemtag.KeyPattern),
			Value: "some_pattern",
		},
		{
			Key:   string(itemtag.KeyWear),
			Value: string(itemtag.WearBS),
		},
	}

	r.Equal(expectingTags, AsGlovesTags(glovesAsSkinNG))
}
