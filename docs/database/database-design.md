# Database Design — Hyaku-meizan Board

**Engine:** PostgreSQL 17 (`DATABASE_URL` on host port `5434` in local Docker Compose).  
**Status:** Synced with `database/migrations/` through **Unit 2**. Planned tables are marked `PLANNED`.

---

## 1. Current Tables

### `mountains`
Reference dataset of all 100 Nihon Hyaku-meizan peaks (`database/migrations/2026_12_04_000001_create_mountains_table.go`).

| Column | Type | Constraints / Default | Notes |
| :--- | :--- | :--- | :--- |
| `id` | `bigint` | PK, auto-increment | 1..100 |
| `name_en` | `varchar` | NOT NULL | English peak name |
| `name_ja` | `varchar` | NOT NULL | Japanese kanji name |
| `reading` | `varchar` | NOT NULL | Hiragana reading |
| `elevation_m` | `integer` | NOT NULL | True summit elevation (m) |
| `lat` | `double precision` | NOT NULL | Summit latitude (WGS84) |
| `lon` | `double precision` | NOT NULL | Summit longitude (WGS84) |
| `prefecture` | `varchar` | NOT NULL | Prefecture(s) |
| `range` | `varchar` | NOT NULL | Mountain range |
| `region` | `varchar` | NOT NULL, indexed | Region (`Hokkaido`, `Tohoku`, etc.) |
| `created_at` | `timestamp` | NOT NULL | |
| `updated_at` | `timestamp` | NOT NULL | |

- **Indexes:** `region`.
- **Relations:** `has_many` `forecast_snapshots`; `has_one,of_many=latest` `latest_snapshot`.
- **Invariants:** Exactly 100 static rows seeded from `database/seeders/mountains.json`; coordinates within Japan's bounding box (`24–46°N, 122–146°E`).

---

### `forecast_snapshots`
Point-in-time Open-Meteo summit weather snapshots (`2026_12_04_000002_create_forecast_snapshots_table.go` + `2026_12_05_000001_expand_forecast_snapshots_table.go`).

| Column | Type | Constraints / Default | Notes |
| :--- | :--- | :--- | :--- |
| `id` | `bigint` | PK, auto-increment | |
| `mountain_id` | `bigint` | FK -> `mountains.id` (`CASCADE`), NOT NULL | |
| `fetched_at` | `timestamp` | NOT NULL | UTC fetch timestamp |
| `temp_c` | `double precision` | NOT NULL | Summit 2m temp (°C) |
| `apparent_temp_c` | `double precision` | NOT NULL, default `0` | Apparent temp (°C) |
| `wind_speed_ms` | `double precision` | NOT NULL | 10m wind speed (m/s) |
| `wind_gust_ms` | `double precision` | NOT NULL, default `0` | 10m wind gusts (m/s) |
| `wind_700hpa_ms` | `double precision` | NOT NULL, default `0` | 700 hPa wind proxy (m/s) |
| `precip_mm` | `double precision` | NOT NULL, default `0` | Hourly precipitation (mm) |
| `precip_prob_pct` | `integer` | NOT NULL, default `0` | Precipitation probability (%) |
| `snowfall_cm` | `double precision` | NOT NULL, default `0` | Hourly snowfall (cm) |
| `snow_depth_cm` | `double precision` | NOT NULL, default `0` | Snow depth on ground (cm) |
| `cloud_cover_pct` | `integer` | NOT NULL, default `0` | Total cloud cover (%) |
| `visibility_m` | `integer` | NOT NULL, default `0` | Visibility (m) |
| `freezing_level_m` | `integer` | NOT NULL | Freezing level height (m) |
| `weather_code` | `integer` | NOT NULL | WMO weather code |
| `weekend_payload_json` | `text` | NOT NULL, default `''` | Serialised hourly Sat+Sun slice |
| `created_at` | `timestamp` | NOT NULL | |
| `updated_at` | `timestamp` | NOT NULL | |

- **Indexes:** `(mountain_id, fetched_at)`.
- **Relations:** `belongs_to` `mountain`.
- **Invariants:** One snapshot inserted per mountain per successful 3-hourly `RefreshRegionBatch` run; failed refreshes insert nothing so prior snapshots remain intact.

---

### `users` & `sessions`
Authentication and session tables (`0001_01_01_000000_create_users_table.go` via `schema.Create` + `session.CreateTable`).

| Column (`users`) | Type | Constraints | Notes |
| :--- | :--- | :--- | :--- |
| `id` | `bigint` | PK, auto-increment | |
| `name` | `varchar` | NOT NULL | |
| `email` | `varchar` | UNIQUE, NOT NULL | |
| `email_verified_at` | `timestamp` | NULLABLE | |
| `password` | `varchar` | NOT NULL | Bcrypt hash |
| `remember_token` | `varchar` | NULLABLE | |
| `created_at`, `updated_at` | `timestamp` | NOT NULL | |

### Framework Tables (`cache`, `jobs`)
Managed by `go.laravel.com`:
- `cache` / `cache_locks` (`0001_01_01_000001_create_cache_table.go` -> `cache.CreateTables`)
- `jobs` / `job_batches` / `failed_jobs` (`0001_01_01_000002_create_jobs_table.go` -> `queue.CreateTables`)

---

## 2. Planned Tables (`PLANNED`)

### `season_windows` (`PLANNED — Unit 3`)
- 1:1 curated season/closure metadata per mountain: `id`, `mountain_id` (unique FK), `typical_start` (MM-DD), `typical_end` (MM-DD), `winter_closed` (bool), `restricted` (bool), `restriction_note` (text), `official_url` (varchar), timestamps.

### `weekend_scores` (`PLANNED — Unit 3`)
- Computed weekend signal per mountain/snapshot: `id`, `mountain_id` (FK), `snapshot_id` (FK), `score` (0–100), `badge` (`good`/`mixed`/`poor`/`closed`), `reasons_json` (text), `computed_at` (timestamp), timestamps.

### `climbs` (`PLANNED — Unit 5`)
- Personal quest log: `id`, `mountain_id` (FK), `climbed_at` (date), `spot_guide_url` (varchar), `video_url` (varchar), `notes` (text), timestamps.
