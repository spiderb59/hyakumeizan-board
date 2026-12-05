# Screen Design — Admin Season Windows (`PLANNED — Unit 6`)

**Status:** `PLANNED` (not yet implemented).

## 1. Purpose
Curate each mountain's typical climbing season, winter closure flag, and volcanic/access restrictions.

## 2. Planned Layout & Components
- `resources/js/pages/Admin/SeasonWindows.vue`: filterable list of all 100 mountains with inline or drawer edit form (`typical_start`, `typical_end`, `winter_closed`, `restricted`, `restriction_note`, `official_url`).

## 3. Data & Invariants
- Backed by `season_windows` (`1:1` with `mountains`).
- Saving invalidates `board.CacheService` immediately.
- Absent-input guard: omitted optional fields on `PATCH` never clear unrelated fields/relations.

## 4. States
- **List / Editing / Saved Flash / Validation Error**.
