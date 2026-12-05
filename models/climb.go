package models

import "time"

// Climb records a completed Hyaku-meizan ascent for the personal quest layer.
type Climb struct {
	ID           int64     `json:"id"`
	MountainID   int64     `json:"mountain_id"`
	ClimbedAt    time.Time `json:"climbed_at"`
	SpotGuideURL string    `json:"spot_guide_url" db:",default"`
	VideoURL     string    `json:"video_url" db:",default"`
	Notes        string    `json:"notes" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Mountain *Mountain `json:"mountain,omitzero" model:"belongs_to"`
}
