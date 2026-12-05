package admin

import (
	"sort"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

// RegionBatchStatus summarizes weather snapshot freshness for one region.
type RegionBatchStatus struct {
	Region        string `json:"region"`
	MountainCount int    `json:"mountain_count"`
	SnapshotCount int    `json:"snapshot_count"`
	LastFetchedAt string `json:"last_fetched_at"`
	Stale         bool   `json:"stale"`
}

// IndexIngestion renders per-region weather ingestion status and manual refresh controls.
func IndexIngestion(r *web.Request) *web.Response {
	mountains, err := model.Query[models.Mountain]().
		With("latest_snapshot").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now().UTC()
	byRegion := make(map[string]*RegionBatchStatus)
	lastTimes := make(map[string]time.Time)

	for _, m := range mountains {
		st, ok := byRegion[m.Region]
		if !ok {
			st = &RegionBatchStatus{Region: m.Region, Stale: true}
			byRegion[m.Region] = st
		}
		st.MountainCount++
		if m.LatestSnapshot != nil {
			st.SnapshotCount++
			if m.LatestSnapshot.FetchedAt.After(lastTimes[m.Region]) {
				lastTimes[m.Region] = m.LatestSnapshot.FetchedAt
			}
		}
	}

	regions := make([]RegionBatchStatus, 0, len(byRegion))
	for reg, st := range byRegion {
		if t, ok := lastTimes[reg]; ok {
			st.LastFetchedAt = t.UTC().Format(time.RFC3339)
			st.Stale = now.Sub(t) > 3*time.Hour
		}
		regions = append(regions, *st)
	}
	sort.Slice(regions, func(i, j int) bool { return regions[i].Region < regions[j].Region })

	return inertia.Render("Admin/Ingestion", inertia.Props{
		"title":   "Weather Ingestion",
		"regions": regions,
	})
}

// TriggerRefresh dispatches one RefreshRegionBatch job per distinct mountain region.
func TriggerRefresh(r *web.Request) *web.Response {
	mountains, err := model.Query[models.Mountain]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	seen := make(map[string]bool)
	var regions []string
	for _, m := range mountains {
		if m.Region == "" || seen[m.Region] {
			continue
		}
		seen[m.Region] = true
		regions = append(regions, m.Region)
	}
	sort.Strings(regions)

	for _, reg := range regions {
		if _, err := queue.Dispatch(r, jobs.RefreshRegionBatch{Region: reg}); err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect("/admin/ingestion").With("status", "Refresh jobs queued.")
}
