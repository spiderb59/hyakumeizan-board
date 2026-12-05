# Screen Design — Admin Login (`PLANNED — Unit 6`)

**Status:** `PLANNED` (not yet implemented).

## 1. Purpose
Authenticate the single admin maintainer (`Shital`) to access `/admin/*` curation, quest, ingestion, and docs routes.

## 2. Planned Layout & Components
- `resources/js/pages/Admin/Login.vue`: centered card on `bg-paper`, email + password inputs, validation error display, submit button.

## 3. Data & Auth
- `POST /admin/login` using Laravel for Go session authentication (`auth.Session[models.User]`), CSRF-protected.
- Redirects authenticated users to `/admin/season-windows` (or intended URL).

## 4. States & Interactions
- **Idle / Submitting / Validation Error**: inline field errors via Inertia form helper; disabled submit while processing.
