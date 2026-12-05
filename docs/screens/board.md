# Screen Design — Public Board (`GET /`)

**Status:** Implemented in **Unit 4** (`resources/js/pages/Board.vue`). Quest links per climbed row (`✓`) are `PLANNED` (Unit 5).

## 1. Purpose
Single public page listing all 100 Nihon Hyaku-meizan peaks with live summit weather, a transparent weekend signal, curated season status, and personal climb quest progress.

## 2. Visual Design Language (`CODING_STANDARDS.md` §10)
- **Palette:** Strictly Travel & Transit tokens — `paper` (`#F6F2EA`) canvas, `ink` (`#1C2321`) body text, `pine` (`#2F4A3C`) headings/Good status, `moss` (`#71835C`) In-season status, `vermillion` (`#D9481C`) Poor/Restricted/Stale accents, `sand` (`#E4DCC6`) 1px borders & Mixed status.
- **No gradients / no AI-slop:** Flat `bg-paper` and `bg-white` surfaces with crisp `border-sand` rules; zero glassmorphism, zero glow shadows, zero blobs.
- **Typography:** `Fraunces` (`font-serif`) for `<h1>`, `Plus Jakarta Sans` + `Noto Sans JP` (`font-sans`) for UI & Japanese peak names, `IBM Plex Mono` (`font-mono tabular-nums`) for elevations, temperatures, winds, freezing levels, and scores.
- **Brand mark:** Line-drawn Mt. Fuji SVG mark (`pine` + `vermillion` snowline).

## 3. Layout & Components
- **Header:** Fuji mark, overline (`Nihon Hyaku-meizan`), `<h1>` (`Hyaku-meizan Board`), `QuestProgress.vue` (`X / 100`), and `UpdatedAt.vue` (with stale badge when > 3h).
- **Filter Bar (`BoardFilters.vue`):** Client-side instant search (EN/JA/reading/prefecture), Region, Season Status, Weekend Signal, Sort (`# Default`, `Elevation high-low`, `Weekend score`), `Snow peaks only` toggle, and live `showing / total` count.
- **Desktop (`BoardTable.vue`):** Dense 10-column table (`hidden md:block`) with `StatusChip.vue` and `WeekendBadge.vue` (hover/focus/click tooltip showing exact scoring reasons).
- **Mobile (`BoardCards.vue`):** Stacked `bg-white border-sand` cards (`md:hidden`) with 3-column weather grid.
- **Footer:** Open-Meteo `jma_seamless` CC BY 4.0 attribution and `/api/mountains` link.

## 4. Data Sources & States
- **Data:** `handlers/board/board.go` -> `services/board.LoadPayload` (cached 3h in `cache`, invalidated on `RefreshRegionBatch`).
- **States:** Populated (100 rows), Filtered Empty (`"No mountains match the current filters."`), Missing Snapshot (`'—'`), Stale (`Stale (> 3h)` badge in `vermillion`), Error (`Error.vue`).
