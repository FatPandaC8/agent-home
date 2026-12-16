# AGENTS.md

Entry point for every coding agent and human contributor. Keep it a map, not a manual:
at most 60 lines, details live in the linked documents.

## Project

<!-- fill: one or two sentences on what this project does and for whom. -->
More: [project-knowledge/overview.md](project-knowledge/overview.md).

## Done means `./verify` passes

- Run `./verify` before reporting any work as finished. A non-zero exit means not done.
- `./verify <stage>` runs one stage: `format`, `lint`, `types`, `test`, `architecture`, `knowledge`.
- Fix `FAIL` lines top to bottom. Report `SKIP` lines as unverified, never as passed.

## Where to look

| Need | Read |
| --- | --- |
| Purpose, scope, commands, glossary | [overview.md](project-knowledge/overview.md) |
| Layers, boundaries, invariants | [architecture.md](project-knowledge/architecture.md) |
| Code and tests behind a feature | [feature-graph.md](project-knowledge/feature-graph.md) |
| Which module may depend on which | [architecture-graph.md](project-knowledge/architecture-graph.md) |
| Why something is the way it is | [decisions/](project-knowledge/decisions/) |
| How to do any task: plan, approval, evidence, report | `.agents/skills/task-execution/SKILL.md` |
| Starting or ending a session | `.agents/skills/continuity/SKILL.md` |
| Current work and how to prove it | [tasks.yaml](progress/tasks.yaml), [plans/](progress/plans/README.md), [handoff.md](progress/handoff.md) |
| How quality is enforced | [.agents/enforcement/README.md](.agents/enforcement/README.md) |
| A skill named in a request (`how`, `why`, `architect`, …) | `.agents/skills/<name>/SKILL.md` |

## Working rules

- Work from `progress/tasks.yaml`. Keep one task `in-progress`; finish it before starting another.
- Do every task with the task-execution workflow and its plan. A plan that touches a path in
  `progress/protected.yaml` needs human approval before you act.
- Use `pok` for checks and plans. Each finding names its fix; follow it.
- A change to a feature or module updates its graph row in the same change.
- End every session by updating `progress/tasks.yaml` and `progress/handoff.md`.
- Record each structural decision in `project-knowledge/decisions/`, with its reasons.
- Docs: one H1, a purpose line, at most 300 lines, short active sentences (ASD-STE100).
- If a mistake could happen again, add a check or test that catches it. Add a rule
  here only when no tool can enforce it.

## Project-specific rules

<!-- fill: rules no tool can enforce, each with its reason. Delete this section if there are none. -->
