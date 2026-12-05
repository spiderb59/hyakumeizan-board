package models

import "time"

// Mountain represents one of Japan's 100 Famous Mountains (Nihon Hyaku-meizan).
type Mountain struct {
	ID         int64     `json:"id"`
	NameEN     string    `json:"name_en"`
	NameJA     string    `json:"name_ja"`
	Reading    string    `json:"reading"`
	ElevationM int       `json:"elevation_m"`
	Lat        float64   `json:"lat"`
	Lon        float64   `json:"lon"`
	Prefecture string    `json:"prefecture"`
	Range      string    `json:"range"`
	Region     string    `json:"region"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	ForecastSnapshots []ForecastSnapshot `json:"forecast_snapshots,omitzero" model:"has_many"`
	LatestSnapshot    *ForecastSnapshot  `json:"latest_snapshot,omitzero" model:"has_one,of_many=latest"`
	SeasonWindow      *SeasonWindow      `json:"season_window,omitzero" model:"has_one"`
	WeekendScore      *WeekendScore      `json:"weekend_score,omitzero" model:"has_one,of_many=latest"`
	Climb             *Climb             `json:"climb,omitzero" model:"has_one"`
}
