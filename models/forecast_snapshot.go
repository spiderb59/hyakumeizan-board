// Package models defines database models and relationships.
package models

import "time"

// ForecastSnapshot stores a point-in-time summit weather snapshot for a Mountain.
type ForecastSnapshot struct {
	ID                 int64     `json:"id"`
	MountainID         int64     `json:"mountain_id"`
	FetchedAt          time.Time `json:"fetched_at"`
	TempC              float64   `json:"temp_c"`
	ApparentTempC      float64   `json:"apparent_temp_c" db:",default"`
	WindSpeedMS        float64   `json:"wind_speed_ms"`
	WindGustMS         float64   `json:"wind_gust_ms" db:",default"`
	Wind700hPaMS       float64   `json:"wind_700hpa_ms" db:"wind_700hpa_ms,default"`
	PrecipMM           float64   `json:"precip_mm" db:",default"`
	PrecipProbPct      int       `json:"precip_prob_pct" db:",default"`
	SnowfallCM         float64   `json:"snowfall_cm" db:",default"`
	SnowDepthCM        float64   `json:"snow_depth_cm" db:",default"`
	CloudCoverPct      int       `json:"cloud_cover_pct" db:",default"`
	VisibilityM        int       `json:"visibility_m" db:",default"`
	FreezingLevelM     int       `json:"freezing_level_m"`
	WeatherCode        int       `json:"weather_code"`
	WeekendPayloadJSON string    `json:"weekend_payload_json" db:",default"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	Mountain *Mountain `json:"mountain,omitzero" model:"belongs_to"`
}
