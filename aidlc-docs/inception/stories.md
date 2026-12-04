# User Stories — Hyaku-meizan Board

## US-1: Weekend Hiker Checking the Board
**As a** hiker in Japan planning a weekend trip,  
**I want** to open one page showing all 100 Famous Mountains with their current summit weather, a transparent Good/Mixed/Poor weekend signal, and season status,  
**So that** I can pick a safe, open peak in seconds without checking 10 different Japanese forecast sites.

**Acceptance Criteria:**
- Opening `/` loads all 100 peaks from cache (< 300 ms) with EN + JA names, elevation, prefecture, summit weather, weekend badge, and season chip.
- Hovering or expanding a weekend badge shows the exact scoring reasons (e.g., `"wind 18 m/s"`, `"freezing level 1,400 m < summit 2,899 m"`).
- I can filter by region, season status, weekend signal, `"snow peaks only"`, or search by EN/JA name, and sort by elevation.
- A `"Last updated"` timestamp clearly indicates data age (and flags stale data if > 3h old).

---

## US-2: Curator Updating Season Windows in Admin
**As** Shital (the board maintainer),  
**I want** to log into a small admin panel and update a mountain's season window or volcanic/winter restriction note,  
**So that** when an official park or prefectural notice changes (e.g., Mt. Fuji opening or an Ontake alert), the board reflects it immediately without a code deploy.

**Acceptance Criteria:**
- `/admin` routes require authentication; unauthenticated requests redirect to login.
- I can edit any mountain's `SeasonWindow` (`typical_start`, `typical_end`, `winter_closed`, `restricted`, `restriction_note`, `official_url`).
- Saving invalidates the cached board payload so `/` and `/api/mountains` reflect the updated status immediately.
- Optional/omitted fields in an update never wipe unrelated relations.

---

## US-3: Shital Logging a Climb (Quest Layer)
**As** Shital (climbing all 100 peaks),  
**I want** to record each completed climb with its date and links to my Travel & Transit spot guide and video,  
**So that** the board serves as my live `N / 100` quest scoreboard and connects hikers to my guides.

**Acceptance Criteria:**
- Seed data starts with Mountain #1 (**Ōdaigahara**) logged (`1 / 100`).
- In the admin panel, I can create, edit, or delete `Climb` entries for any mountain.
- On the public board, `QuestProgress` shows `X / 100` climbed, and climbed rows display a `✓` marker with links to the spot guide and video.

---

## US-4: Recruiter or Engineer Cloning and Running Locally
**As a** hiring manager or senior engineer evaluating this repository,  
**I want** to clone the repo and run it locally with a populated board in two commands,  
**So that** I can inspect the live UI, API, tests, and architecture without needing any API keys or manual setup.

**Acceptance Criteria:**
- Running `make up && make dev` (or Docker Compose) starts PostgreSQL, runs migrations/seeders (100 mountains, 100 season windows, Ōdaigahara climb #1, and recorded/seeded snapshot data), and serves the board locally.
- Running `make test` executes the full Go (`-race`) and frontend test suites offline (using golden fixtures, zero external API calls) and passes green.
- The `README.md` explains the concept, architecture, data credits (Open-Meteo CC BY 4.0), and links `aidlc-docs/` cleanly.
