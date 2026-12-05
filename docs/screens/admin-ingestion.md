# Screen Design — Admin Ingestion

**Status:** Implemented in **Unit 6** (`resources/js/pages/Admin/Ingestion.vue`).

## 1. Purpose
Inspect Open-Meteo ingestion health per region batch and trigger a manual refresh on demand.

## 2. Visual Design Language (`CODING_STANDARDS.md` §10)
- Flat `bg-white border-sand` region status table inside `AdminLayout.vue`; `IBM Plex Mono` counts/timestamps, `pine` Fresh chip, `vermillion` Stale chip.

## 3. Data & Interactions
- `GET /admin/ingestion` (`IndexIngestion` — groups `mountains` + `latest_snapshot` by `region`).
- `POST /admin/ingestion/refresh` (`TriggerRefresh` — dispatches `jobs.RefreshRegionBatch` per distinct region).

## 4. States
- **Fresh / Stale (`> 3h`) / Refresh Queued Flash**.
