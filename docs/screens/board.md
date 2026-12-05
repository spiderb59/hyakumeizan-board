# Screen Design — Public Board (`GET /`)

**Status:** Unit 0 walking skeleton implemented (`resources/js/pages/Board.vue`); full filtering, badges, quest header, and mobile cards are `PLANNED` (Unit 4).

## 1. Purpose
Single public page listing all 100 Nihon Hyaku-meizan peaks with live summit weather, a transparent weekend signal, curated season status, and Shital's personal climb quest progress.

## 2. Current Layout & Components (Unit 0 Skeleton)
- **Header**: Overline (`Nihon Hyaku-meizan`), serif `<h1>` (`Hyaku-meizan Board`), subtitle.
- **Table (`Board.vue`)**: Semantic `<table>` displaying `Peak` (EN + JA), `Prefecture`, `Elevation` (m), `Summit Temp` (°C), `Wind` (m/s), and `Freezing Level` (m).
- **Tokens**: `bg-paper` (`#FAF8F5`), `text-pine` (`#1B3B2B`), `text-vermillion` (`#D94E34`), `Fraunces` + `Inter` + `Noto Sans JP`.

## 3. Data Sources
- **Current**: `handlers/board/board.go` (`Index`) queries `model.Query[models.Mountain]().With("latest_snapshot").OrderBy("id").Get(r)` and passes `title` and `mountains` via Inertia v3.
- **Planned (Unit 4)**: Served from cached `board.CacheService` DTO including `weekend_score`, `season_status`, `climb`, and `updated_at`.

## 4. States
- **Populated**: Renders each mountain row; missing `latest_snapshot` falls back to `'—'` per weather cell.
- **Empty**: Renders table header with zero body rows.
- **Loading / Stale / Error (`PLANNED — Unit 4`)**: `UpdatedAt.vue` stale banner when `fetched_at` > 3 hours old; `Error.vue` for 4xx/5xx.

## 5. Planned Additions (`PLANNED — Units 4 & 5`)
- `QuestProgress.vue` (`X / 100` climbed header + links to Travel & Transit & video).
- `BoardFilters.vue` (region, season status, weekend signal, snow-only toggle, EN/JA search, sort by elevation/score).
- `BoardCards.vue` (responsive mobile view).
- `WeekendBadge.vue` (with accessible hover/focus reasons popover) & `StatusChip.vue`.
- Open-Meteo CC BY 4.0 attribution footer.
