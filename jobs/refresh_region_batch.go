// Package jobs registers queued background jobs.
package jobs

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
)

// RefreshRegionBatch fetches and stores weather snapshots for all mountains in a region.
type RefreshRegionBatch struct {
	Region string
}

// JobOptions configures retry attempts and backoff for Transient Open-Meteo failures.
func (RefreshRegionBatch) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
	}
}

// Handle fetches the region's batch from Open-Meteo and persists snapshots.
// On fetch failure it returns an error without touching existing snapshots.
func (j RefreshRegionBatch) Handle(ctx context.Context) error {
	mountains, err := model.Query[models.Mountain]().
		Where("region", "=", j.Region).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load mountains for region %s: %w", j.Region, err)
	}
	if len(mountains) == 0 {
		return nil
	}

	client := services.From(ctx).OpenMeteo
	snapshots, err := client.FetchBatch(ctx, mountains)
	if err != nil {
		return fmt.Errorf("fetch region %s weather: %w", j.Region, err)
	}

	for i := range snapshots {
		snap := snapshots[i]
		if err := model.Create(ctx, &snap); err != nil {
			return fmt.Errorf("save snapshot for mountain %d: %w", snap.MountainID, err)
		}
	}

	return nil
}
