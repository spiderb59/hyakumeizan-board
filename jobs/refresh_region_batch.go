// Package jobs registers queued background jobs.
package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/tracing"

	"app/models"
	"app/services"
	"app/services/board"
	"app/services/scoring"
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

// Handle fetches the region's batch from Open-Meteo and persists snapshots and weekend scores.
// On fetch failure it returns an error without touching existing snapshots.
func (j RefreshRegionBatch) Handle(ctx context.Context) error {
	ctx, span := tracing.Start(ctx, "jobs.RefreshRegionBatch", "region", j.Region)
	defer span.End()

	mountains, err := model.Query[models.Mountain]().
		With("season_window").
		Where("region", "=", j.Region).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load mountains for region %s: %w", j.Region, err)
	}
	if len(mountains) == 0 {
		return nil
	}

	byID := make(map[int64]models.Mountain, len(mountains))
	for _, m := range mountains {
		byID[m.ID] = m
	}

	client := services.From(ctx).OpenMeteo
	snapshots, err := client.FetchBatch(ctx, mountains)
	if err != nil {
		return fmt.Errorf("fetch region %s weather: %w", j.Region, err)
	}

	now := time.Now().UTC()
	for i := range snapshots {
		snap := snapshots[i]
		if err := model.Create(ctx, &snap); err != nil {
			return fmt.Errorf("save snapshot for mountain %d: %w", snap.MountainID, err)
		}

		m := byID[snap.MountainID]
		var w models.SeasonWindow
		if m.SeasonWindow != nil {
			w = *m.SeasonWindow
		}
		res := scoring.EvaluateWeekend(snap, m, w, now)
		reasonsBytes, err := json.Marshal(res.Reasons)
		if err != nil {
			return fmt.Errorf("marshal score reasons for mountain %d: %w", snap.MountainID, err)
		}

		ws := models.WeekendScore{
			MountainID:  snap.MountainID,
			SnapshotID:  snap.ID,
			Score:       res.Score,
			Badge:       string(res.Badge),
			ReasonsJSON: string(reasonsBytes),
			ComputedAt:  now,
		}
		if err := model.Create(ctx, &ws); err != nil {
			return fmt.Errorf("save weekend score for mountain %d: %w", snap.MountainID, err)
		}
	}

	_ = board.InvalidateCache(ctx)
	return nil
}
