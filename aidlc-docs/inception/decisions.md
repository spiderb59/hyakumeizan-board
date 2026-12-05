# Architectural Decision Records — Hyaku-meizan Board

## ADR-001: Vue 3 via Inertia (Unit 0 Spike, React Fallback)
- **Status:** Accepted (gated on Unit 0 spike)
- **Context:** Laravel for Go ships Inertia v3 with a React starter only. Shital prefers Vue 3 for this frontend.
- **Decision:** Swap `@inertiajs/react` for `@inertiajs/vue3` in Unit 0 as an explicit spike. If the swap fights Vite Plus or Inertia internals beyond ~1 day, fall back to the React starter.
- **Consequences:** `vue` skill supersedes `inertia-frontend` (React) once the spike passes; backend remains completely agnostic.

## ADR-002: PostgreSQL via Docker Compose
- **Status:** Accepted
- **Context:** Choice between SQLite (zero-daemon) and PostgreSQL (framework default, production-shaped, supports concurrent worker + web + scheduler).
- **Decision:** Use PostgreSQL via `docker-compose.yml` and `Makefile` (`make up`).
- **Consequences:** Clone-and-run requires Docker, which is standard for local dev and matches CI.

## ADR-003: Snapshot-Based Weather Ingestion (Not Live-On-Read)
- **Status:** Accepted
- **Context:** Calling Open-Meteo on page load would add latency, risk rate limits, and break offline/stale resilience.
- **Decision:** Refresh all 100 peaks every 3 hours via `weather:refresh` → queued region-batch jobs → `ForecastSnapshot` + `WeekendScore` tables + cached board payload.
- **Consequences:** `GET /` serves from cache in < 300 ms; failed refreshes degrade gracefully to stale-labelled snapshots.

## ADR-004: Small Authenticated Admin Panel Included
- **Status:** Accepted
- **Context:** 100 `SeasonWindow` rows and `Climb` quest entries need ongoing curation, and the portfolio benefits from exercising Laravel for Go's auth/session/validation stack.
- **Decision:** Include a tight, single-admin `/admin` panel in Unit 6 (Season Windows CRUD, Climbs CRUD, Ingestion status + manual refresh).
- **Consequences:** No public registration/accounts; all admin routes feature-tested behind auth middleware.

## ADR-005: AIDLC Classic (v1) in Antigravity
- **Status:** Accepted
- **Context:** AIDLC v2 (`awslabs/aidlc-workflows` main) does not support Antigravity in its harness list.
- **Decision:** Use AIDLC classic v1 (`v1.0.1` tag), wired via `.agents/rules/ai-dlc.md` and `.aidlc/aidlc-rules/`, with `aidlc-docs/audit.md` and stage approval gates.
- **Consequences:** Flip condition: migrate to AIDLC v2 if AWS ships official Antigravity support.

## ADR-006: Zero-Cost, Not-Hosted Practice Scope
- **Status:** Accepted
- **Context:** Open-Meteo's free tier is non-commercial only. This project is an unhosted, non-commercial portfolio repository.
- **Decision:** Use Open-Meteo free tier (`jma_seamless`) with CC BY 4.0 attribution in README and footer, and golden fixtures in tests.
- **Consequences:** If ever hosted/monetised in the future, upgrading to an Open-Meteo paid plan is required (documented as a tripwire in README).

## ADR-007: Living Design Docs in `docs/` & Embedded Read-Only Admin Docs Viewer
- **Status:** Accepted (2026-12-05, Shital)
- **Context:** The codebase needs living architecture, database, screen, and API design docs (matching Travel & Transit's discipline) rather than relying solely on AIDLC stage artifacts.
- **Decision:** Design docs live in `docs/` (`architecture/`, `database/`, `screens/`, `api/`, `README.md`), are a **per-unit Definition of Done** in `CODING_STANDARDS.md`, and are embedded into the Go binary at build time (`//go:embed`) to be rendered read-only inside Unit 6's `/admin/docs` viewer (server-side markdown rendering, navigable by category).
- **Consequences:** Every unit PR must include its `docs/` delta; docs are never edited from the admin UI and always match the running binary's code.
