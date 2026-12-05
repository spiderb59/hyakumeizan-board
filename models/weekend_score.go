package models

import "time"

// WeekendScore stores the computed weekend hiking signal for a Mountain snapshot.
type WeekendScore struct {
	ID          int64     `json:"id"`
	MountainID  int64     `json:"mountain_id"`
	SnapshotID  int64     `json:"snapshot_id"`
	Score       int       `json:"score"`
	Badge       string    `json:"badge"`
	ReasonsJSON string    `json:"reasons_json"`
	ComputedAt  time.Time `json:"computed_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Mountain *Mountain         `json:"mountain,omitzero" model:"belongs_to"`
	Snapshot *ForecastSnapshot `json:"snapshot,omitzero" model:"belongs_to"`
}
