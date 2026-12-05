# Screen Design — Admin Climbs

**Status:** Implemented in **Unit 6** (`resources/js/pages/Admin/Climbs.vue`).

## 1. Purpose
Manage Shital's personal Hyaku-meizan quest log (`climbs`), linking completed peaks to Travel & Transit spot guides and videos.

## 2. Visual Design Language (`CODING_STANDARDS.md` §10)
- Two-column flat `bg-white border-sand` layout inside `AdminLayout.vue`; `Fraunces` headings, `IBM Plex Mono` dates, `pine` primary save button, `vermillion` delete button.

## 3. Data & Invariants
- `GET /admin/climbs` (`IndexClimbs`), `POST /admin/climbs` (`StoreClimb` with `model.Exists[models.Mountain]()`), `DELETE /admin/climbs/{id}` (`DestroyClimb`).
- Both mutations invalidate `board.CacheService`.

## 4. States
- **Empty / Populated / Creating / Saved Flash / Validation Error**.
