# Architecture

agent-home is a central repository of resources that make software projects legible and
checkable for coding agents. It is not an agent runtime, an orchestrator or a multi-agent
framework. It never runs agents; it shapes the repositories agents work in.

## Components

| Component | Responsibility | Consumed by |
| --- | --- | --- |
| [`templates/engineering/`](../templates/engineering/README.md) | Language-agnostic project starting point: `AGENTS.md`, the `verify` gate, enforcement guidance, project knowledge with the Feature and Architecture Graphs, progress tracking | projects, through `pok adopt` |
| [`workflows/`](../workflows/) | Agent procedures shared by all projects: initialization, task execution, verification, continuity | agents, read directly or installed as skills |
| [`skills/`](../skills/README.md) | Specialised capabilities for recurring problems, including seven imported from pstack with license and provenance | agents; installed into projects by `pok adopt` |
| [`tools/`](../tools/README.md) → `pok` | Deterministic operations agents would otherwise compose by hand: scan, adopt, check, tasks | agents, each project's `verify`, agent-home's own `verify` |
| [`policies/`](../policies/README.md) | Cross-project rules, each tied to the code that enforces it | agents and reviewers |
| [`docs/`](.) | Documentation about agent-home itself | contributors |

The Go code behind `pok` is split into modules with declared dependencies; see
[architecture-graph.md](architecture-graph.md). [feature-graph.md](feature-graph.md) maps
each feature to its code and tests.

## How the parts relate

```mermaid
flowchart LR
  subgraph agent-home
    T[templates/engineering]
    W[workflows]
    P[policies]
    K[pok]
  end
  subgraph project
    PA[AGENTS.md]
    PV[verify]
    PK[project-knowledge/]
    PP[progress/]
  end
  K -- "pok adopt copies" --> PA & PV & PK & PP
  PV -- "knowledge stage runs" --> K
  W -- "steps call" --> K
  W -- "steps run" --> PV
  P -- "enforced by" --> K
```

1. `pok adopt` copies the template into a project. From then on, the copy belongs to the project.
2. The project's `verify` runs `pok check knowledge` in its `knowledge` stage, so a project depends
   on the `pok` binary, not on a checkout of agent-home.
3. Workflows are procedures written in terms of `pok` and `./verify`. They tell an agent *when*
   to run which check. The checks themselves live in code.
4. Policies state the rules, and each one links to the code that enforces it.

## Shared resources and project knowledge

| | Shared (agent-home) | Project-specific (in each project) |
| --- | --- | --- |
| What | Template structure, workflows, policies, `pok` | Facts about one codebase: its features, modules, invariants, tasks, decisions |
| Where | this repository | the project's `AGENTS.md`, `project-knowledge/`, `progress/` |
| Changes | through agent-home's contribution process | with the project's own code changes |
| Source of truth | this repository | the project's **code**; documents are checked against it |

Rules that follow from this split:

- agent-home contains no facts about any particular project, and no agent-specific files.
- A project never needs to copy agent-home. It needs the template once, and the `pok`
  binary for checks.
- Language-specific configuration (linter rules, import contracts) lives in the project. The
  template only offers adapters as starting points.
- Template updates do not flow into adopted projects automatically. That is deliberate for
  this milestone. Re-running `pok adopt` adds new template files without touching existing ones.

## Two graphs, no codebase graph

Project knowledge has exactly two graphs, both Markdown documents (not databases):

- The **Feature Graph** maps features to code, tests and docs. It answers "what do I touch, and
  what proves it still works?"
- The **Architecture Graph** maps modules to layers and allowed dependencies. It answers
  "may this code depend on that?"

Both are tables checked against the filesystem, with a small Mermaid overview on top for
humans. There is no codebase graph: navigating code is the job of code tools (search, language
servers, `pok scan`), and a hand-maintained code graph would go stale.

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
├── README.md                     # what agent-home is, quick start
├── verify                        # agent-home's own quality gate
├── go.mod                        # Go module; standard library only
├── embed.go                      # embeds templates/engineering and skills/ into pok (must sit above them)
├── pok/                          # the pok CLI (see pok/README.md)
│   ├── README.md
│   ├── main.go                   # flag parsing and dispatch
│   ├── verify_engine_test.go     # tests the shared verify engine
│   └── internal/
│       ├── cli/                  # finding format, exit codes
│       ├── markdown/             # minimal Markdown reader, link and Mermaid checks
│       ├── progress/             # tasks.json schema, proof runner
│       ├── knowledge/            # pok check knowledge: graphs, entry point, fill markers
│       ├── scan/                 # pok scan: language and tool detection
│       ├── adopt/                # pok adopt: non-destructive template and skill install
│       └── repocheck/            # pok check repo: agent-home self-checks
├── templates/
│   └── engineering/              # the engineering template (see its README)
│       ├── AGENTS.md
│       ├── verify
│       ├── enforcement/
│       │   └── adapters/         # python, typescript, go, rust, shell
│       ├── project-knowledge/
│       │   └── decisions/
│       ├── progress/
│       └── workflows/
├── workflows/
│   ├── initialization/
│   ├── task-execution/
│   ├── verification/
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
├── progress/                     # agent-home's own tasks.json and handoff
├── testdata/                     # fixture projects for pok's tests
└── docs/
    ├── architecture.md           # this file
    ├── architecture-graph.md
    ├── feature-graph.md
    ├── principles.md             # the five sources, mapped to mechanisms
    └── contribution.md
```

`pok check repo` verifies that every entry above exists, and that every top-level entry of the
repository is listed.
