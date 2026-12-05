package commands

import (
	"context"
	"fmt"
	"sort"

	"go.laravel.com/console"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/jobs"
	"app/models"
)

// WeatherRefresh dispatches batched weather-ingestion jobs grouped by region.
type WeatherRefresh struct{}

// Name returns the console command name.
func (*WeatherRefresh) Name() string { return "weather:refresh" }

// Description returns the console command description.
func (*WeatherRefresh) Description() string {
	return "Dispatch batched Open-Meteo weather refresh jobs by region"
}

// Run loads distinct mountain regions and dispatches one RefreshRegionBatch job per region.
func (*WeatherRefresh) Run(ctx context.Context, c *console.Console) error {
	mountains, err := model.Query[models.Mountain]().OrderBy("id").Get(ctx)
	if err != nil {
		return fmt.Errorf("query mountains: %w", err)
	}

	seen := make(map[string]bool)
	regions := make([]string, 0, 8)
	for _, m := range mountains {
		if m.Region == "" || seen[m.Region] {
			continue
		}
		seen[m.Region] = true
		regions = append(regions, m.Region)
	}
	sort.Strings(regions)

	for _, region := range regions {
		if _, err := queue.Dispatch(ctx, jobs.RefreshRegionBatch{Region: region}); err != nil {
			return fmt.Errorf("dispatch batch for %s: %w", region, err)
		}
	}

	c.Info(fmt.Sprintf("Dispatched %d region weather refresh batch(es).", len(regions)))
	return nil
}
