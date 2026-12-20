// TODO move this package to item module
package itemtag

type Key string

const (
	KeyCategory Key = "category"

	KeyWeaponCategory Key = "weapon_category"
	KeyWeaponType     Key = "weapon_type"
	KeyWeaponRarity   Key = "weapon_rarity"

	KeyGlovesType Key = "gloves_type"

	KeyKnifeType Key = "knife_type"

	KeyPattern Key = "pattern"
	KeyWear    Key = "wear"
	KeyVariant Key = "variant"
)

type Category string

const (
	CategoryWeapon Category = "weapon"
	CategoryKnife  Category = "knife"
	CategoryGloves Category = "gloves"
)

type Wear string

const (
	WearUnknown Wear = "unknown"
	WearFN      Wear = "fn"
	WearMW      Wear = "mw"
	WearFT      Wear = "ft"
	WearWW      Wear = "ww"
	WearBS      Wear = "bs"
)

// Stattrak, souvenir or normal
type Variant string

const (
	VariantUnknown Variant = "unknown"

	// Normal
	VariantNorm Variant = "norm"

	// Stattrak
	VariantST Variant = "st"

	// Souvenir
	VariantSV Variant = "sv"
)
