---
trigger: model_decision
description: "Standing rule for living design documents under docs/ (architecture, database, screens, API) and per-unit Definition of Done."
---

# Design Documents Rule

Design documents live in `docs/` at the repository root and are a **per-unit Definition of Done**.

## Directory Structure
- `docs/README.md` — index of all design docs and this rule in brief.
- `docs/architecture/system-architecture.md` — living system architecture: overview, components and responsibilities, data flow (ingestion -> snapshots -> board payload), and deployment shape (Docker/binary). Updated whenever the system shape changes.
- `docs/database/database-design.md` — every table with its purpose, columns and types, indexes, relations, and invariants. Kept in sync with `database/migrations/` — a migration merged without its `database-design.md` update makes the unit incomplete.
- `docs/screens/<screen>.md` — one design doc per screen (board, mountain detail, each admin screen): purpose, layout, components, data sources, states (`loading` / `empty` / `stale` / `error`), interactions, and how the screen applies the Visual Design Language (`CODING_STANDARDS.md` §10). Written or updated in the same unit that builds or changes the screen.
- `docs/api/<endpoint>.md` — endpoint design notes for the public JSON API (consumers, payload shape, caching). Code annotations remain the reference.

## Definition of Done
- A unit PR is incomplete without its `docs/` delta:
  - New or changed table -> `docs/database/database-design.md` updated.
  - New or changed screen -> `docs/screens/<screen>.md` updated.
  - Shape change -> `docs/architecture/system-architecture.md` updated.
  - New or changed API endpoint -> `docs/api/` updated.
- Every PR description must name the `docs/` files changed (or explicitly state `"no docs impact"` and why).
- Keep docs concise, factual, and current: short sections, tables for schema, no prose padding. Clearly mark planned sections as `PLANNED` until implemented.
