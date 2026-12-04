# Application Design — Components

## 1. High-Level Architecture

```mermaid
flowchart LR
    OM["Open-Meteo API\n(jma_seamless, free tier)"] -->|3h batched jobs| ING["Ingestion Service\n(Go + errgroup)"]
    ING -->|stores| DB[("PostgreSQL\nSnapshots, Mountains,\nSeasons, Climbs")]
    ING -->|computes| SC["Weekend Scorer\n(pure Go function)"]
    SC -->|stores + invalidates| CACHE["Board Cache\n(DB/Memory)"]
    DB --> CACHE
    CACHE -->|GET /| INERTIA["Inertia v3 Handler"]
    CACHE -->|GET /api/mountains| API["Public JSON API"]
    INERTIA --> VUE["Vue 3 Board UI\n(Tailwind + Tokens)"]
    ADMIN["Admin Handlers\n(Session Auth)"] --> DB
    ADMIN -->|manual refresh| ING
```

## 2. Backend Components (Laravel for Go)

### `models/`
- `Mountain` — static 100-row reference dataset (`id`, `name_en`, `name_ja`, `reading`, `elevation_m`, `lat`, `lon`, `prefecture`, `range`, `region`).
- `ForecastSnapshot` — per-mountain weather snapshot (`mountain_id`, `fetched_at`, `temp_c`, `apparent_temp_c`, `wind_speed_ms`, `wind_gust_ms`, `wind_700hpa_ms`, `precip_mm`, `snowfall_cm`, `snow_depth_cm`, `cloud_cover_pct`, `visibility_m`, `weather_code`, `freezing_level_m`, `weekend_payload_json`).
- `SeasonWindow` — curated season/closure row (`mountain_id`, `typical_start`, `typical_end`, `winter_closed`, `restricted`, `restriction_note`, `official_url`).
- `WeekendScore` — computed weekend signal (`mountain_id`, `snapshot_id`, `score`, `badge`, `reasons_json`, `computed_at`).
- `Climb` — personal quest entry (`mountain_id`, `climbed_at`, `spot_guide_url`, `video_url`, `notes`).
- `User` — single admin user for `/admin` authentication.

### `services/`
- `openmeteo.Client` — batched HTTP client (`models=jma_seamless`, summit `elevation`, `freezing_level_height`), context-aware, timeout-bounded, with interface for test fakes.
- `scoring.EvaluateWeekend(snapshot, mountain, season)` — pure function returning `(score int, badge Badge, reasons []string)`.
- `board.CacheService` — builds and caches the 100-row board DTO (`< 150 KB`) using eager loading (`With`), invalidated on ingestion completion or admin edits.

### `commands/` & `jobs/`
- `commands/weather_refresh.go` — `weather:refresh` console command, scheduled every 3 hours in `commands/schedule.go`.
- `jobs/refresh_region_batch.go` — queued job per region batch (unique key, retry with backoff, leaves prior snapshot intact on failure).

### `handlers/`
- `handlers/board/` — `Index` (`GET /` Inertia response).
- `handlers/api/` — `MountainsIndex` (`GET /api/mountains`), `MountainShow` (`GET /api/mountains/{id}`).
- `handlers/admin/` — `Dashboard`, `SeasonWindows` (CRUD), `Climbs` (CRUD), `Ingestion` (status + manual refresh trigger), behind session auth middleware.

## 3. Frontend Components (Vue 3 + Inertia v3)

> Subject to Unit 0 Vue spike go/no-go gate (fallback: React starter).

- `resources/js/pages/Board.vue` — main board page; holds client-side filter/search/sort state over the 100-row prop payload.
- `resources/js/components/`:
  - `QuestProgress.vue` — `X / 100` quest header.
  - `BoardFilters.vue` — region, season status, weekend signal, snow-only toggle, search input, sort selector.
  - `BoardTable.vue` (desktop) & `BoardCards.vue` (mobile) — accessible data views.
  - `MountainRow.vue` — single peak row with EN/JA names, weather summary, `WeekendBadge`, `StatusChip`, quest link.
  - `WeekendBadge.vue` — `Good / Mixed / Poor` badge with accessible hover/focus reasons popover.
  - `StatusChip.vue` — `In season / Shoulder / Closed / Restricted` badge.
  - `UpdatedAt.vue` — snapshot age indicator with stale warning state.
- `resources/js/pages/Admin/` — `Login.vue`, `SeasonWindows.vue`, `Climbs.vue`, `Ingestion.vue`.

## 4. Infrastructure & Tooling (Unit 0)
- `Dockerfile` (multi-stage Go + Vite build → slim runtime).
- `docker-compose.yml` (`app`, `postgres`, `worker`, `scheduler`).
- `Makefile` (`up`, `down`, `dev`, `test`, `lint`, `fmt`, `migrate`, `seed`, `refresh`).
- `.github/workflows/ci.yml` (`go vet`, `golangci-lint`, `go test -race`, `npm run types:check`, `npm run build`).
