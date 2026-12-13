# AGENTS.md

agent-home: shared, agent-neutral resources that make software projects legible and
checkable for coding agents. A template, workflows, policies and one Go CLI, `pok`.
Overview: [README.md](README.md). Structure: [docs/architecture.md](docs/architecture.md).

## Done means `./verify` passes

- `./verify` runs `format`, `lint`, `types`, `test`, `architecture` and `knowledge`. CI runs only this.
- `./verify <stage>` iterates on one stage; `./verify -v` shows full output.
- Needs Go, Node.js (`npx`) and `shellcheck` on `PATH`.

## Where to look

| Need | Read |
| --- | --- |
| Components and how they relate | [docs/architecture.md](docs/architecture.md) |
| Code and tests behind each feature | [docs/feature-graph.md](docs/feature-graph.md) |
| Which Go package may import which (enforced) | [docs/architecture-graph.md](docs/architecture-graph.md) |
| Why it is built this way | [docs/principles.md](docs/principles.md) |
| How to add a template, workflow, skill, tool or policy | [docs/contribution.md](docs/contribution.md) |
| Skills, and how to import one with attribution | [skills/README.md](skills/README.md) |
| Current work | [progress/tasks.yaml](progress/tasks.yaml), [progress/handoff.md](progress/handoff.md) |

## Working rules

- Stay agent-neutral: no `CLAUDE.md` or other agent-specific files (`pok check repo` rejects them).
- Stay project-neutral: nothing here describes one particular project.
- Go code adds a module only with a decision record (see [0010](docs/decisions/0010-yaml-plans-and-declared-dependencies.md)).
- A new `pok` command must serve a named workflow step; see [tools/README.md](tools/README.md).
- Edit the `verify` engine in `templates/engineering/verify` first, then copy it to the root `verify`.
- Update the layout tree and both graphs in the same change as the structure they describe.
- End each session with the [continuity workflow](workflows/continuity/SKILL.md).
