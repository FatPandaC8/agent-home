# pok

`pok` is agent-home's command-line tool. It gives agents deterministic answers about a project:
what it contains, whether its knowledge matches its code, and which tasks have proof. It also
installs agent-home's template and skills. It is one binary. Its only module outside the Go standard library is `go.yaml.in/yaml/v3`, for plans.

## Install

```sh
go install github.com/FatPandaC8/agent-home/pok@latest
```

This needs Go (the version in [`go.mod`](../go.mod)). The binary contains the template and skills, so a
project never needs a checkout of agent-home.

## Commands

| Command | Use case | Used by |
| --- | --- | --- |
| `pok scan [--json] [--knowledge-dir D] [dir]` | Detect languages, tools per verify stage, commands, CI, agent files and adoption state, in one call | [initialization](../workflows/initialization/SKILL.md) |
| `pok adopt [--dry-run] [dir]` | Install the engineering template, agent-home's skills and its workflows into a project, never overwriting and never bringing back a project-owned file that was deleted; pok-owned files go under `.agents/` and are listed in the managed `.gitignore` block | [initialization](../workflows/initialization/SKILL.md) |
| `pok adopt update [--dry-run] [--force] [dir]` | Bring template files to the latest version, using `progress/template.lock`; keep deleted project-owned files deleted; report each conflict and exit 1; `--force` takes the template version | [template README](../templates/engineering/README.md#updating-it), when agent-home changes |
| `pok check knowledge [--knowledge-dir D] [--progress-dir D] [dir]` | Verify the graphs, tasks, decisions, docs rules, `AGENTS.md`, links and fill markers against the project | the `knowledge` stage of every project's `verify` |
| `pok tasks [--run] [--timeout T] [dir]` | List the to-do list, most actionable first; `--run` re-runs every proof, archived ones included, and flags regressions | [continuity](../workflows/continuity/SKILL.md), [task execution](../workflows/task-execution/SKILL.md) |
| `pok tasks add [--acceptance A]... [--verify CMD] [--protected P]... [--contract-approved-by NAME] ID GOAL` | Add a fixed task contract at the end of the list | [task execution](../workflows/task-execution/SKILL.md), step 1; [continuity](../workflows/continuity/SKILL.md) |
| `pok tasks start ID` | Set a task in progress and record its base commit; needs acceptance criteria and a plan | [task execution](../workflows/task-execution/SKILL.md), step 2 |
| `pok tasks block ID REASON` | Set a task blocked, with the reason | [task execution](../workflows/task-execution/SKILL.md), step 4 |
| `pok tasks done [--timeout T] ID` | Run the task's proof, check its plan, and check the diff since the base against the plan's `touches` and `progress/protected.yaml`; set it done only if all pass | [task execution](../workflows/task-execution/SKILL.md), step 5 |
| `pok tasks archive` | Move done tasks to `progress/archive/tasks.yaml` and their completed plans to `progress/archive/plans/` | [continuity](../workflows/continuity/SKILL.md), step 1 |
| `pok run [--acceptance A]... [--verify CMD] [--protected P]... [--contract-approved-by NAME] TASK` | Create or read a fixed contract, launch OpenCode headlessly, retry with budgets and run the harness-owned final gate | autonomous runner |
| `pok guard install [dir]` | Install idempotent pre-commit and pre-push hooks that chain existing hooks | guard mode |
| `pok guard check [dir]` | Run protected-file and full-gate checks | guard mode |
| `pok protect [--update] [dir]` | Check or explicitly human-update the git-private protection manifest | guard mode |
| `pok approve-tools --tool T [dir]` | Record a human-approved tool set | adoption |
| `pok catalog` | Print vetted tool defaults for Go, JavaScript and Python | adoption |
| `pok rule add --pattern TEXT --bypass TEXT ID` | Add a protected rule with violation and bypass tests | ratchet |
| `pok rule check [dir]` | Verify rule test samples and run checks | verification |
| `pok garden [dir]` | Report copyable anti-patterns without editing | ratchet |
| `pok source add [--reliability NOTE] URL [dir]` | Fetch and snapshot a research source | research |
| `pok research check [dir]` | Verify source, quote, citation and uncertainty traceability | research |
| `pok done [--timeout T] ID` | Run the full gate and proof, verify the fixed contract, and record harness evidence | task completion |
| `pok doctor [dir]` | Test guard controls with temporary canaries and label advisory controls | self-install |
| `pok report [--json] [--ci] [dir]` | Summarize runs or print the latest evidence hash | evidence meter |
| `pok detect [dir]` | Alias for repository detection | initialization |
| `pok goal "<text>"` | Create a goal contract and sub-task folder | goal orchestration |
| `pok goal check [goal]` | Reject missing proofs, passing baselines and scope conflicts | goal orchestration |
| `pok goal approve --by NAME [goal]` | Human-lock the contract and project snapshot | goal orchestration |
| `pok next [goal]` | Print the next dependency-ready sub-task | orchestration |
| `pok status [--json] [goal]` | Print harness-owned task state and evidence | orchestration |
| `pok handoff [goal] NOTE` | Append an advisory fresh-context handoff | continuity |
| `pok done --goal [goal]` | Run all sub-task proofs and the full gate | goal completion |
| `pok review [goal]` | Generate evidence-derived Markdown and HTML review packs | review |
| `pok improve --report [goal]` | Cluster evidence patterns without editing | self-improvement |
| `pok note TEXT` | Append a manual intervention to evidence | trial protocol |
| `pok safe-run [goal]` | Check isolation and per-task budgets | unattended safety |
| `pok plan check [--progress-dir D] [dir]` | Check every plan: structure, approval hash and node states | [task execution](../workflows/task-execution/SKILL.md), step 2 |
| `pok plan approve --by NAME FILE` | Record the human's approval of correctness and scope, with the structure hash | [task execution](../workflows/task-execution/SKILL.md), step 2 |
| `pok plan next FILE` | List ready, running, waiting and blocked nodes, and refresh `waiting_on` | [task execution](../workflows/task-execution/SKILL.md), step 3 |
| `pok plan verify [--timeout T] [--confirmed TEXT] FILE NODE` | Run a node's verification and record the evidence | [task execution](../workflows/task-execution/SKILL.md), step 4 |
| `pok check diff [--base REF] [--knowledge-dir D] [--progress-dir D] [dir]` | Fail weakened checks and structural changes that no decision record in the same diff names, and source code changed without a task (no change in `progress/`) | [task execution](../workflows/task-execution/SKILL.md), step 4; CI |
| `pok check repo [dir]` | agent-home's self-checks: structure, links, docs rules, skills and provenance, policies, verify engine, Go import boundaries | agent-home's own [`verify`](../verify) |
| `pok version` | Print the build version | — |

Flags go before `dir`, and `dir` defaults to the current directory. Exit codes are `0` ok, `1`
findings, `2` usage error. Every finding reads `file:line: problem → fix`.

## Code layout

| Path | Responsibility |
| --- | --- |
| [`main.go`](main.go) | Flag parsing and dispatch only |
| [`internal/cli/`](internal/cli/output.go) | Finding format and exit codes shared by every command |
| [`internal/markdown/`](internal/markdown/markdown.go) | Minimal Markdown reader; link, anchor and Mermaid checks |
| [`internal/docrules/`](internal/docrules/docrules.go) | Docs rules: size, scaffolds, decision records, ASD-STE100 style |
| [`internal/progress/`](internal/progress/tasks.go) | `tasks.yaml` schema, status changes and the proof runner |
| [`internal/harness/`](internal/harness/runner.go) | Run budgets, adapters, protected manifests and append-only evidence |
| [`internal/knowledge/`](internal/knowledge/knowledge.go) | `pok check knowledge` |
| [`internal/scan/`](internal/scan/scan.go) | `pok scan` |
| [`internal/adopt/`](internal/adopt/adopt.go) | `pok adopt` |
| [`internal/repocheck/`](internal/repocheck/repocheck.go) | `pok check repo` |
| [`verify_engine_test.go`](verify_engine_test.go) | Tests the shared `verify` engine script |

[docs/architecture-graph.md](../docs/architecture-graph.md) declares which package may import
which, and `pok check repo` enforces it.

The one Go file outside this folder is [`embed.go`](../embed.go) at the repository root. Go can
only embed files at or below a package's directory. The template and skills are top-level
components of agent-home. So the embedding package must sit above them.

## Development

- `./verify` from the repository root runs everything CI runs.
- `go test ./pok/...` runs only the Go tests. Fixtures live in [`testdata/`](../testdata/).
- To add a command, follow the contract in [tools/README.md](../tools/README.md).
