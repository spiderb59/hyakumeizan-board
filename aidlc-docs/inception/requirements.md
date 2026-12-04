# Requirements — Hyaku-meizan Board

**Source:** [intent-plan.md](intent-plan.md) & Project Kickoff (4 Dec 2026)  
**Scope:** Local-only practice/portfolio repository. Not hosted; zero paid APIs.

---

## 1. Functional Requirements

### FR-1: The Board (`GET /`)
- Single public page listing all **100 Famous Mountains of Japan** (*Nihon Hyaku-meizan*).
- Each row/card displays:
  - Peak name (English + Japanese + reading), prefecture(s), mountain range, elevation (m).
  - **Summit weather now**: temperature (°C), apparent temperature, summit-level wind + gusts (m/s), weather condition, snow depth / snowfall where relevant.
  - **Weekend signal**: three-state badge (`Good` / `Mixed` / `Poor`) for the upcoming Saturday–Sunday daylight window, with top contributing reasons visible on hover/expand (e.g., `"wind 18 m/s"`, `"rain Sat PM"`).
  - **Season status**: `In season` / `Shoulder` / `Closed (winter)` / `Restricted` (e.g., volcanic alert), from curated `SeasonWindow` data.
  - **Quest marker**: indicates whether Shital has climbed the peak (`✓`), linking to his Travel & Transit spot guide and video.
- Client-side instant filtering & sorting over the 100 rows:
  - Filter by region/prefecture, season status, weekend signal, `"snow peaks only"`, and text search (EN/JA name).
  - Sort by elevation, weekend score, or ID/region.
- Displays a `"Last updated"` timestamp; stale snapshots (> 3h) are clearly labelled, never hidden.
- Displays Open-Meteo **CC BY 4.0** attribution in the footer.

### FR-2: Public JSON API
- `GET /api/mountains` — returns the same cached 100-peak board payload as JSON (with current snapshot, weekend score + reasons, season status, and climb status).
- `GET /api/mountains/{id}` — returns a single mountain's full current snapshot, weekend score breakdown, season window, and climb log entry (if any).
- Rate-limited in Unit 7.

### FR-3: 100-Mountain Dataset
- Static, versioned seed dataset (`100` rows): `{id, name_en, name_ja, reading, elevation_m, lat, lon, prefecture, range}`.
- Sourced from JA Wikipedia (日本百名山), Wikidata (summit coordinates), and EN Wikipedia, with human validation for multi-summit volcanic complexes and elevation cross-check against Open-Meteo grid elevation.

### FR-4: Batched Weather Ingestion (`weather:refresh`)
- Scheduled command `weather:refresh` runs every **3 hours** (~8 rounds/day).
- Dispatches queued, unique-per-batch jobs (grouped by region) to call the **Open-Meteo** forecast API:
  - `models=jma_seamless` (JMA MSM ~5 km over Japan blended with global).
  - Requests each peak's `lat`/`lon` **with `elevation` set to the true summit elevation**.
  - Variables: temperature, apparent temperature, wind speed + gusts (plus 700 hPa wind as high-peak summit proxy), precipitation, snowfall, snow depth, cloud cover by level, visibility, weather code, and **`freezing_level_height`**.
- Normalises responses, persists `ForecastSnapshot` rows, recomputes `WeekendScore` rows, and invalidates the cached board payload.
- Retries with backoff on transient failure; a failed refresh leaves the previous snapshot intact and stale-labelled.

### FR-5: Transparent Weekend-Scoring Rule
- Evaluates upcoming Saturday–Sunday daylight hours from the latest `ForecastSnapshot`:
  - Starts at `100`; subtracts penalties for precipitation probability/amount, summit wind (sustained + gusts), poor visibility, thunderstorm weather codes, freezing level far below summit with precipitation (ice risk), and extreme apparent temperature.
  - Thresholds: `>= 70` **Good** · `40–69` **Mixed** · `< 40` **Poor**.
  - Out-of-season / closed / restricted status overrides the weekend badge to the season status.
- Implemented in one documented, pure Go function returning `(score, badge, reasons[])`.

### FR-6: Curated Season Windows
- `SeasonWindow` records per mountain: `{typical_start, typical_end, winter_closed, restricted, restriction_note, official_url}`.
- Initial 100 rows seeded from official park/prefectural/JMA sources; editable via Admin.

### FR-7: Personal Quest Layer (`Climb`)
- Tracks Shital's climbs (`mountain_id`, `climbed_at`, `spot_guide_url`, `video_url`, `notes`).
- Seeded with Mountain #1 (**Ōdaigahara**), displaying `1 / 100` progress in the `QuestProgress` header.

### FR-8: Small Authenticated Admin Panel
- Protected by Laravel for Go session authentication (single admin user).
- Capabilities:
  - **Season Windows** CRUD per mountain.
  - **Climbs** CRUD (quest log).
  - **Ingestion** status screen (last refresh per region batch, snapshot counts, manual `"Refresh now"` trigger dispatching queued jobs).
  - Read-only **Mountains** dataset list.

### FR-9: Explicit Exclusions (v1)
- No public user accounts or community climb tracking.
- No GPX/trail routing or per-trail condition reports.
- No SSR (`INERTIA_SSR=false` for v1).
- No paid APIs, no cloud hosting/deployment.

---

## 2. Non-Functional Requirements

| ID | Category | Requirement |
| :--- | :--- | :--- |
| **NFR-1** | Performance | Cached board `GET /` server response < 300 ms; JSON payload < 150 KB. |
| **NFR-2** | Freshness | Weather snapshots refreshed every <= 3 hours; age always visible on UI. |
| **NFR-3** | Cost | **Zero cost.** Open-Meteo free non-commercial tier only; no paid services. |
| **NFR-4** | Hosting | **Not hosted.** Deliverable is a public GitHub repo runnable locally in two commands (`make up && make dev`). |
| **NFR-5** | Database | **PostgreSQL** (via Docker Compose locally and in CI). |
| **NFR-6** | Tooling | Multi-stage `Dockerfile`, `docker-compose.yml` (app, Postgres, worker, scheduler), and `Makefile` as single entry point. |
| **NFR-7** | Testing | **TDD** in every unit (failing test committed first); unit tests for scorer/normaliser, feature tests per endpoint, golden-fixture tests (no live Open-Meteo calls in CI/tests), Go fuzz tests for parser & scorer. |
| **NFR-8** | CI Gates | `go vet ./...`, `golangci-lint run`, `go test -race ./...`, `npm run types:check` must all pass on every PR. |
| **NFR-9** | Code Quality | `CODING_STANDARDS.md` enforced: eager loading (`With`), no panic in services, `errgroup` + context cancellation, short one-line *why* comments, ADRs in `aidlc-docs/`. |
| **NFR-10** | Accessibility | Semantic HTML table/cards, keyboard navigation, WCAG AA contrast, no-emoji iconography. |
