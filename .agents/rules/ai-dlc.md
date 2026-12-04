---
trigger: model_decision
description: "AI-DLC classic (v1) adaptive software development lifecycle workflow for Inception, Construction, and Operations."
---

When the user invokes AI-DLC or requests software development under the project's lifecycle, read and follow `.aidlc/aidlc-rules/aws-aidlc-rules/core-workflow.md` to execute the workflow.

Project-specific constraints:
- All plans, decisions, questions, and approvals are logged under `aidlc-docs/` with `aidlc-docs/audit.md` maintained at every stage.
- Every stage ends at an explicit user approval gate. Do not start Construction or any new Unit without gate approval.
- Bundled Laravel for Go skills under `.agents/skills/` outrank external skills on framework APIs; `vue` supersedes `inertia-frontend` for frontend work.
