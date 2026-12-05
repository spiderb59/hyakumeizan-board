# Board JSON API Design

**Status:** Implemented in **Unit 4** (`handlers/api/mountains.go`, `routes/api.go`) with rate limiting from **Unit 7** (`bootstrap/app.go`).

## 1. Consumers
- External portfolio reviewers / scripts inspecting the API design.
- Potential future mobile or widget consumers.
- Internal reference (note: Inertia `GET /` shares the same underlying cached board DTO).

## 2. Implemented Endpoints

### `GET /api/mountains`
- **Purpose:** Return all 100 Hyaku-meizan peaks with their latest weather snapshot, computed weekend score + reasons, curated season status, and climb quest status.
- **Caching:** Served from `board.CacheService` (invalidated on `RefreshRegionBatch` completion or Admin `SeasonWindow`/`Climb` mutations). Target: `< 300 ms`, payload `< 150 KB`.
- **Response (`200 OK`):**
  ```json
  {
    "updated_at": "2026-12-05T09:00:00Z",
    "stale": false,
    "quest_completed": 1,
    "mountains": [
      {
        "id": 90,
        "name_en": "Odaigahara",
        "name_ja": "大台ヶ原山",
        "reading": "おおだいがはらやま",
        "elevation_m": 1695,
        "prefecture": "Nara / Mie",
        "region": "Kansai",
        "season_status": "closed_winter",
        "weekend_score": { "score": 78, "badge": "good", "reasons": [] },
        "latest_snapshot": { "temp_c": 4.2, "wind_speed_ms": 8.5, "freezing_level_m": 2100 },
        "climb": { "climbed_at": "2026-11-10", "spot_guide_url": "...", "video_url": "..." }
      }
    ]
  }
  ```

### `GET /api/mountains/{id}`
- **Purpose:** Return full detail for a single peak (including full season window metadata, official URL, and climb notes).
- **Responses:** `200 OK` or `404 Not Found`.

## 3. Rate Limiting (Implemented — Unit 7)
- Public `/api/*` endpoints are rate-limited to **60 requests per minute** per client IP (or authenticated user) via `middleware.ThrottlePerMinute(60)` in `bootstrap/app.go`, returning `429 Too Many Requests` once exceeded.
