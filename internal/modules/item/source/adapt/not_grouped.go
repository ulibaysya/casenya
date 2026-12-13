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
		adaptedItem := item.ExternalItem{
			ID:       skinNG.ID,
			Name:     skinNG.Name,
			ImageURL: skinNG.Image,
		}

		category := Category(skinNG.Category)
		switch category {
		case itemtag.CategoryWeapon:
			adaptedItem.Tags = ForWeaponTags(skinNG)
		case itemtag.CategoryKnife:
			adaptedItem.Tags = ForKnifeTags(skinNG)
		case itemtag.CategoryGloves:
			adaptedItem.Tags = ForGlovesTags(skinNG)
		}

		adaptedItems = append(adaptedItems, adaptedItem)
	}

	return adaptedItems
}

func ForWeaponTags(weapon csgoapi.SkinNotGrouped) []item.Tag {
	return []item.Tag{
		{
			Key:    string(itemtag.KeyCategory),
			Values: []string{string(itemtag.CategoryWeapon)},
		},
		{
			Key:    string(itemtag.KeyWeaponCategory),
			Values: []string{Name(weapon.Category.Name)},
		},
		{
			Key:    string(itemtag.KeyWeaponType),
			Values: []string{Name(weapon.Weapon.Name)},
		},
		{
			Key:    string(itemtag.KeyPattern),
			Values: []string{Name(weapon.Pattern.Name)},
		},
		{
			Key:    string(itemtag.KeyWear),
			Values: []string{string(Wear(weapon.Wear))},
		},
		{
			Key:    string(itemtag.KeyVariant),
			Values: []string{string(Variant(weapon.Stattrak, weapon.Souvenir))},
		},
		{
			Key:    string(itemtag.KeyWeaponRarity),
			Values: []string{Name(weapon.Rarity.Name)},
		},
	}
}

func ForKnifeTags(knife csgoapi.SkinNotGrouped) []item.Tag {
	return []item.Tag{
		{
			Key:    string(itemtag.KeyCategory),
			Values: []string{string(itemtag.CategoryKnife)},
		},
		{
			Key:    string(itemtag.KeyKnifeType),
			Values: []string{string(knife.Weapon.Name)},
		},
		{
			Key:    string(itemtag.KeyPattern),
			Values: []string{Name(knife.Pattern.Name)},
		},
		{
			Key:    string(itemtag.KeyWear),
			Values: []string{string(Wear(knife.Wear))},
		},
		{
			Key:    string(itemtag.KeyVariant),
			Values: []string{string(Variant(knife.Stattrak, knife.Souvenir))},
		},
	}
}

func ForGlovesTags(gloves csgoapi.SkinNotGrouped) []item.Tag {
	return []item.Tag{
		{
			Key:    string(itemtag.KeyCategory),
			Values: []string{string(itemtag.CategoryGloves)},
		},
		{
			Key:    string(itemtag.KeyGlovesType),
			Values: []string{string(gloves.Weapon.Name)},
		},
		{
			Key:    string(itemtag.KeyPattern),
			Values: []string{Name(gloves.Pattern.Name)},
		},
		{
			Key:    string(itemtag.KeyWear),
			Values: []string{string(Wear(gloves.Wear))},
		},
	}
}

func Category(category csgoapi.Category) itemtag.Category {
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

func Name(name string) string {
	return strings.ReplaceAll(strings.ToLower(name), " ", "_")
}

func Wear(wear csgoapi.Wear) itemtag.Wear {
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

func Variant(stattrak bool, souvenir bool) itemtag.Variant {
	if stattrak {
		return itemtag.VariantST
	}
	if souvenir {
		return itemtag.VariantSV
	}
	return itemtag.VariantNorm
}
