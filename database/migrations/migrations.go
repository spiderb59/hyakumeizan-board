package migrations

import "go.laravel.com/db"

// All lists all forward-only database migrations in execution order.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_04_000001_create_mountains_table", Run: createMountainsTable},
	{Name: "2026_12_04_000002_create_forecast_snapshots_table", Run: createForecastSnapshotsTable},
	{Name: "2026_12_05_000001_expand_forecast_snapshots_table", Run: expandForecastSnapshotsTable},
	{Name: "2026_12_05_000002_create_season_windows_table", Run: createSeasonWindowsTable},
	{Name: "2026_12_05_000003_create_weekend_scores_table", Run: createWeekendScoresTable},
	{Name: "2026_12_05_000004_create_climbs_table", Run: createClimbsTable},
}
