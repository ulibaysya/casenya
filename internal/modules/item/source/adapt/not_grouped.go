package adapt

import (
	"strings"

	"github.com/ulibaysya/casenya/internal/modules/item"
	"github.com/ulibaysya/casenya/internal/modules/itemtag"
	"github.com/ulibaysya/casenya/pkg/csgoapi"
)

func SkinsNotGrouped(skinsNG []csgoapi.SkinNotGrouped) []item.ExternalItem {
	if skinsNG == nil {
		return nil
	}

	adaptedItems := make([]item.ExternalItem, 0, len(skinsNG))
	for _, skinNG := range skinsNG {
		adaptedItems = append(adaptedItems, item.ExternalItem{
			ID:       skinNG.ID,
			Name:     skinNG.Name,
			ImageURL: skinNG.Image,
			Tags:     AsTags(skinNG),
		})
	}

	return adaptedItems
}

func AsTags(skinNG csgoapi.SkinNotGrouped) []item.Tag {
	switch category := AsCategory(skinNG.Category); category {
	case itemtag.CategoryWeapon:
		return AsWeaponTags(skinNG)
	case itemtag.CategoryKnife:
		return AsKnifeTags(skinNG)
	case itemtag.CategoryGloves:
		return AsGlovesTags(skinNG)
	}

	return nil
}

func AsWeaponTags(weapon csgoapi.SkinNotGrouped) []item.Tag {
	return []item.Tag{
		{
			Key:   string(itemtag.KeyCategory),
			Value: string(itemtag.CategoryWeapon),
		},
		{
			Key:   string(itemtag.KeyWeaponCategory),
			Value: NormalizeName(weapon.Category.Name),
		},
		{
			Key:   string(itemtag.KeyWeaponType),
			Value: NormalizeName(weapon.Weapon.Name),
		},
		{
			Key:   string(itemtag.KeyPattern),
			Value: NormalizeName(weapon.Pattern.Name),
		},
		{
			Key:   string(itemtag.KeyWear),
			Value: string(AsWear(weapon.Wear)),
		},
		{
			Key:   string(itemtag.KeyVariant),
			Value: string(AsVariant(weapon.Stattrak, weapon.Souvenir)),
		},
		{
			Key:   string(itemtag.KeyWeaponRarity),
			Value: NormalizeName(weapon.Rarity.Name),
		},
	}
}

func AsKnifeTags(knife csgoapi.SkinNotGrouped) []item.Tag {
	return []item.Tag{
		{
			Key:   string(itemtag.KeyCategory),
			Value: string(itemtag.CategoryKnife),
		},
		{
			Key:   string(itemtag.KeyKnifeType),
			Value: NormalizeName(string(knife.Weapon.Name)),
		},
		{
			Key:   string(itemtag.KeyPattern),
			Value: NormalizeName(knife.Pattern.Name),
		},
		{
			Key:   string(itemtag.KeyWear),
			Value: string(AsWear(knife.Wear)),
		},
		{
			Key:   string(itemtag.KeyVariant),
			Value: string(AsVariant(knife.Stattrak, knife.Souvenir)),
		},
	}
}

func AsGlovesTags(gloves csgoapi.SkinNotGrouped) []item.Tag {
	return []item.Tag{
		{
			Key:   string(itemtag.KeyCategory),
			Value: string(itemtag.CategoryGloves),
		},
		{
			Key:   string(itemtag.KeyGlovesType),
			Value: NormalizeName(string(gloves.Weapon.Name)),
		},
		{
			Key:   string(itemtag.KeyPattern),
			Value: NormalizeName(gloves.Pattern.Name),
		},
		{
			Key:   string(itemtag.KeyWear),
			Value: string(AsWear(gloves.Wear)),
		},
	}
}

func NormalizeName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ToLower(name)
	return strings.ReplaceAll(name, " ", "_")
}

func AsCategory(category csgoapi.Category) itemtag.Category {
	const knife = "sfui_invpanel_filter_melee"
	const gloves = "sfui_invpanel_filter_gloves"
	switch category.ID {
	case knife:
		return itemtag.CategoryKnife
	case gloves:
		return itemtag.CategoryGloves
	default:
		return itemtag.CategoryWeapon
	}
}

func AsWear(wear csgoapi.Wear) itemtag.Wear {
	const fn = "SFUI_InvTooltip_Wear_Amount_0"
	const mw = "SFUI_InvTooltip_Wear_Amount_1"
	const ft = "SFUI_InvTooltip_Wear_Amount_2"
	const ww = "SFUI_InvTooltip_Wear_Amount_3"
	const bs = "SFUI_InvTooltip_Wear_Amount_4"

	switch wear.ID {
	case fn:
		return itemtag.WearFN
	case mw:
		return itemtag.WearMW
	case ft:
		return itemtag.WearFT
	case ww:
		return itemtag.WearWW
	case bs:
		return itemtag.WearBS
	default:
		return itemtag.WearUnknown
	}
}

func AsVariant(stattrak bool, souvenir bool) itemtag.Variant {
	switch {
	case stattrak && souvenir:
		return itemtag.VariantUnknown
	case stattrak:
		return itemtag.VariantST
	case souvenir:
		return itemtag.VariantSV
	default:
		return itemtag.VariantNorm
	}
}
