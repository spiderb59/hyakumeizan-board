package models

import "time"

// SeasonWindow stores curated climbing season and restriction metadata for a Mountain.
type SeasonWindow struct {
	ID              int64     `json:"id"`
	MountainID      int64     `json:"mountain_id"`
	TypicalStart    string    `json:"typical_start"`
	TypicalEnd      string    `json:"typical_end"`
	WinterClosed    bool      `json:"winter_closed" db:",default"`
	Restricted      bool      `json:"restricted" db:",default"`
	RestrictionNote string    `json:"restriction_note" db:",default"`
	OfficialURL     string    `json:"official_url"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Mountain *Mountain `json:"mountain,omitzero" model:"belongs_to"`
}
