package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func expandForecastSnapshotsTable(ctx context.Context) error {
	return schema.Alter(ctx, "forecast_snapshots", func(table *schema.Blueprint) {
		table.Double("apparent_temp_c").Default(0)
		table.Double("wind_gust_ms").Default(0)
		table.Double("wind_700hpa_ms").Default(0)
		table.Double("precip_mm").Default(0)
		table.Integer("precip_prob_pct").Default(0)
		table.Double("snowfall_cm").Default(0)
		table.Double("snow_depth_cm").Default(0)
		table.Integer("cloud_cover_pct").Default(0)
		table.Integer("visibility_m").Default(0)
		table.Text("weekend_payload_json").Default("")
	})
}
