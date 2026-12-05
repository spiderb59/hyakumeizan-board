package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWeekendScoresTable(ctx context.Context) error {
	return schema.Create(ctx, "weekend_scores", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("mountain_id").Constrained().CascadeOnDelete()
		table.ForeignID("snapshot_id").References("forecast_snapshots").CascadeOnDelete()
		table.Integer("score")
		table.String("badge")
		table.Text("reasons_json")
		table.Timestamp("computed_at")
		table.Timestamps()

		table.Index("mountain_id", "computed_at")
	})
}
