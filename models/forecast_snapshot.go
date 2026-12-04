// Package models defines database models and relationships.
package models

import "time"

// ForecastSnapshot stores a point-in-time summit weather snapshot for a Mountain.
type ForecastSnapshot struct {
	ID             int64     `json:"id"`
	MountainID     int64     `json:"mountain_id"`
	FetchedAt      time.Time `json:"fetched_at"`
	TempC          float64   `json:"temp_c"`
	WindSpeedMS    float64   `json:"wind_speed_ms"`
	FreezingLevelM int       `json:"freezing_level_m"`
	WeatherCode    int       `json:"weather_code"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Mountain *Mountain `json:"mountain,omitzero" model:"belongs_to"`
}
