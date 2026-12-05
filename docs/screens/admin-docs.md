# Screen Design — Admin Docs Viewer

**Status:** Implemented in **Unit 6** (`docs/docs.go`, `handlers/admin/docs_viewer.go`, `resources/js/pages/Admin/Docs.vue`).

## 1. Purpose
Render the repository's `docs/` markdown inside the authenticated admin panel so the running binary always exposes the exact architecture, database, screen, and API docs matching its build.

## 2. Visual Design Language (`CODING_STANDARDS.md` §10)
- Two-column layout (`AdminLayout.vue`): flat `bg-white border-sand` category sidebar (`vermillion` category headers, `pine` active doc pill) and server-rendered prose/tables styled with `Fraunces` headings, `Plus Jakarta Sans` body, and `IBM Plex Mono` code blocks.

## 3. Data & Invariants
- **Embedded at build time**: `docs/docs.go` embeds `README.md`, `architecture/*.md`, `database/*.md`, `screens/*.md`, `api/*.md` via `//go:embed`.
- **Server-side rendering**: `docs.Render` escapes HTML and converts markdown to safe HTML; rejects `..` traversal and missing files with `404`.
- **Read-only**: No editing from the admin UI; docs change only via PRs.

## 4. States
- **Default (`README.md`) / Selected Doc (`?doc=...`) / 404 Unknown Doc**.
