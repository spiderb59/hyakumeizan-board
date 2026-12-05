# Hyaku-meizan Board

A weekend conditions board for all **100 Famous Mountains of Japan (Nihon Hyaku-meizan / 日本百名山)** — combining live elevation-aware summit forecasts from Open-Meteo (`jma_seamless`), a transparent "good this weekend?" score, curated season/closure windows, a personal climb log (quest layer), and an authenticated admin panel with an embedded design-docs viewer.

Built with **Laravel for Go (`go.laravel.com`)**, **Vue 3 + Inertia v3 + Tailwind CSS**, and **PostgreSQL 17**. Local-first, single-binary, zero paid APIs.

---

## Architecture

```mermaid
flowchart LR
    OM["Open-Meteo API<br/>(jma_seamless, CC BY 4.0)"] -->|3h schedule / manual refresh| W["Queue Worker<br/>RefreshRegionBatch"]
    W -->|Normalise + score| DB[(PostgreSQL 17)]
    W -->|Invalidate| C["Board Cache<br/>(board:payload:v1)"]
    DB --> B["Board Service<br/>(services/board)"]
    C --> B
    B --> WEB["GET /<br/>Inertia + Vue 3 Board"]
    B --> API["GET /api/mountains<br/>(60 req/min rate limit)"]
    ADM["/admin/*<br/>(auth.Authenticate)"] --> DB
    ADM --> DOCS["Embedded docs/<br/>(//go:embed + goldmark)"]
```

---

## Quick Start (Two Commands)

Prerequisites: **Go 1.25+**, **Node 22+**, **Docker** (for PostgreSQL 17).

1. **Start Postgres, run migrations, and seed the 100 peaks + curated season windows:**
   ```bash
   make up && make migrate && make seed
   ```
2. **Start the full-stack dev runner (Go server, queue worker, Vite SSR/HMR):**
   ```bash
   make dev
   ```
   Optional: pull live summit forecasts from Open-Meteo right away:
   ```bash
   make refresh
   ```

- **Public Board:** http://localhost:8000
- **Public JSON API:** http://localhost:8000/api/mountains
- **Admin Panel:** http://localhost:8000/admin/login (`admin@hyakumeizan.local` / `password` from the local seeder)

### Useful Commands
- `make test` — `go test -race ./...` and `npm run types:check`
- `make lint` — `go vet ./...`, `golangci-lint run`, and `npm run check`
- `npm test` — frontend Vitest unit tests (`vp test run`)
- `make down` — stop Docker containers

---

## Data Sources & Attribution

- **Weather Forecasts:** [Open-Meteo](https://open-meteo.com/) (`jma_seamless` model with summit elevation, freezing level height, and 700 hPa wind), used under **CC BY 4.0**.
- **100-Mountain Dataset:** Cross-checked from Japanese & English Wikipedia, Wikidata, and elevation references (`database/seeders/mountains.json`).
- **Season & Closure Windows:** Curated from official Japanese national park, prefectural, and JMA volcano advisory sources (`database/seeders/season_windows.json`).

> [!NOTE]
> **Future Hosting / Commercial Tripwire:** Open-Meteo's free tier is for non-commercial use only. If this project is ever hosted publicly with commercial traffic or monetization, switch to a commercial Open-Meteo plan or paid weather provider before launch.

---

## Documentation

- **Living Design Docs:** [docs/](docs/README.md) (Architecture, Database Design, Screen Designs, API Design — also viewable read-only at `/admin/docs` when signed in).
- **AI-DLC Project History & ADRs:** [aidlc-docs/](aidlc-docs/aidlc-state.md)
