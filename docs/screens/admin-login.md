# Screen Design — Admin Login

**Status:** Implemented in **Unit 6** (`resources/js/pages/Admin/Login.vue`).

## 1. Purpose
Authenticate the single admin maintainer (`Shital`) to access `/admin/*` curation, quest, ingestion, and docs routes.

## 2. Visual Design Language (`CODING_STANDARDS.md` §10)
- `bg-paper` canvas with centered flat `bg-white border-sand` card; `vermillion` overline (`Admin`), `Fraunces` heading, `Plus Jakarta Sans` inputs, `pine` submit button, zero gradients/glows.

## 3. Data & Auth
- `GET /admin/login` (`ShowLogin`), `POST /admin/login` (`StoreLogin` using `auth.Attempt` + typed `LoginInput`), `POST /admin/logout` (`DestroySession`).

## 4. States & Interactions
- **Idle / Submitting (`form.processing` disables submit) / Validation Error (inline `text-vermillion` field errors)**.
