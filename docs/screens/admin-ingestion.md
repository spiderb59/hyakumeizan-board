# Screen Design — Admin Ingestion (`PLANNED — Unit 6`)

**Status:** `PLANNED` (not yet implemented).

## 1. Purpose
Inspect Open-Meteo ingestion health per region batch and trigger a manual refresh on demand.

## 2. Planned Layout & Components
- `resources/js/pages/Admin/Ingestion.vue`: per-region table showing last `fetched_at`, snapshot count, stale indicator (> 3h), and a `"Refresh now"` action button.

## 3. Data & Interactions
- Reads latest `forecast_snapshots` grouped by `mountains.region`.
- `"Refresh now"` (`POST /admin/ingestion/refresh`) dispatches `jobs.RefreshRegionBatch` onto the queue (same path as `weather:refresh`).

## 4. States
- **Healthy / Stale Warning / Refresh Queued Flash / Error**.
