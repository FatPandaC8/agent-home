# pok

`pok` is agent-home's command-line tool. It gives agents deterministic answers about a project
(what it contains, whether its knowledge matches its code, which tasks are proven) and installs
agent-home's template and skills. One binary, Go standard library only.

## Install

```sh
go install github.com/FatPandaC8/agent-home/pok@latest
```

This needs Go (the version in [`go.mod`](../go.mod)). The template and skills are compiled into
the binary, so a project never needs a checkout of agent-home.

## Commands

| Command | Use case | Used by |
| --- | --- | --- |
| `pok scan [--json] [--knowledge-dir D] [dir]` | Detect languages, tools per verify stage, commands, CI, agent files and adoption state, in one call | [initialization](../workflows/initialization/SKILL.md) |
| `pok adopt [--dry-run] [dir]` | Install the engineering template and agent-home's skills into a project, never overwriting, with only the matching adapters | [initialization](../workflows/initialization/SKILL.md) |
| `pok check knowledge [--knowledge-dir D] [--progress-dir D] [dir]` | Verify the graphs, tasks, `AGENTS.md`, links and fill markers against the project | the `knowledge` stage of every project's `verify` |
| `pok tasks [--run] [--timeout T] [dir]` | List tasks, most actionable first; `--run` re-runs every proof and flags regressions | [continuity](../workflows/continuity/SKILL.md), [verification](../workflows/verification/SKILL.md) |
| `pok check repo [dir]` | agent-home's self-checks: structure, links, skills and provenance, policies, verify engine, Go import boundaries | agent-home's own [`verify`](../verify) |
| `pok version` | Print the build version | — |

Flags go before `dir`, and `dir` defaults to the current directory. Exit codes are `0` ok, `1`
findings, `2` usage error. Every finding reads `file:line: problem → fix`.

## Code layout

| Path | Responsibility |
| --- | --- |
| [`main.go`](main.go) | Flag parsing and dispatch only |
| [`internal/cli/`](internal/cli/output.go) | Finding format and exit codes shared by every command |
| [`internal/markdown/`](internal/markdown/markdown.go) | Minimal Markdown reader; link, anchor and Mermaid checks |
| [`internal/progress/`](internal/progress/tasks.go) | `tasks.json` schema and the proof runner |
| [`internal/knowledge/`](internal/knowledge/knowledge.go) | `pok check knowledge` |
| [`internal/scan/`](internal/scan/scan.go) | `pok scan` |
| [`internal/adopt/`](internal/adopt/adopt.go) | `pok adopt` |
| [`internal/repocheck/`](internal/repocheck/repocheck.go) | `pok check repo` |
| [`verify_engine_test.go`](verify_engine_test.go) | Tests the shared `verify` engine script |

Which package may import which is declared in
[docs/architecture-graph.md](../docs/architecture-graph.md) and enforced by `pok check repo`.

The one Go file outside this folder is [`embed.go`](../embed.go) at the repository root. Go can
only embed files at or below a package's directory, and the template and skills are top-level
components of agent-home, so the embedding package has to sit above them.

## Development

- `./verify` from the repository root runs everything CI runs.
- `go test ./pok/...` runs only the Go tests. Fixtures live in [`testdata/`](../testdata/).
- To add a command, follow the contract in [tools/README.md](../tools/README.md).
