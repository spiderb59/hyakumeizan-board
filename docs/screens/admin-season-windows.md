# Screen Design — Admin Season Windows

**Status:** Implemented in **Unit 6** (`resources/js/pages/Admin/SeasonWindows.vue`).

## 1. Purpose
Curate each mountain's typical climbing season, winter closure flag, and volcanic/access restrictions.

## 2. Visual Design Language (`CODING_STANDARDS.md` §10)
- Shared `AdminLayout.vue` (`bg-paper`, `border-sand` white header, `pine` active nav pill, `Fraunces` heading, `IBM Plex Mono` dates/IDs, `vermillion` for restricted flags).

## 3. Data & Invariants
- `GET /admin/season-windows` (`IndexSeasonWindows`), `PATCH /admin/season-windows/{id}` (`UpdateSeasonWindow`).
- Absent-input guard via `validation.Sometimes[T]` — omitted fields never overwrite existing columns.
- Saving invalidates `board.CacheService`.

## 4. States
- **Filterable List / Inline Row Edit / Saved Flash (`status`) / Validation Error**.
