# Screen Design — Admin Docs Viewer (`PLANNED — Unit 6`)

**Status:** `PLANNED` (added by Shital's scope update on 2026-12-05).

## 1. Purpose
Render the repository's `docs/` markdown inside the authenticated admin panel so the running binary always exposes the exact architecture, database, screen, and API docs matching its build.

## 2. Planned Layout & Components
- `resources/js/pages/Admin/Docs.vue`: two-column layout with category navigation (`Architecture`, `Database`, `Screens`, `API`) on the left and server-rendered HTML markdown body on the right.

## 3. Data & Invariants
- **Embedded at build time**: `docs/` is embedded via `//go:embed` so no filesystem path is required in the runtime container.
- **Server-side rendering**: Markdown is converted to safe HTML on the Go backend.
- **Read-only**: No editing from the admin UI; docs change only via PRs.

## 4. States
- **Index / Document View / 404 Unknown Doc**.
