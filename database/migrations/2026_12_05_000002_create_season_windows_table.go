package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSeasonWindowsTable(ctx context.Context) error {
	return schema.Create(ctx, "season_windows", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("mountain_id").Unique().Constrained().CascadeOnDelete()
		table.String("typical_start")
		table.String("typical_end")
		table.Boolean("winter_closed").Default(false)
		table.Boolean("restricted").Default(false)
		table.Text("restriction_note").Default("")
		table.String("official_url")
		table.Timestamps()
	})
}
