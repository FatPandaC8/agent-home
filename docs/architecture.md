# Architecture

This document explains how agent-home is built and which properties must always hold. It is for
contributors and for agents that change agent-home.

## Context

agent-home holds resources that make software projects legible and checkable for coding agents.
The optional runner wraps existing agents. It never owns or implements model and tool loops.

| Component | Responsibility | Consumed by |
| --- | --- | --- |
| [`templates/engineering/`](../templates/engineering/README.md) | Language-agnostic project starting point: `AGENTS.md`, the `verify` gate, enforcement guidance, project knowledge, progress tracking | projects, through `pok adopt` |
| [`templates/research/`](../templates/research/brief.md) | Research source, claim and report layout with traceability gates | projects, through `pok adopt research` |
| [`workflows/`](../workflows/) | Agent procedures for all projects: initialization, task execution (plan, check, execute, verify, report), continuity | agents; `pok adopt` installs them into projects' `.agents/skills/` |
| [`skills/`](../skills/README.md) | Specialised capabilities, including skills imported from pstack with license and provenance | agents; `pok adopt` installs them into projects |
| [`pok/`](../pok/README.md) | The CLI: deterministic operations that agents would otherwise compose by hand | agents, each project's `verify`, agent-home's own `verify` |
| [`pok/internal/harness/`](../pok/internal/harness/harness_test.go) | Run budgets, OpenCode adapter, protected manifests and append-only evidence | `pok run` |
| [`tools/`](../tools/README.md) | The contract every `pok` command follows | contributors |
| [`policies/`](../policies/README.md) | Cross-project rules, each tied to the code that enforces it | agents and reviewers |
| [`docs/`](overview.md) | agent-home's own project knowledge | contributors |

```mermaid
flowchart LR
  subgraph agent-home
    T[templates/engineering]
    S[skills]
    W[workflows]
    P[policies]
    K[pok]
  end
  subgraph project
    PA[AGENTS.md]
    PV[verify]
    PK[project-knowledge/]
    PS[.agents/skills/]
  end
  K -- "pok adopt copies" --> PA & PV & PK & PS
  PV -- "knowledge stage runs" --> K
  W -- "steps call" --> K
  P -- "enforced by" --> K
```

## Layers

[architecture-graph.md](architecture-graph.md) gives each module its layer. Lower layers never
depend on higher ones.

| Layer | Level | Holds |
| --- | --- | --- |
| foundation | 0 | Output format, Markdown reading, docs rules |
| resources | 0 | The template and skills, embedded into `pok` |
| checks | 1 | Each `pok` command's logic |
| command | 2 | `pok/main.go`: flag parsing and dispatch |
| guidance | 3 | Workflows, policies, conventions and docs, which link to the code |

## Invariants

| Invariant | Why | Enforced by |
| --- | --- | --- |
| Go imports follow the architecture graph | Boundaries that only exist in prose erode | `pok check repo` ([imports.go](../pok/internal/repocheck/imports.go)) |
| Every Go module is declared under External dependencies | The supply chain stays small and visible | `pok check repo` ([repocheck.go](../pok/internal/repocheck/repocheck.go)) |
| A plan runs only after a human approves it, and a node completes only with evidence | The agent cannot grade its own work | [check.go](../pok/internal/plan/check.go) |
| agent-home has no agent-specific instruction files | It must work for every agent | `pok check repo` |
| Both copies of the `verify` engine are identical | One engine, one behaviour | `pok check repo` |
| Docs have a scaffold, at most 300 lines and 80% ASD-STE100 style | Agents and people read them quickly | [docrules](../pok/internal/docrules/docrules.go) |
| Every decision records its reasons | A future session must not undo it by accident | [decisions.go](../pok/internal/docrules/decisions.go) |
| `pok adopt` never overwrites a file, and never brings back a project-owned file that the project deleted | A project's own work comes first | [adopt.go](../pok/internal/adopt/adopt.go), [update.go](../pok/internal/adopt/update.go) |
| Pok-owned installs land under `.agents/` and the managed `.gitignore` block lists each one | A fresh clone regenerates them with `pok adopt`; `git status` stays clean | [gitignore.go](../pok/internal/adopt/gitignore.go) |
| `pok run` runs the final gate and protected-file referee | The agent cannot approve its own result or change the inspector | [runner.go](../pok/internal/harness/runner.go), [referee.go](../pok/internal/harness/referee.go) |
| Harness evidence is append-only outside the project | The agent cannot rewrite or use the record as context | [evidence.go](../pok/internal/harness/evidence.go) |
| agent-home holds no facts about one project | Shared resources stay reusable | review |

## Data flow

1. `pok adopt` copies the template, the skills and the workflows into a project. The workflows
   go into `.agents/skills/` because they use the skill format, and the enforcement guide into
   `.agents/enforcement/`. From then on, the copies belong to the project, and the managed
   `.gitignore` block lists each installed directory so `git status` stays clean. Project-owned
   files (`AGENTS.md`, `verify`, `project-knowledge/`, `progress/`) stay at the root, committed.
2. The project's `verify` runs `pok check knowledge` in its `knowledge` stage. A project depends
   on the `pok` binary, not on a checkout of agent-home.
3. Workflows tell an agent *when* to run which check. The checks live in code.
4. Policies state the rules. Each policy links to the code that enforces it.

## External dependencies

| Dependency | Used for | Failure behaviour |
| --- | --- | --- |
| `go.yaml.in/yaml/v3` | Read and write task plans | Built into `pok`; no runtime fetch |
| Go toolchain (version in `go.mod`) | Build and test `pok`; install it in projects | `verify` stops at `types` or `test` |
| Node.js with `npx` | Run `markdownlint-cli2` (pinned in `verify`) | The `lint` stage fails |
| `shellcheck` | Lint both `verify` scripts | The `lint` stage fails |
| GitHub Actions | Run `./verify` on push and pull request | CI fails; local `./verify` still works |
| pstack (cursor/plugins) | Source of the imported skills, pinned by commit | No runtime link; updates need a new import |

## Shared resources and project knowledge

| | Shared (agent-home) | Project-specific (in each project) |
| --- | --- | --- |
| What | Template structure, workflows, policies, skills, `pok` | Facts about one codebase: features, modules, invariants, tasks, decisions |
| Where | this repository | the project's `AGENTS.md`, `project-knowledge/`, `progress/` |
| Changes | through agent-home's contribution process | with the project's own code changes |
| Source of truth | this repository | the project's **code**; `pok` checks documents against it |

Rules that follow from this split:

- agent-home contains no facts about any particular project, and no agent-specific files.
- A project never needs to copy agent-home. It needs the template once and the `pok` binary.
- Language-specific configuration lives in the project. The template ships no tool commands:
  each project writes its own `verify` stages.
- `pok adopt update` brings template changes into adopted projects. It never overwrites a file
  that the project changed.

## Two graphs, no codebase graph

Project knowledge has exactly two graphs. Both are Markdown documents, not databases.

- The **Feature Graph** maps features to code, tests and docs. It answers "what do I touch, and
  what proves it still works?"
- The **Architecture Graph** maps modules to layers and allowed dependencies. It answers "may this
  code depend on that?"

Both are tables that `pok` checks against the filesystem, with a small Mermaid overview for
people. There is no codebase graph. Code tools (search, language servers, `pok scan`) navigate
code, and a hand-made code graph would go stale.

## Layout

```text
agent-home/
├── .editorconfig                 # whitespace conventions
├── .github/
│   └── workflows/
│       └── verify.yml            # CI: runs ./verify, nothing else
├── .gitignore
├── .markdownlint-cli2.jsonc      # markdown lint rules (lint stage)
├── AGENTS.md                     # entry point for agents working on agent-home
├── INSTALL.md                    # self-install guide for any agent harness
├── README.md                     # what agent-home is, quick start
├── verify                        # agent-home's own quality gate
├── style/
│   └── ste.yaml                  # plain-language documentation style rules
├── go.mod                        # Go module; its one dependency is declared below
├── go.sum                        # checksums of that dependency
├── embed.go                      # embeds the template, skills/ and workflows/ into pok (must sit above them)
├── pok/                          # the pok CLI (see pok/README.md)
│   ├── README.md
│   ├── main.go                   # flag parsing and dispatch
│   ├── verify_engine_test.go     # tests the shared verify engine
│   └── internal/
│       ├── cli/                  # finding format, exit codes
│       ├── harness/              # runner, adapter, referee and evidence
│       ├── markdown/             # minimal Markdown reader, link and Mermaid checks
│       ├── docrules/             # docs rules: size, scaffolds, decisions, ASD-STE100 style
│       ├── source/               # which files are source code and which are tests
│       ├── progress/             # tasks.yaml schema, proof runner
│       ├── plan/                 # pok plan: DAG plans, approval hash, evidence
│       ├── knowledge/            # pok check knowledge: graphs, entry point, fill markers
│       ├── scan/                 # pok scan: language and tool detection
│       ├── adopt/                # pok adopt: non-destructive template and skill install
│       ├── research/             # source snapshots and traceability checks
│       ├── rules/                # deterministic mistake ratchets and garden reports
│       ├── repocheck/            # pok check repo: agent-home self-checks
│       └── diffcheck/            # pok check diff: changes that need a decision record
├── templates/
│   └── engineering/              # the engineering template (see its README)
│       ├── AGENTS.md
│       ├── verify
│       ├── .github/workflows/    # CI for adopted projects
│       ├── .agents/
│       │   └── enforcement/      # what each verify stage must enforce; installs under .agents/
│       ├── project-knowledge/
│       │   └── decisions/
│       ├── progress/
│       │   └── plans/            # plan format
│       └── workflows/
│   └── research/                 # traceable research source and claim gate
├── workflows/
│   ├── initialization/
│   ├── task-execution/           # the one workflow for every task
│   └── continuity/
├── skills/                       # convention + imported pstack skills (installed by pok adopt)
│   ├── correct/                  # SKILL.md, LICENSE, PROVENANCE.md in each
│   ├── reflect/
│   ├── architect/
│   ├── arena/                    # plus the four principle-* skills arena uses
│   ├── how/
│   ├── why/
│   ├── in-your-own-words/
│   └── sharpen/
├── tools/                        # tool contract and command index
├── policies/                     # cross-project rules with enforcement links
├── progress/                     # agent-home's own tasks.yaml, plans, handoff and archive/
├── testdata/                     # fixture projects for pok's tests
├── style/                        # protected documentation-style rules and baseline
│   └── ste.yaml                  # own project glossary and checkable limits
└── docs/                         # agent-home's own project knowledge (pok check knowledge --knowledge-dir docs)
    ├── overview.md
    ├── architecture.md           # this file
    ├── architecture-graph.md
    ├── feature-graph.md
    ├── status.md                 # honest mechanism inventory
    ├── trial.md                  # real-agent trial protocol
    ├── principles.md             # the five sources, mapped to mechanisms
    ├── contribution.md
    ├── audit.md                  # enforce-or-advise audit
    ├── threat-model.md           # cheats and independent backstops
    ├── knowledge-provenance.md   # provenance design
    └── decisions/                # why agent-home is built this way
```

`pok check repo` verifies that every entry above exists. It also verifies that the tree lists
every top-level entry of the repository.
