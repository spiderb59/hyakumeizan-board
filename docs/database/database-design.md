# Database Design — Hyaku-meizan Board

**Engine:** PostgreSQL 17 (`DATABASE_URL` on host port `5434` in local Docker Compose).  
**Status:** Synced with `database/migrations/` through **Unit 5**.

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

### `season_windows`
Curated climbing season and restriction metadata (`2026_12_05_000002_create_season_windows_table.go`).

| Column | Type | Constraints / Default | Notes |
| :--- | :--- | :--- | :--- |
| `id` | `bigint` | PK, auto-increment | |
| `mountain_id` | `bigint` | UNIQUE FK -> `mountains.id` (`CASCADE`), NOT NULL | 1:1 with `mountains` |
| `typical_start` | `varchar` | NOT NULL | `MM-DD` start |
| `typical_end` | `varchar` | NOT NULL | `MM-DD` end |
| `winter_closed` | `boolean` | NOT NULL, default `false` | |
| `restricted` | `boolean` | NOT NULL, default `false` | Volcanic / official alert |
| `restriction_note` | `text` | NOT NULL, default `''` | |
| `official_url` | `varchar` | NOT NULL | Official park / JMA URL |
| `created_at`, `updated_at` | `timestamp` | NOT NULL | |

- **Relations:** `belongs_to` `mountain`.
- **Invariants:** Exactly 100 curated rows seeded from `database/seeders/season_windows.json`.

---

### `weekend_scores`
Computed transparent weekend signal per snapshot (`2026_12_05_000003_create_weekend_scores_table.go`).

| Column | Type | Constraints / Default | Notes |
| :--- | :--- | :--- | :--- |
| `id` | `bigint` | PK, auto-increment | |
| `mountain_id` | `bigint` | FK -> `mountains.id` (`CASCADE`), NOT NULL | |
| `snapshot_id` | `bigint` | FK -> `forecast_snapshots.id` (`CASCADE`), NOT NULL | |
| `score` | `integer` | NOT NULL | `0..100` |
| `badge` | `varchar` | NOT NULL | `good` / `mixed` / `poor` / `closed_winter` / `restricted` |
| `reasons_json` | `text` | NOT NULL | JSON array of human-readable reasons |
| `computed_at` | `timestamp` | NOT NULL | |
| `created_at`, `updated_at` | `timestamp` | NOT NULL | |

- **Indexes:** `(mountain_id, computed_at)`.
- **Relations:** `belongs_to` `mountain`, `belongs_to` `snapshot`.

---

### `climbs`
Personal Hyaku-meizan quest log (`2026_12_05_000004_create_climbs_table.go`).

| Column | Type | Constraints / Default | Notes |
| :--- | :--- | :--- | :--- |
| `id` | `bigint` | PK, auto-increment | |
| `mountain_id` | `bigint` | UNIQUE FK -> `mountains.id` (`CASCADE`), NOT NULL | 1:1 with `mountains` |
| `climbed_at` | `date` | NOT NULL | Ascent date |
| `spot_guide_url` | `varchar` | NOT NULL, default `''` | Travel & Transit spot guide link |
| `video_url` | `varchar` | NOT NULL, default `''` | YouTube / video link |
| `notes` | `text` | NOT NULL, default `''` | Personal climb notes |
| `created_at`, `updated_at` | `timestamp` | NOT NULL | |

- **Relations:** `belongs_to` `mountain`.
- **Invariants:** Seeded with Mountain #1 (`Odaigahara`).

*(All planned v1 tables are now implemented.)*
