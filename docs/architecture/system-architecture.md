# System Architecture — Hyaku-meizan Board

**Status:** Current through **Unit 7** (Hardening + README + Operations complete).

## 1. Overview
Hyaku-meizan Board is a local-first, single-binary Laravel for Go (`go.laravel.com v0.2.0`) web application backed by PostgreSQL 17 and a Vue 3 + Inertia v3 frontend. It is unhosted and uses zero paid APIs.

## 2. Current Components (Implemented)
- **Web Server (`main.go`, `bootstrap/app.go`, `routes/web.go`, `handlers/board/board.go`)**: Serves `GET /` via Inertia v3 (`Board.vue`), eager-loading `Mountain.LatestSnapshot` (`With("latest_snapshot")`).
- **Database (`PostgreSQL 17`, `database/migrations/`, `database/seeders/`)**: Stores `mountains` (all 100 Nihon Hyaku-meizan peaks seeded from embedded `mountains.json`), `forecast_snapshots`, `users`, and framework `cache`/`jobs`/`sessions` tables.
- **Open-Meteo Client (`services/openmeteo/client.go`)**: Batched HTTP client querying `models=jma_seamless` with summit `elevation`, `freezing_level_height`, `wind_speed_700hPa`, and full hourly variables; normalises into `ForecastSnapshot` rows.
- **Queue & Scheduler (`jobs/refresh_region_batch.go`, `commands/weather_refresh.go`, `commands/schedule.go`)**: `weather:refresh` dispatches one `RefreshRegionBatch` job per region every 3 hours (`0 */3 * * *`, `WithoutOverlapping`). Failed fetches return an error for backoff retry (3 tries) and leave prior snapshots intact.
- **Weekend Scorer & Season Curation (`services/scoring/scorer.go`, `models/season_window.go`, `models/weekend_score.go`)**: Pure `EvaluateWeekend(snapshot, mountain, season, at)` function scoring Sat–Sun daylight conditions (`good`/`mixed`/`poor` + hard vetoes + season/volcanic overrides), persisted to `weekend_scores` on ingestion and seeded with 100 curated `season_windows`.
- **Board Cache & Public JSON API (`services/board/board.go`, `handlers/api/mountains.go`, `routes/api.go`)**: Caches the 100-peak board DTO (`board:payload:v1`, 3h TTL, invalidated by `RefreshRegionBatch`), shared by `GET /` (Inertia `Board.vue`) and `GET /api/mountains` / `GET /api/mountains/{id}`.
- **Frontend (`resources/js/`, `vite.config.ts`)**: Vue 3 (`@inertiajs/vue3`) with Travel & Transit tokens (`paper`/`ink`/`pine`/`moss`/`vermillion`/`sand`/`deep`), `Fraunces` + `Plus Jakarta Sans` + `IBM Plex Mono`, client-side filtering/sorting (`boardFilter.ts`), responsive table/cards, quest markers/links, and Vitest unit tests.
- **Quest Layer (`models/climb.go`)**: Personal climb log (`climbs` table, seeded with `Odaigahara`), surfaced in `QuestProgress` (`X / 100`) and row badges/links.
- **Admin Panel & Docs Viewer (`handlers/admin/`, `docs/docs.go`, `resources/js/pages/Admin/`)**: Session-authenticated `/admin/*` routes (`auth.Authenticate{}`) for Season Windows CRUD (with `validation.Sometimes` absent-input guard), Climbs CRUD, Ingestion status/manual refresh, and embedded read-only Design Docs Viewer.

- **Hardening & Observability (`bootstrap/app.go`, `resources/js/pages/Error.vue`, `services/board/board.go`, `jobs/refresh_region_batch.go`)**: Public `/api/*` throttled at `60 req/min` (`middleware.ThrottlePerMinute(60)`), Inertia `Error.vue` styled with Travel & Transit tokens, and OpenTelemetry spans (`tracing.Start`) on board payload assembly and region weather refresh jobs.

## 3. Data Flow
```
Open-Meteo API (jma_seamless)
  -> weather:refresh (every 3h) -> RefreshRegionBatch (queued by region)
  -> ForecastSnapshot + WeekendScore (PostgreSQL) -> Board Cache invalidation
  -> GET / (Inertia Board.vue) + GET /api/mountains (60 req/min)
```

## 4. Deployment & Local Runtime Shape
- **Local stack (`docker-compose.yml` + `Makefile`)**: `postgres` (host port `5434`), `app`, `worker`, `scheduler` (multi-stage `Dockerfile` building Go binary + Vite assets into `alpine:3.21`).
- **Dev runner**: `make up && make migrate && make seed && make dev` (`laravel dev`).
