# Inception Questions — Approval Gate 0

Please answer the questions below by filling in the `[Answer]:` tag (or replying in chat) before we begin **Unit 0** construction.

---

### Q1. Project Display Title & Visual Identity
`intent-plan.md` notes a working title of **Hyaku-meizan Board** (alternatives: *100 Peaks JP*, *Meizan Conditions*) with the Travel & Transit design tokens (Fraunces + paper/pine/vermillion). Which title should we lock in for the UI header and `README.md`?

- A) **Hyaku-meizan Board** (Recommended)
- B) **100 Peaks JP**
- C) **Meizan Conditions**
- D) Other (please specify)

[Answer]:A

---

### Q2. Docker Postgres Host Port for Local Dev & DBHub
`.env.example` defaults to `127.0.0.1:5432` (`laravel`). In `.agents/mcp_config.json`, DBHub is pre-pointed at `127.0.0.1:5432/laravel`. Do you already have a local Postgres running on `5432` that would conflict with Docker Compose, or should Unit 0 expose Postgres on `5432` (or `5433`)?

- A) Use standard port `5432` in `docker-compose.yml` (Recommended if no host Postgres is running)
- B) Use `5433` on the host (and update `.agents/mcp_config.json` + `.env.example` to match)

[Answer]:B

---

### Q3. Weekend-Scoring Thresholds & Ice-Risk Penalty
Part 2.4 specifies starting at `100`, penalizing precipitation, summit wind/gusts, visibility, thunderstorms, freezing-level ice risk, and extreme apparent temperature, with `>= 70` **Good**, `40–69` **Mixed**, `< 40` **Poor**. Should the initial weights be tuned purely in Unit 3 with golden fixtures, or do you want a specific hard-veto rule (e.g., thunderstorm code or wind >= 20 m/s always forces **Poor** regardless of score)?

- A) Include sensible hard vetoes (thunderstorm or wind >= 20 m/s caps at Poor) + additive penalties (Recommended)
- B) Pure additive deductions from 100 only (no hard caps)

[Answer]:A

---

### Q4. Seeded Snapshot for Zero-Config Local Demo
Story US-4 requires a fresh clone (`make up && make dev`) to show a populated board without calling Open-Meteo or needing any setup. Should `make seed` also load one recorded golden `ForecastSnapshot` batch so the board looks alive immediately on first boot (marked stale until `make refresh` runs)?

- A) Yes — seed a recorded snapshot batch (clearly timestamped/stale-labelled) alongside the 100 mountains & season windows (Recommended)
- B) No — boot with empty weather columns until the user runs `make refresh`

[Answer]:A
