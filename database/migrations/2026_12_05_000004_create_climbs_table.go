package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createClimbsTable(ctx context.Context) error {
	return schema.Create(ctx, "climbs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("mountain_id").Unique().Constrained().CascadeOnDelete()
		table.Date("climbed_at")
		table.String("spot_guide_url").Default("")
		table.String("video_url").Default("")
		table.Text("notes").Default("")
		table.Timestamps()
	})
}
