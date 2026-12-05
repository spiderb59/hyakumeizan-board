# Design Documents — Hyaku-meizan Board

Living design documentation for **Hyaku-meizan Board**. Governed by [.agents/rules/design-docs.md](../.agents/rules/design-docs.md) and [CODING_STANDARDS.md](../CODING_STANDARDS.md) §9.

## Index

| Area | Document | Status |
| :--- | :--- | :--- |
| Architecture | [System Architecture](architecture/system-architecture.md) | Current (Units 0–2) + Planned (Units 3–7) |
| Database | [Database Design](database/database-design.md) | Current (Units 0–2) + Planned (Units 3, 5) |
| API | [Board JSON API](api/board-api.md) | Planned (Unit 4) |
| Screens | [Public Board (`GET /`)](screens/board.md) | Current (Unit 0 skeleton) + Planned (Unit 4) |
| Screens | [Admin Login](screens/admin-login.md) | Planned (Unit 6) |
| Screens | [Admin Season Windows](screens/admin-season-windows.md) | Planned (Unit 6) |
| Screens | [Admin Climbs](screens/admin-climbs.md) | Planned (Unit 6) |
| Screens | [Admin Ingestion](screens/admin-ingestion.md) | Planned (Unit 6) |
| Screens | [Admin Docs Viewer](screens/admin-docs.md) | Planned (Unit 6) |

## Rule in Brief
- Every unit PR must include its `docs/` delta (schema -> `database-design.md`, screen -> `screens/<screen>.md`, shape -> `architecture/system-architecture.md`, API -> `api/`).
- Keep docs concise, factual, and synced with `database/migrations/` and handlers.
- Planned sections are explicitly marked `PLANNED` until implemented.
