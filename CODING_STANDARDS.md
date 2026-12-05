# Coding Standards — hyakumeizan-board

Normative engineering rules for this repository. See [AGENTS.md](AGENTS.md) for project layout and skill precedence.

## 1. Go Canon (Priority Order)
1. **Tool-enforced**: `gofmt` and `goimports` (stdlib / external / internal grouping) on all Go files.
2. **Go team**: *Effective Go* and *Go Code Review Comments* as the idiom base.
3. **Google Go Style Guide**: applied selectively for naming, receivers, and clarity.
4. **Uber Go Style Guide**: concrete patterns (compile-time interface checks, zero-value mutexes, slice/map copies at boundaries, channel size 0 or 1, functional options).

## 2. CI Gates (Mandatory Before Merge & Before Every Push)
Run `make lint` and `make test` locally before every push — never rely on CI to catch lint or test failures:
- `go vet ./...`
- `golangci-lint run` (enforcing `govet`, `staticcheck`, `errcheck`, `unused`, `revive`, including package comments on all packages)
- `go test -race ./...`
- `npm run types:check` and `npm run check`

## 3. Errors
- Return errors; **never `panic`** in service or handler code.
- Wrap errors with `%w` when callers inspect via `errors.Is` / `errors.As`.
- Error strings are lowercase and unpunctuated.
- Log an error **once** at the boundary (HTTP handler, job runner, CLI command), never at every intermediate layer.

## 4. Context & Concurrency
- `ctx context.Context` is always the first parameter; never store `context.Context` in structs.
- Propagate cancellation; every spawned goroutine must have a documented exit tied to `ctx.Done()`.
- Use `golang.org/x/sync/errgroup` (with context) for bounded fan-out (e.g., batched Open-Meteo fetches).

## 5. Testing & TDD
- **TDD**: commit the failing test first (`red -> green -> refactor`) in every Construction unit.
- Prefer table-driven tests with `t.Run` and `t.Helper()`.
- Use **hand-written fakes** and subsystem fakes (`queuetest.New`, etc.) rather than mock-generation frameworks.
- Never call live external APIs (e.g., Open-Meteo) in tests; use recorded golden fixtures.
- Write Go fuzz tests (`func Fuzz...`) for the Open-Meteo response parser and the weekend-scoring function.

## 6. Project Layout
- Follow the Laravel for Go layout (`bootstrap/`, `routes/`, `handlers/`, `models/`, `services/`, `commands/`, `jobs/`, `events/`, `listeners/`, `database/`, `tests/`).
- **Never** import `golang-standards/project-layout` conventions (no `/pkg`, no speculative abstraction layers).

## 7. Comments & Documentation by Code
- **Short comments only**: one line explaining *why*, never *what*. Anything longer belongs in an ADR under `aidlc-docs/` or should be rewritten as clearer code.
- **No commented-out code**, ever.
- Write `godoc` comments on all exported symbols; generate API docs from code annotations; record architectural decisions as ADRs in `aidlc-docs/`.

## 8. Defensive & Laravel for Go Rules
- **Absent-input guard**: an action must **never** sync or delete a relation based on input that may be absent (e.g., omitted optional fields in PATCH/update payloads).
- **Eager loading only**: load relations explicitly with `With(...)`; never rely on lazy loading.
- **Explicit DI**: wire dependencies in `services.New` and resolve via `services.From(ctx)`.
- **Typed input**: use typed validation structs (`r.Validate`, `r.Query`) and `validation.For` rules.
- **Background work**: register jobs, listeners, and scheduled tasks in `commands/` and `jobs/` per the bundled framework skills.

## 9. Design Documents (Definition of Done)
- Living design docs live under `docs/` (`docs/architecture/`, `docs/database/`, `docs/screens/`, `docs/api/`, indexed in `docs/README.md`) per [.agents/rules/design-docs.md](.agents/rules/design-docs.md).
- **Definition of done**: a unit PR is incomplete without its `docs/` delta.
  - New/changed table -> `docs/database/database-design.md` updated.
  - New/changed screen -> `docs/screens/<screen>.md` updated.
  - Shape change -> `docs/architecture/system-architecture.md` updated.
  - PR description must list the `docs/` files changed (or state `"no docs impact"` and why).
- Keep docs concise and factual (short sections, tables for schema, no prose padding). A doc that describes yesterday's schema is worse than no doc.

## 10. Visual Design Language (No Generic AI Look)
- **Palette only**: colours come exclusively from the Travel & Transit tokens locked at Gate 0:
  - `paper` `#F6F2EA`, `ink` `#1C2321`, `pine` `#2F4A3C`, `moss` `#71835C`, `vermillion` `#D9481C`, `sand` `#E4DCC6`, `deep` `#131C17`.
  - Status colours are semantic uses of these tokens (`Good` = `pine`/`moss` family, `Poor` = `vermillion` family, `Mixed` = `sand`/`ink` family) — never introduce new hues ad hoc.
- **No gradients, ever**: no purple, no blue-purple, no sunset blends, no gradient text, no gradient buttons, no mesh backgrounds. Flat surfaces and crisp borders carry the design.
- **No AI-slop furniture**: no glassmorphism, no glow shadows, no floating blurred blobs, no generic hero-with-gradient-CTA layout. This is a data tool: a dense, honest table with typography doing the work.
- **Typography**: `Fraunces` for display/headings, `Plus Jakarta Sans` for UI/body, `IBM Plex Mono` for data/numbers (with `Noto Sans JP` fallback for Japanese peak names). No default Tailwind font stack, no Inter-by-accident.
- **Imagery**: none needed for the board; if imagery appears, it is real photography (Shital's) or the line-drawn Fuji brand mark — never stock, never AI-generated.
- **Conflict rule**: if a component library or example conflicts with this language, **the language wins and the example is adapted**.
- **Screen-design & PR gates**: every screen-design doc in `docs/screens/` must state how the screen applies this language; Unit 4's PR must include desktop + mobile screenshots of the board for design review at the gate.
