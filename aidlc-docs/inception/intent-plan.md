# Hyaku-meizan Board — Concept & Complete Build Plan
**100 Famous Mountains of Japan — conditions board**
Stack: Laravel for Go (backend) + Vue 3 / Inertia (frontend) · Built under AIDLC, orchestrated with connectors + custom skills
Drafted 4 Dec 2026 · Status: plan for Shital's approval (Inception gate 0)

> **SCOPE — set by Shital, 4 Dec 2026:** this is a **practice / portfolio
> project**. It will **NOT be hosted** and will use **no paid APIs**. The
> deliverable is a public GitHub repository that runs locally
> (`laravel dev`), with green tests and CI. Everything in this plan is
> written to that scope; the concept is designed so it *could* be hosted
> later, but hosting is not part of this build.
>
> **QUALITY BAR — set by Shital, 4 Dec 2026:** practice in hosting only.
> In every other respect this is built as a **professional product**:
> TDD throughout, Docker-containerised dev environment, a Makefile as
> the single entry point, documentation by code, short comments,
> production-grade README and audit trail. "Not just a project for
> test" — a reviewer should be unable to tell it was never deployed.

---

## PART 1 — THE CONCEPT

### One line
One public page that lines up **all 100 of Japan's famous mountains** — the
Nihon Hyaku-meizan — each with **live summit weather, a "good this weekend?"
signal, and its season status** — built by a man who is climbing them himself.

### Why this, why him, why now
- **The gap is real.** Research confirmed no free, public, single-page board
  covers all 100 peaks with summit weather + a weekend signal + season
  status. tenkura rates mountains A/B/C per-peak (Japanese only, no board,
  no season layer); tenki.jp's deep forecasts are a paid app; YAMAP owns
  records/badges but publishes no open board. The *set-as-a-board* framing
  is unclaimed.
- **It compounds his existing assets.** The 100 Mountains quest is already
  his flagship content series (Ōdaigahara = Mountain 1 of 100). The board
  is the series' permanent home and scoreboard — every climb lights up a
  row, every row is a video waiting to happen.
- **It is a portfolio piece.** A public repo with a real product inside —
  proof of Go, concurrency, API design and product judgment for the
  travel-tech job switch, readable by any recruiter who opens it. Being
  early on Laravel for Go (beta released 2 Dec 2026) makes the pool of
  people with a complete app on it very small. (Per the scope note: repo
  only, no hosting — the code, tests, audit trail and README carry the
  whole impression, so they are treated as the product's surface.)

### The product (v1 scope — deliberately tight)
**The Board (one page, `/`):**
- A table/grid of all 100 mountains: name (EN + JP), prefecture, elevation.
- Per mountain, refreshed automatically:
  - **Summit weather now:** temperature, wind (summit-level), weather
    condition, snow on the ground where relevant.
  - **Weekend signal:** a three-state badge — **Good / Mixed / Poor** —
    for the coming Saturday–Sunday, computed by a transparent scoring rule
    (Part 2.4), with the reasons visible on hover/expand ("wind 18 m/s",
    "rain Sat PM"). Never a black box.
  - **Season status:** In season / Shoulder / Closed–winter / Restricted
    (volcanic etc.), from the curated dataset (Part 2.3).
- Filters that make it a tool, not a poster: by region, by status, by
  weekend signal, "snow peaks only", search by name. Sort by elevation.
- **Quest layer:** Shital's climbed mountains are marked (✓ 1/100 to
  start — Ōdaigahara), each linking to his spot guide on Travel & Transit
  and his video. This is the part no competitor can copy.
- A "last updated" timestamp on the page; stale data is labelled, never
  hidden.

**Mountain detail (v1.1, only if v1 lands well):** 7-day summit outlook,
freezing level vs summit elevation (rain-vs-snow line), season window,
his climb log entry when it exists.

**Explicitly NOT in v1:** user accounts, user climb tracking (YAMAP owns
that habit), route/GPX data, per-trail conditions, an app. The board is a
lens on the 100, not a platform.

### Name / identity (decision for Shital — Inception gate)
Working title: **Hyaku-meizan Board**. Alternatives: "100 Peaks JP",
"Meizan Conditions". No domain — the GitHub repo is its home. Design: his
own language from Travel & Transit (Fraunces + paper/pine/vermillion) so
the two properties feel like siblings.

---

## PART 2 — DATA (the honest part: weather is an API, status is curation)

### 2.1 The mountain dataset (one-time build, then static)
No single source has everything; the dataset is assembled once, by hand,
the same way Travel & Transit treats reference data:
- **JA Wikipedia (日本百名山):** the full table — JP name, reading,
  elevation, range, prefecture(s) for all 100.
- **Wikidata:** summit coordinates (lat/lon) per peak, harvested in bulk.
- **EN Wikipedia:** English name spellings.
- **Validation pass (required):** ~5–8 entries are volcanic *complexes*
  (Akan, Daisetsuzan…) with several summits — a human picks the canonical
  summit point for each. Coordinates are sanity-checked against elevation
  (the weather API returns its grid elevation; a big mismatch flags a
  wrong point).
- Output: one versioned seed file (`mountains.json` / seeder) in the repo:
  100 rows × {id, name_en, name_ja, reading, elevation_m, lat, lon,
  prefecture, range}. Public, inspectable, correctable by PR — the dataset
  itself is part of the portfolio.

### 2.2 Weather — Open-Meteo
- **API:** Open-Meteo forecast API, `models=jma_seamless` (JMA MSM ~5 km
  over Japan blended with the global model) for Japan-grade forecasts.
- **The mountain recipe** (this is the craft): request each summit's
  lat/lon **with the `elevation` parameter set to the true summit
  elevation** (Open-Meteo explicitly supports this for peaks), and pull:
  temperature + apparent temperature, wind + gusts (plus 700 hPa wind —
  ≈3,000 m — as the summit-wind proxy on high peaks), precipitation,
  snowfall, snow depth, cloud cover by level, visibility, weather code,
  and **`freezing_level_height`** — the rain/snow line, the single most
  decision-relevant number on a shoulder-season peak.
- **Batching:** lat/lon accept comma-separated lists — all 100 summits
  refresh in a handful of calls. Refresh every 3 hours → ~8 rounds/day.
  Trivial against quotas; responses stored as snapshots (the page never
  calls the API live).
- **Terms — resolved by the practice scope:** Open-Meteo's free tier is
  **non-commercial only** — and this project is non-commercial by
  definition (unhosted practice repo, no ads, no revenue), so the **free
  tier is legitimately sufficient**; no paid plan, no self-hosting.
  Data is CC BY 4.0 — the attribution line goes in the README and the
  page footer anyway (correct practice, and it documents the data
  source). Tests never call the live API (golden fixtures, Part 3.4), so
  quota is a non-issue; local demo runs stay far inside free limits.
  *If the board is ever hosted/monetised later, the paid tier becomes
  required at that point — noted, not bought.*

### 2.3 Season / status — curated, like his spot schedules
No API exists for "in season / closed" across 100 mountains — anyone who
tells you otherwise is scraping tenkura/YAMAP, which are closed products
(and scraping them is out: fragile + ToS). So status is **curated data**,
exactly the pattern Shital already runs on Travel & Transit spot
schedules:
- Per mountain, a season window row set: {typical season start/end,
  winter-closure flag, volcanic/restriction flag + note, official URL}.
- Sources: official park/prefectural/mountain pages (Fuji's official
  season, Ontake restrictions, JMA volcanic alert levels for the active
  few). ~100 rows, built once during Inception/Construction, re-checked
  each spring — a known, bounded chore, and the curation itself is a
  differentiator (nobody else maintains it openly).
- v1.1 candidate: JMA's published volcanic-alert feed for the volcanic
  subset only. Not in v1.

### 2.4 The weekend signal — a published, transparent rule
Score each mountain's Sat+Sun daylight hours from the forecast snapshot:
- Start at 100; subtract for: precipitation probability/amount, wind
  (sustained + gusts at summit level), visibility, thunderstorm codes,
  freezing level far below the summit with precipitation (ice risk),
  extreme apparent temperature.
- ≥70 **Good** · 40–69 **Mixed** · <40 **Poor**. Out of season overrides
  the badge to the season status (a perfect forecast doesn't open a
  closed mountain).
- The rule lives in one documented function, unit-tested, and the page
  shows the top reasons. When (not if) the rule is wrong, it's tunable in
  one place — and the tuning history is good content.

---

## PART 3 — ARCHITECTURE (Laravel for Go + Vue)

### 3.1 What the research established about the framework
- Laravel for Go: **beta** (first release 2 Dec 2026, v0.1.x), Go 1.27+,
  pre-1.0 breaking changes possible. It is a *new-app* framework — not a
  PHP migration target (per Laravel's own positioning).
- Present and documented: routing on `net/http`, models with a generic
  query builder (**eager loading only — no lazy loading**), migrations
  (Postgres/MySQL/SQLite), typed validation structs, **queues** (DB /
  Redis / SQS / Cloud), a real **scheduler** (cron-style, defined in
  `commands/schedule.go`), cache (memory/DB/Redis), sessions + auth,
  mail/notifications, broadcasting (Reverb-compatible), **durable
  workflows**, and `go test`-based testing with feature tests +
  RefreshDatabase.
- **Inertia is built in** and adapter-agnostic server-side — but the
  **starter ships React only**. Vue is *not* a CLI option yet; an
  independent hands-on test (3 Dec 2026) swapped in `@inertiajs/vue3`
  with a handful of file changes and confirmed deferred props, forms,
  validation errors and flash all work. → The plan treats the Vue swap
  as an explicit early spike with a go/no-go gate (Part 4, Unit 0).
- **Gaps to design around (no equivalents found):** no media library
  (fine — v1 has almost no uploads), no Scout-style search (the board's
  filtering is client-side over 100 rows — no search engine needed), no
  i18n/translations system (EN/JA fields are modelled manually as paired
  columns/structs — with only names + labels to translate, this is
  small).
- **Running it:** no deployment in this project's scope. It runs locally
  with `laravel dev` (web + queue worker + scheduler + Vite together);
  the app also compiles to a single binary, and Laravel Cloud supports
  Go apps — both noted as the *future* hosting path, neither used now.
  GitHub Actions (free tier) runs the test suite on every PR — that is
  this project's "operations" surface.
- **Agent support is built into the starter:** every app ships
  `AGENTS.md`, `CLAUDE.md`, `.agents/skills/` and version-matched docs
  in the module — the orchestration in Part 4 builds on these, not
  against them.

### 3.2 Backend shape (Go)
- **Models:** `Mountain` (the 100-row dataset), `ForecastSnapshot`
  (per mountain per refresh: the pulled variables + fetched_at),
  `SeasonWindow` (curated status rows), `WeekendScore` (computed, or
  computed on read from snapshots — decide in design; snapshots make the
  board fast and the history free), `Climb` (his quest log: mountain,
  date, links to Travel & Transit spot + video).
- **Ingestion:** a scheduled command `weather:refresh` (every 3h) that
  dispatches batched fetch jobs onto the queue (one job per region batch,
  ShouldBeUnique-style), each job: call Open-Meteo → normalise → store
  snapshot → recompute weekend scores. Failures retry with backoff; a
  failed refresh leaves the previous snapshot in place (stale-labelled).
- **API surface (Inertia props + a small public JSON API):**
  `GET /` board payload (all 100 rows with current snapshot + score +
  status — one cached response), `GET /api/mountains` (the same as
  public JSON — the "API design" portfolio surface), `GET /api/mountains/{id}`.
  Board payload is cached and only invalidated on refresh — page loads
  never wait on weather math.
- **Admin panel (added at Shital's request, 4 Dec):** yes — a small
  authenticated admin, because curation is this product's ongoing work
  and because it exercises the framework's auth stack end-to-end.
  Scope, kept tight: login (framework auth, single admin user — him);
  **Season Windows** CRUD per mountain (the curation surface);
  **Climbs** CRUD (the quest log: mountain, date, links); an
  **Ingestion** screen (last refresh per region batch, snapshot counts,
  a manual "refresh now" button that dispatches the same queued jobs);
  read-only mountain dataset list. Seed data still ships the initial
  100 season windows (bulk curation is faster as data); the admin is
  for the edits after. Admin routes sit behind auth middleware; every
  admin action gets a feature test like everything else.

### 3.3 Frontend shape (Vue 3 + Inertia)
- One page that earns its keep: the board. Server sends one payload;
  filtering/sorting/search are instant, client-side, over 100 rows.
- Components: `BoardTable` (desktop) / `BoardCards` (mobile),
  `MountainRow`, `WeekendBadge` (with reasons popover), `StatusChip`,
  `QuestProgress` (his 1/100 header — the personal hook, above the
  table), `UpdatedAt` (with stale state).
- Tailwind (ships with the starter) + his Fraunces/paper/pine design
  tokens. JP + EN names both shown — the board serves his Nepali +
  Japanese + international audience without a locale switcher in v1.
- SSR off for v1 (the board is a tool; SEO rides on the concept page
  copy + his socials). Revisit if search traffic matters.

### 3.4 Non-functional requirements (headline set)
- Board first paint from cache < 300 ms server time; payload < 150 KB.
- Weather freshness: ≤ 3 h old in season; page always shows its age.
- Cost: **zero.** Free Open-Meteo tier only; no paid services anywhere.
- Database: **PostgreSQL** (decided) — the framework's default and the
  production-shaped choice; Docker Compose provides it locally so the
  clone-and-run story stays one command (`make up`, then `make dev`).
- Everything testable: scoring rule + ingestion normaliser covered by
  unit tests; one feature test per endpoint; a "golden snapshot" test
  with a recorded Open-Meteo response so tests never call the live API.
  CI green on every PR is the quality gate a reviewer can see.
- **TDD (decided):** tests are written *before* the implementation in
  every Construction unit — red → green → refactor, with the failing
  test committed first so the git history itself shows the discipline.
  AIDLC's code-generation stage is executed in that order by rule.
- **Docker (decided):** a multi-stage Dockerfile (build the Go binary,
  ship a slim runtime image) + `docker-compose.yml` for the local
  stack (app, Postgres, queue worker, scheduler). The repo runs the
  same in Docker or bare-metal; CI uses the same images.
- **Makefile (decided):** the single entry point — `make up/down`
  (Docker), `make dev`, `make test` (incl. `-race`), `make lint`
  (golangci-lint), `make fmt`, `make migrate`, `make seed`,
  `make refresh` (manual weather pull). If a command matters, it is a
  make target; the README documents nothing else.
- **Documentation by code (decided):** the code is the documentation —
  godoc comments on exported symbols, the public JSON API documented
  from code annotations, ADRs in `aidlc-docs` for decisions, and
  **short comments only**: a comment earns its place by explaining
  *why* in one line; anything longer belongs in an ADR or gets
  rewritten as clearer code. No commented-out code, ever.

---

## PART 4 — THE BUILD: AIDLC, ORCHESTRATED (the part Shital specified)

### 4.1 The layering (how the pieces fit)
AIDLC is the **conductor**; connectors are the **hands**; skills are the
**craft**. The repo is the shared memory all three read and write.

- **AIDLC (conductor):** stage sequence, artifacts, question files,
  approval gates, audit trail — using the **classic AIDLC rules set**
  (awslabs/aidlc-workflows, markdown rules — the generation Shital
  already ran successfully on Travel & Transit), loaded as steering in
  the build agent. Every stage ends at **Shital's approval gate** — the
  loop that produced 249 audited entries on Travel is the loop here:
  AI plans → AI asks → Shital approves → AI builds.
  *(AIDLC v2 — a deterministic engine with 5 phases/33 stages — exists,
  but its official harness list does NOT include Antigravity, so it
  cannot run in Shital's seat today. The classic flow is therefore not
  just the default but the decision — see the tooling addendum, Part
  4B.1, for the full comparison and the condition that would flip it.)*
- **Connectors (hands):**
  - **GitHub connector** — the repo is public from commit one; each Unit
    of Work = a branch + PR linked to its `unit-of-work.md`; reviews and
    CI results flow through the connector; releases/deployments tracked
    as PRs to the production branch. (This is the same connector already
    verified live on spiderb59's account.)
  - **Muse's browser + live sources** — dataset harvesting and
    verification (Wikipedia/Wikidata/Open-Meteo docs), and post-deploy
    live checks of the board.
  - **Open-Meteo** is reached by the *application*, not the agent — the
    agent only needs its docs at design time.
- **Skills (craft)** — *updated by the tooling addendum (Part 4B.4):
  the framework's own bundled skills + adopted community skills cover
  most of this; only thin project overlays are custom-written. The
  original from-scratch plan below is kept for the overlay scope:*
  - `go-backend-conventions` (SKILL.md): Laravel Go idioms from the
    framework's own bundled docs — models with eager loading only,
    explicit DI in `services.go`, context-first state, typed validation
    structs, job/command patterns, scheduler registration, `go test` +
    feature-test conventions, gofmt/vet gates. Purpose: every generated
    file reads like the same senior Go engineer wrote it.
  - `vue-frontend-conventions` (SKILL.md): Inertia Vue 3 patterns
    (deferred props, forms + error handling), component structure and
    naming, Tailwind + the Fraunces/paper/pine token set, accessibility
    basics (the board is a data table — keyboard and contrast matter),
    no-emoji iconography.
  - These sit in the repo (`.agents/skills/` alongside the framework's
    own bundled skills) and are loaded inside the AIDLC stages that need
    them — AIDLC decides *when* code is written and *what artifact* must
    exist; the skills decide *how the code is written*.
  - A third skill joins at Operations: `board-curation` — the season
    window re-check procedure (sources, order, verification), so the
    yearly chore runs the same way every time.
- **Shital's own standards:** a short `CODING_STANDARDS.md` for this repo
  on day one (he already knows how to write one — Travel's is the
  template), including the clause today's bug earned: *never sync or
  delete based on input that may be absent.*

### 4.2 Phase plan (classic AIDLC, adapted)
**INCEPTION** (what/why — artifacts in `aidlc-docs/inception/`)
1. Workspace detection + this plan as the seed intent.
2. Requirements analysis → `requirements.md` (board behaviour, refresh
   cadence, scoring rule spec, NFRs from 3.4) — **gate**.
3. User stories → `stories.md` (hiker checking the weekend; Shital
   updating his quest; a visitor from TikTok) — **gate**.
4. Application design → `components.md` + ADRs in `decisions.md`
   (Vue-swap decision, SQLite-vs-Postgres for clone-and-run,
   snapshot-vs-compute-on-read) — **gate**.
5. Units generation → `unit-of-work.md` with the DAG below — **gate**.

**CONSTRUCTION** (per Unit: functional design → NFR design → code
generation (plan, then execute) → build & test → PR → **Shital gate**)
- **Unit 0 — Walking skeleton + Vue spike.** `laravel new --go`; swap
  the starter's React for Vue 3 (Inertia) following the proven recipe
  (**approved by Shital — the spike goes ahead**); one hard-coded
  mountain rendered end-to-end (model → snapshot → Inertia → Vue row)
  and running locally via `laravel dev`. This unit also lands the
  professional scaffolding: **Makefile, Dockerfile + docker-compose
  (app + Postgres + worker + scheduler), CI workflow, and the TDD
  harness** (test layout + golden-fixture plumbing) — everything after
  this unit is built inside that frame. *Go/no-go gate stands: if the
  Vue swap fights back beyond a day, fall back to the React starter or
  server-rendered views — decided by evidence, not preference.*
- **Unit 1 — The dataset.** Harvest + validate the 100 (Part 2.1);
  `Mountain` model, migrations, seeder; a dataset test (100 rows,
  coordinates inside Japan's bounding box, elevations match source
  within tolerance).
- **Unit 2 — Weather ingestion.** Open-Meteo client (batched, elevation
  parameter, jma_seamless), snapshot model, `weather:refresh` scheduled
  command + queued batch jobs, stale-fallback behaviour; golden-response
  tests.
- **Unit 3 — Weekend scoring.** The published rule (2.4) as one tested
  function + reasons; season-status resolution from `SeasonWindow` seed
  data (the curation itself happens here — all 100 rows, sourced).
- **Unit 4 — The board.** Cached board payload + public JSON API; the
  Vue board page (table/cards, filters, badges, quest header); design
  tokens applied; accessibility pass.
- **Unit 5 — Quest layer.** `Climb` model + Ōdaigahara as climb #1 with
  links to Travel & Transit + the video; progress header live.
- **Unit 6 — Admin panel.** Framework auth (single admin), Season
  Windows CRUD, Climbs CRUD, Ingestion screen with manual refresh —
  per Part 3.2's tight scope, feature-tested like everything else.
- **Unit 7 — Hardening.** Rate-limit the public API, error pages,
  observability (the framework's built-in tracing), README with the
  concept + data credits (Open-Meteo CC BY attribution, dataset
  sources), final full-test pass.

**OPERATIONS** (repo presentation — this project is not hosted)
- Final pass: README that sells the repo in 60 seconds (concept,
  screenshot/GIF of the board running locally, architecture diagram,
  how to run it in two commands, data credits incl. Open-Meteo CC BY
  attribution, the AIDLC audit trail linked), CI green on main, seed
  data + recorded fixtures so a fresh clone shows a populated board
  without any API key.
- The build itself becomes a post ("I built a conditions board for all
  100 famous mountains — in Go") linking the repo.
- Ongoing (only while he feels like it — it's practice): framework
  version bumps as deliberate mini-Bolts (beta churn is managed, never
  chased); the `board-curation` skill keeps the season-window re-check
  procedure on file for if it ever goes live.

### 4.3 Pace (Bolts, not sprints)
Each Unit ≈ one Bolt of a few focused hours — sized for a man with a
day job in recovery. Realistic elapsed time: **4–7 weeks part-time** to
a live v1, with Unit 0 + Unit 1 done in the first two sessions. No unit
starts before the previous one's gate — that discipline is what made
Travel's codebase coherent, and it's the whole point of running AIDLC
properly instead of vibing it.

---

## PART 4B — TOOLING ADDENDUM (researched 4 Dec 2026: connectors, skills, Go practices, lifecycle verdict)

### 4B.1 The lifecycle verdict — AIDLC classic, in Antigravity (DECIDED)
Researched head-to-head for **Antigravity specifically** (Shital's
harness), against GitHub Spec Kit, OpenSpec, BMAD, Kiro specs and the
plain-skills option:
- **AIDLC v2 is eliminated by its harness list** — Claude Code, Kiro,
  Codex, Cursor, Copilot, opencode. No Antigravity. Its engine (and its
  unfakeable audit receipts) cannot run in his seat today.
- **Spec Kit is the strongest challenger** — the only framework with an
  *official* Antigravity integration (installs as native
  `.agents/skills/speckit-*`), the largest community, and a constitution
  that maps onto his CODING_STANDARDS habit. But it stops at feature
  delivery: no inception/units decomposition, no per-unit NFR design,
  no operations stage, no audit log.
- **OpenSpec** — officially supports Antigravity and is the lightest;
  built for iterating on a living product, weakest at greenfield
  inception. (Candidate companion for a *future* hosted phase — never
  two spec systems in one repo.)
- **BMAD** — a simulated agile team (persona agents); coordination
  overhead a solo dev doesn't need, highest token cost, prompt-level
  gates. **Kiro specs** — good flow, wrong IDE (Kiro-only).
- **Why classic AIDLC wins here:** it's the only full lifecycle that
  runs in Antigravity (AWS validated the v1 setup with Antigravity; it
  loads as `.agent/rules/ai-dlc.md`), Shital has already paid its
  learning curve (Travel: 249 audit entries, 54 gates), and it's the
  only option producing the approval/audit trail he asked for.
- **Flip condition (standing watch):** if AWS ships an Antigravity
  harness for AIDLC v2 → migrate to v2's `classic`/`mvp` profile. If
  this project's scope ever shrinks to a single small feature → Spec
  Kit becomes the drop-down choice.

### 4B.2 The harness setup — Antigravity, concretely
Antigravity's native surfaces, and what goes in each:
- **Root `AGENTS.md`** — always-on rules. The Laravel Go starter ships
  one (layout, verification commands, conventions) and Antigravity
  reads it natively — zero adaptation.
- **`.agents/rules/*.md`** (with `trigger:` frontmatter; keep always-on
  rules lean — ~24 KB/file, ~20k-token shared budget) — the AIDLC
  stage rules live here.
- **`.agents/skills/<name>/SKILL.md`** — the open Agent Skills format;
  any standard skill package drops in unchanged. (Legacy
  `.agents/workflows/` is deprecated by Google — skills, not
  workflows, for anything new.)
- **`.agents/mcp_config.json`** (workspace) — the connector config
  (4B.3). Antigravity speaks the standard `mcpServers` schema; no
  Antigravity-specific forks exist or are needed.

### 4B.3 Connectors (MCP) — the final set, alongside the GitHub connector
- **gopls built-in MCP** (Go team) — *the* Go connector: the official
  language server exposes definitions, references, diagnostics, rename
  over MCP (`gopls mcp`, stdio). Semantic truth about the codebase
  instead of model guesses. Officially experimental; the fallback if it
  misbehaves is mcp-language-server.
- **GitHub MCP** (official, remote) — repos/PRs/Actions: the AIDLC
  stages' hands (branch + PR per Unit, CI status). (Muse's own
  GitHub connector, already verified on his account, covers the
  planning/review side outside Antigravity.)
- **Context7** (Upstash) — version-fresh library docs at query time;
  cheap insurance against invented APIs in a post-training-data
  framework. Read-only. *For Laravel Go itself, the framework's bundled
  version-matched docs outrank it.*
- **Playwright MCP** (Microsoft) — real-browser verification of the
  Vue board (navigate/click/assert) during Construction gates.
- **DBHub** (Bytebase, read-only mode) — one database gateway covering
  Postgres/MySQL/SQLite with row caps and timeouts.
- **Later / optional:** Chrome DevTools MCP (when FE debugging starts);
  Postgres MCP Pro in **restricted mode only**, only if tuning starts;
  vite-plugin-vue-mcp (dev-only runtime introspection of the Vue app —
  compatibility with the starter's Vite Plus is UNVERIFIED; adopt only
  if it survives Unit 0).
- **Skipped, with reasons:** the archived official Postgres MCP
  (superseded, had a read-only bypass), wricardo/go-mcp (superseded by
  gopls), Verter (a second beta toolchain), Nuxt-ecosystem MCPs (not a
  Nuxt app), any "pkg.go.dev MCP" (does not exist as an official
  product — doc lookup is Context7 + gopls + `go doc`).

### 4B.4 Skills — adopted first, custom only where there's a gap
**The headline:** Laravel Go's starter ships **eight bundled skills in
`.agents/skills/`** — `writing-laravel-go-apps`, `database-and-models`,
`validation-and-input`, `auth-and-authorization`,
`queues-and-workflows`, `testing-laravel-go-apps`, `inertia-frontend`,
`upgrading-laravel-go` — in exactly the directory Antigravity reads,
plus version-matched framework docs inside the module. That set is the
base layer, untouched, and it outranks every external source on
framework questions.
- **Frontend:** adopt **antfu/skills** (`vue`, + `pinia`/`vitest` as
  needed) — by a Vue core maintainer, generated from the official docs.
  It **replaces the bundled `inertia-frontend` skill** (which teaches
  React) and most of the planned from-scratch Vue skill. Shital writes
  only a **thin project overlay**: Inertia-Vue specifics + the board's
  design tokens + component conventions. (Author's own caveat: review
  the `vue` skill before relying on it; check its Vite assumptions
  against Vite Plus in Unit 0.)
- **Go language layer:** adopt **saisudhir14's `golang` skill**
  (distilled from the Google + Uber style guides, Effective Go and
  Code Review Comments, updated for modern Go; sub-skills for errors,
  concurrency, testing, linting, layout) **plus Lukk17's
  `golang-patterns`** (production-services idioms: consumer-side
  interfaces, errgroup, table-driven tests, hand-written fakes) — as
  the *language* layer **under** the framework's bundled skills.
- **Custom skills Shital still writes:** the two thin overlays above
  (Inertia-Vue project conventions; any Laravel-Go project rules the
  bundled skills don't cover) and `board-curation` for Operations.
  Everything else is adopted, not authored.
- **Cherry-pick only:** sickn33/agentic-awesome-skills (3,000+
  community skills incl. `golang-pro`) — a bookshop, never a bulk
  install; read each skill before copying it in.
- **Skipped:** KIMJINWOO4/vue-skills (antfu covers it), maroffo and
  endorphin-ai Go skills (weak adoption; endorphin's is Chi/sqlc-bound
  and unlicensed), Google's first-party bundles (unverified in detail).

### 4B.5 Go coding practices — the canon the skills encode
Laravel Go is two days old; **Go is not.** Priority order, stated in
the project's standards doc: *tools win → the Go team → community
guides → house preference.*
1. **Tool-enforced, non-negotiable:** `gofmt` on everything;
   `goimports` grouping (stdlib / external / internal); `go vet`;
   **staticcheck**; **golangci-lint** as the single CI gate command
   (govet + staticcheck + errcheck + gosimple + unused + revive);
   `go test -race` in CI. Dev tools pinned via Go 1.24+ `tool`
   directives in go.mod, not global installs.
2. **Effective Go** + **Go Code Review Comments** (Go team) — the
   idiom base and the review checklist. Paired with the modern stdlib:
   `log/slog` structured logging (no external logger by default),
   `context.Context` first-parameter discipline, enhanced ServeMux
   awareness under the framework's routing.
3. **Google Go Style Guide** selectively; **Uber Go Style Guide** for
   its concrete patterns (compile-time interface checks, zero-value
   mutexes, copy slices/maps at boundaries, channel size 0 or 1,
   functional options, test tables) — with judgement where the stdlib
   has since moved on.
4. **Error idioms:** return errors, never panic in service code; wrap
   with `%w` when callers need `errors.Is/As`; lowercase unpunctuated
   error strings; sentinels for matchable conditions; `errors.Join`
   for independent failures; log once at boundaries.
5. **Concurrency:** `errgroup` (with context) over hand-rolled
   WaitGroups; bounded concurrency via semaphore; `singleflight`
   against cache stampedes; every goroutine has a documented,
   context-tied exit. (Directly load-bearing: the weather-refresh
   fan-out is this project's concurrency centrepiece.)
6. **Testing:** table-driven tests with `t.Run`; `t.Helper()`;
   hand-written fakes over mock frameworks; benchmarks + **fuzzing for
   the weekend-score function and the Open-Meteo response parser** —
   the two places wrong input hurts most.
7. **Layout:** the framework's. Explicitly **not**
   `golang-standards/project-layout` — it is not an official standard
   (its own README and Russ Cox both say so); official guidance is
   start flat, `internal/` for privacy, `cmd/` only for multiple
   binaries, no `/pkg`. For any standalone Go tooling beside the app:
   `cmd/` + `internal/`, no `/pkg`.
8. **Plus Shital's own clause** (earned on Travel, carried over): an
   action must never sync or delete a relation based on input that may
   be absent — and the Laravel-Go-specific rule from the framework
   itself: **eager loading only** — relations are loaded explicitly
   with `With`, never lazily.

---

## PART 5 — RISKS & DECISIONS

**Risks (honest):**
1. **Beta framework churn** — pin exact versions; keep framework
   coupling thin (his own service layer between handlers and framework
   APIs where cheap); treat upgrades as scheduled mini-Bolts.
2. **Vue is not a CLI citizen yet** — mitigated by the Unit 0 spike +
   fallback decision. The server side doesn't care; the risk is a day,
   not the project.
3. **Open-Meteo commercial terms** — free tier is correct *for this
   scope* (unhosted, non-commercial). The tripwire is future: hosting it
   publicly with any monetisation flips it to the paid tier. Written in
   the README so future-him doesn't trip it.
4. **Curation is a commitment** — 100 season windows; for a practice
   repo it's a one-time build (the yearly re-check only matters if it
   ever goes live, and the procedure is on file in the curation skill).
5. **Coordinate errors** — the validation pass + elevation cross-check
   in Unit 1; a wrong summit point shows up as nonsense weather, which
   the golden tests + a visual once-over catch.

**Gate-0 decisions — ALL RESOLVED (Shital, 4 Dec 2026):**
1. Repo: **`hyakumeizan-board`** under spiderb59, public from commit
   one. No domain — not hosted.
2. **Vue spike: approved** — Vue 3 + Inertia, with the fallback gate
   kept as insurance.
3. Database: **PostgreSQL.**
4. **Admin panel: yes** — tight scope per Part 3.2, built as Unit 6.
5. **Docker-containerised** dev stack; **Makefile** as the single
   entry point; **TDD** in every unit; **documentation by code**;
   **short comments only**; professional quality bar throughout.
*Also resolved: no hosting, no paid API (his scope decision); AIDLC
classic in Antigravity (Part 4B.1 — v2 has no Antigravity harness);
connectors and skills per Part 4B.3/4B.4; Go practices per Part 4B.5.
Nothing blocks Inception.*

---

## Sources (research, 4 Dec 2026)
- Laravel for Go docs + launch blog — laravel.com/go/docs (installation,
  queues, workflows, deployment, inertia); beta status and "not a PHP
  migration target" per the official blog.
- Vue swap feasibility — independent hands-on test, laravel-vuejs.space
  (3 Dec 2026): `@inertiajs/vue3` swap works incl. deferred props/forms.
- Laravel Cloud Go runtime — cloud docs (Go 1.25–1.27, managed queues/
  scheduler/Postgres).
- Mountain list + data — ja.wikipedia.org/wiki/日本百名山 (full table);
  Wikidata (coordinates); en.wikipedia.org (EN names); PeakVisor list
  (cross-check).
- Weather — open-meteo.com docs + terms (variables, elevation parameter,
  jma_seamless + JMA API, batching, rate limits, **non-commercial free
  tier**, CC BY 4.0).
- Status layer — tenkura / tenki.jp / YAMAP / Mountain-Forecast reviewed
  as references/competitors: no public APIs; curation is the defensible
  route. Official park/prefectural pages are the season sources.
- AIDLC — awslabs/aidlc-workflows (classic rules structure; v2 engine
  noted), AWS AI-DLC method overview; skills/connectors layering per
  AIDLC's extension/practices mechanisms and the framework's bundled
  `.agents/skills/`.
