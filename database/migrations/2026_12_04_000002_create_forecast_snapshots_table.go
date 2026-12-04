package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createForecastSnapshotsTable(ctx context.Context) error {
	return schema.Create(ctx, "forecast_snapshots", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("mountain_id").Constrained().CascadeOnDelete()
		table.Timestamp("fetched_at")
		table.Double("temp_c")
		table.Double("wind_speed_ms")
		table.Integer("freezing_level_m")
		table.Integer("weather_code")
		table.Timestamps()

		table.Index("mountain_id", "fetched_at")
	})
}
