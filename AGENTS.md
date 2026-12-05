# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.

## PROJECT — Hyaku-meizan Board

- **What this app is**: A conditions board for all 100 Famous Mountains of Japan (Nihon Hyaku-meizan) — live summit weather via Open-Meteo (free tier, elevation-aware `jma_seamless`), a transparent "good this weekend?" score, curated season/closure windows, a personal climb log (quest layer), and a small authenticated admin panel. Local-only practice/portfolio project (not hosted, zero paid APIs).
- **Engineering standards**: Follow [CODING_STANDARDS.md](CODING_STANDARDS.md) in all code and tests.
- **Design documents**: Living architecture, database, screen, and API docs live under `docs/` (governed by `.agents/rules/design-docs.md` and `CODING_STANDARDS.md` §9; per-unit Definition of Done).
- **AIDLC workflow**: Controlled by `.agents/rules/ai-dlc.md` and `.aidlc/aidlc-rules/aws-aidlc-rules/core-workflow.md` (classic v1). All plans, decisions, questions, and approvals are logged under `aidlc-docs/` with `aidlc-docs/audit.md` maintained at every stage.
- **Gate rule**: **No construction or new Unit of Work begins without Shital's explicit gate approval.**
- **Pre-push rule**: **Run `make lint` (`go vet`, `golangci-lint run`, `npm run check`) and `make test` (`go test -race ./...`, `npm run types:check`) locally before every push.**
- **Skill authority order** (highest to lowest):
  1. Bundled Laravel for Go skills (`writing-laravel-go-apps`, `database-and-models`, `validation-and-input`, `auth-and-authorization`, `queues-and-workflows`, `testing-laravel-go-apps`, `upgrading-laravel-go`) and the installed module's Markdown docs.
  2. Adopted language & frontend skills (`golang`, `golang-patterns`, `vue`, `pinia`, `vitest`). **Note**: `vue` supersedes the bundled `inertia-frontend` (React) skill for this project once the Unit 0 Vue spike passes.
  3. Project overlays and [CODING_STANDARDS.md](CODING_STANDARDS.md).
- **Verification commands (from Unit 0 onward)**:
  - `make up` / `make down` — Docker Compose local stack (app, Postgres, worker, scheduler)
  - `make dev` — local development runner (`laravel dev`)
  - `make test` — full test suite including `go test -race ./...`
  - `make lint` — `golangci-lint run` (`govet`, `staticcheck`, `errcheck`, `gosimple`, `unused`, `revive`)
  - `make fmt` — `gofmt` / `goimports` + frontend formatting
  - `make migrate` / `make seed` / `make refresh` — database migrations, seeders, and manual weather pull
