package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMountainsTable(ctx context.Context) error {
	return schema.Create(ctx, "mountains", func(table *schema.Blueprint) {
		table.ID()
		table.String("name_en")
		table.String("name_ja")
		table.String("reading")
		table.Integer("elevation_m")
		table.Double("lat")
		table.Double("lon")
		table.String("prefecture")
		table.String("range")
		table.String("region")
		table.Timestamps()

		table.Index("region")
	})
}
