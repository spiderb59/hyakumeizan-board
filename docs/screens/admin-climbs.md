# Screen Design — Admin Climbs (`PLANNED — Unit 6`)

**Status:** `PLANNED` (not yet implemented).

## 1. Purpose
Manage Shital's personal Hyaku-meizan quest log (`climbs`), linking completed peaks to Travel & Transit spot guides and videos.

## 2. Planned Layout & Components
- `resources/js/pages/Admin/Climbs.vue`: quest summary (`X / 100`), table of logged climbs, create/edit/delete controls (`mountain_id`, `climbed_at`, `spot_guide_url`, `video_url`, `notes`).

## 3. Data & Invariants
- Backed by `climbs` table (Unit 5).
- Mutations invalidate `board.CacheService` immediately.

## 4. States
- **Empty / Populated / Creating / Editing / Validation Error**.
