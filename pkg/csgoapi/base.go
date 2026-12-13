package csgoapi

import (
	jsonv1 "encoding/json"
)

type baseSkin struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	Weapon       Weapon        `json:"weapon"`
	Category     Category      `json:"category"`
	Pattern      Pattern       `json:"pattern"`
	MinFloat     jsonv1.Number `json:"min_float"`
	MaxFloat     jsonv1.Number `json:"max_float"`
	Stattrak     bool          `json:"stattrak"`
	Souvenir     bool          `json:"souvenir"`
	PaintIndex   string        `json:"paint_index"`
	Rarity       Rarity        `json:"rarity"`
	Phase        *string       `json:"phase"`
	SpecialNotes []SpecialNote `json:"special_notes"`
	Team         Team          `json:"team"`
	LegacyModel  bool          `json:"legacy_model"`
	Image        string        `json:"image"`
	Original     Original      `json:"original"`
}

type Weapon struct {
	ID       string `json:"id"`
	WeaponID int64  `json:"weapon_id"`
	Name     string `json:"name"`
}

type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Pattern struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Rarity struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type SpecialNote struct {
	Source string `json:"source"`
	Text   string `json:"text"`
}

type Team struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Original struct {
	Name           string `json:"name"`
	ImageInventory string `json:"image_inventory"`
}

type Wear struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// type StattrakSouvenir int
//
// const (
// 	None StattrakSouvenir = iota
// 	Stattrak
// 	Souvenir
// )
