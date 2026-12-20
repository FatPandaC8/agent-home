# agent-home

Shared resources that make software projects understandable and checkable by coding agents,
in any language and with any agent.

agent-home shapes repositories and can run existing agents through `pok run`: a short entry point,
one quality gate, project knowledge that is checked against the code, and progress records a
new session can resume from.

## What is here

| | |
| --- | --- |
| [`templates/engineering/`](templates/engineering/README.md) | The project template: `AGENTS.md`, the `verify` gate, enforcement guidance, the Feature and Architecture Graphs, progress tracking |
| [`workflows/`](workflows/) | Agent procedures: [initialization](workflows/initialization/SKILL.md), [task execution](workflows/task-execution/SKILL.md), [continuity](workflows/continuity/SKILL.md) |
| [`tools/`](tools/README.md) | `pok`: scan, adopt, check knowledge, tasks |
| [`policies/`](policies/README.md) | Cross-project rules, each tied to the code that enforces it |
| [`skills/`](skills/README.md) | Conventions for specialised skills (none yet, by design) |
| [`docs/`](docs/architecture.md) | Architecture, [principles](docs/principles.md), [contribution guide](docs/contribution.md) |

## Quick start: set up a project

```sh
go install github.com/FatPandaC8/agent-home/pok@latest

cd your-project
pok scan                 # what the project already has
pok adopt --dry-run      # what would be added; nothing is overwritten
pok adopt
pok guard install
pok protect --update --reason "approved adoption baseline"
pok doctor
./verify                 # the failures are your adoption checklist
```

Then follow the [initialization workflow](workflows/initialization/SKILL.md), or point your
agent at it, until `./verify` passes.

## How it works

- **One gate.** `./verify` runs `format → lint → types → test → architecture → knowledge`. Done
  means it exits 0. Unconfigured stages say `SKIP`, and a gate that verified nothing fails.
- **Checked knowledge.** The graphs are Markdown tables whose paths, tests and dependencies
  `pok check knowledge` verifies against the project.
- **Resumable progress.** `progress/tasks.yaml` gives each task acceptance criteria and a proof
  command, and `pok tasks --run` re-runs those proofs.
- **Mechanisms over instructions.** Every policy links to the code that enforces it. See
  [docs/principles.md](docs/principles.md).

## Working on agent-home

Read [AGENTS.md](AGENTS.md), then run `./verify`.
