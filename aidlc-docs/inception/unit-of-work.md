# Units of Work — Hyaku-meizan Board

> **Gate rule:** No Construction unit begins without Shital's explicit gate approval. Every unit follows **TDD** (`red -> green -> refactor`, failing test committed first).

## Dependency Order (DAG)

```mermaid
flowchart TD
    U0["Unit 0: Walking Skeleton + Vue Spike + Docker/Makefile/CI/TDD"] --> U1["Unit 1: 100-Mountain Dataset"]
    U1 --> U2["Unit 2: Weather Ingestion (Open-Meteo)"]
    U1 --> U3["Unit 3: Weekend Scoring + Season Curation"]
    U2 --> U3
    U3 --> U4["Unit 4: Board UI + Public JSON API"]
    U1 --> U5["Unit 5: Quest Layer (Climbs)"]
    U5 --> U4
    U3 --> U6["Unit 6: Admin Panel"]
    U5 --> U6
    U2 --> U6
    U4 --> U7["Unit 7: Hardening + README + Operations"]
    U6 --> U7
```

---

## Unit 0 — Walking Skeleton + Vue Spike + Scaffolding
**Scope (all infra/tooling gated here, not created during Inception):**
- Swap `@inertiajs/react` for `@inertiajs/vue3` (explicit go/no-go gate; fallback: React starter).
- One hard-coded mountain rendered end-to-end (DB -> Inertia -> Vue row) via `laravel dev`.
- `Makefile` (`up`, `down`, `dev`, `test`, `lint`, `fmt`, `migrate`, `seed`, `refresh`), `Dockerfile` (multi-stage), `docker-compose.yml` (`app`, `postgres`, `worker`, `scheduler`), `.github/workflows/ci.yml`, `golangci-lint` config, and TDD/golden-fixture test harness.
**Tests-first outline:**
- Feature test: `GET /` returns HTTP 200 with Inertia Vue component and the hard-coded mountain prop.
- CI smoke check: `go vet`, `golangci-lint`, `go test -race`, `npm run types:check`.

## Unit 1 — The 100-Mountain Dataset
**Scope:**
- Harvest & validate all 100 peaks (JA Wikipedia + Wikidata + EN Wikipedia), resolve multi-summit volcanic complexes, cross-check elevations.
- `Mountain` model, migration, versioned `mountains.json` / seeder.
**Tests-first outline:**
- Dataset integrity test: exactly 100 unique rows, coordinates within Japan's bounding box (`24°–46°N, 122°–146°E`), non-empty EN/JA names and readings, elevations > 0 and within tolerance of source.

## Unit 2 — Weather Ingestion (Open-Meteo)
**Scope:**
- `openmeteo.Client` (batched lat/lon, summit `elevation`, `models=jma_seamless`, `freezing_level_height`, 700 hPa wind).
- `ForecastSnapshot` model & migration.
- `weather:refresh` scheduled command (every 3h) + `RefreshRegionBatch` queued job (unique, retry with backoff, stale fallback on failure).
**Tests-first outline:**
- Golden-fixture parser test + `FuzzParseOpenMeteoResponse`.
- Client unit test with `httptest.Server` verifying `elevation` param and batching.
- Job/command test with `queuetest.New` verifying batch dispatch and that failed fetch preserves prior snapshot.

## Unit 3 — Weekend Scoring + Season Curation
**Scope:**
- Pure `scoring.EvaluateWeekend(snapshot, mountain, season)` function + `WeekendScore` model/migration.
- Curated 100-row `SeasonWindow` dataset (sourced from official park/prefectural/JMA pages) + model/migration/seeder.
**Tests-first outline:**
- Table-driven unit tests for `EvaluateWeekend` (Good >= 70, Mixed 40–69, Poor < 40, ice risk when freezing level < summit with precip, closed/restricted override).
- `FuzzEvaluateWeekend` ensuring score stays bounded `[0, 100]` and never panics on extreme inputs.
- Seeder test: 100 `SeasonWindow` rows linked 1:1 to `Mountain`.

## Unit 4 — The Board UI + Public JSON API
**Scope:**
- Cached board payload service (`< 150 KB`, `< 300 ms`), invalidated on refresh/admin edits.
- `GET /`, `GET /api/mountains`, `GET /api/mountains/{id}`.
- Vue 3 board (`BoardTable`, `BoardCards`, `MountainRow`, `WeekendBadge` with reasons popover, `StatusChip`, `UpdatedAt` with stale state, client-side filters/search/sort), Fraunces/paper/pine/vermillion design tokens, accessibility pass, Open-Meteo CC BY 4.0 footer.
**Tests-first outline:**
- Feature tests for `/`, `/api/mountains`, `/api/mountains/{id}` (payload shape, cache hit/invalidation, 404 on unknown mountain).
- Vitest unit tests for client-side filtering/sorting logic + Playwright verification at gate.

## Unit 5 — Quest Layer
**Scope:**
- `Climb` model & migration, seeded with Mountain #1 (**Ōdaigahara**) + links to Travel & Transit spot guide and video.
- `QuestProgress` header (`1 / 100`) and row markers live on the board.
**Tests-first outline:**
- Feature test verifying `QuestProgress` count and climb links in board + `/api/mountains/{id}` payload.

## Unit 6 — Admin Panel
> **Scope Change (2026-12-05, Shital):** Added read-only **Admin Docs Viewer** rendering `docs/` embedded at build time (`//go:embed`) and rendered server-side by category (Architecture / Database / Screens / API).

**Scope:**
- Session auth (single admin user), login/logout.
- Season Windows CRUD, Climbs CRUD, Ingestion screen (batch status + manual `"Refresh now"` trigger), read-only Mountains list.
- **Docs Viewer (read-only)**: embeds `docs/` at build time, renders markdown server-side, navigable by category (`Architecture`, `Database`, `Screens`, `API`), no in-admin editing.
- Cache invalidation on SeasonWindow/Climb mutations; absent-input guard on updates.
**Tests-first outline:**
- Feature tests: unauthenticated `/admin/*` redirects to login; authenticated CRUD for SeasonWindows and Climbs; PATCH with omitted optional fields does not clear unrelated data; manual refresh dispatches queued jobs; `/admin/docs` renders embedded markdown by category and returns 404 for unknown paths.

## Unit 7 — Hardening + README + Operations
**Scope:**
- Rate limiting on `/api/*`, custom error pages, framework tracing/observability.
- Production-grade `README.md` (60-second pitch, architecture diagram, two-command local run, Open-Meteo CC BY 4.0 + dataset credits, future hosting/commercial tripwire note, `aidlc-docs/` link).
- Final full-test & lint pass on `main`.
**Tests-first outline:**
- Rate-limit feature test on `/api/mountains` (429 after threshold) + error page rendering test.
