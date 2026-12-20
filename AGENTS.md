# AGENTS.md

agent-home is a shared, agent-neutral harness layer for coding agents.

Done means `./verify` passes. Use `./verify --fast` during work. Use the full gate to finish.

- Read [architecture](docs/architecture.md), [feature graph](docs/feature-graph.md) and
  [architecture graph](docs/architecture-graph.md) for structure.
- Read [tasks](progress/tasks.yaml) and [handoff](progress/handoff.md) for current work.
- Add a Go module only with a decision record.
- Edit `templates/engineering/verify` first, then copy its engine to `verify`.
- Update the layout and both graphs in the same change.
- End with [continuity](workflows/continuity/SKILL.md).
