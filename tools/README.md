# Tools

Executable utilities that improve how agents interact with projects. Every tool is a
subcommand of one Go binary, `pok`, so there is one thing to install and one set of
conventions to learn.

```sh
go install github.com/FatPandaC8/agent-home/cmd/pok@latest
```

## Commands

| Command | Use case | Used by |
| --- | --- | --- |
| `pok scan [--json] [--knowledge-dir D] [dir]` | Detect languages, tools per verify stage, commands, CI, agent files and adoption state, in one call | [initialization](../workflows/initialization/SKILL.md) |
| `pok adopt [--dry-run] [dir]` | Install the engineering template and agent-home's skills into a project, never overwriting, with only the matching adapters | [initialization](../workflows/initialization/SKILL.md) |
| `pok check knowledge [--knowledge-dir D] [--progress-dir D] [dir]` | Verify the graphs, tasks, `AGENTS.md`, links and fill markers against the project | the `knowledge` stage of every project's `verify` |
| `pok tasks [--run] [--timeout T] [dir]` | List tasks, most actionable first; `--run` re-runs every proof and flags regressions | [continuity](../workflows/continuity/SKILL.md), [verification](../workflows/verification/SKILL.md) |
| `pok check repo [dir]` | agent-home's self-checks: structure, links, skill frontmatter, policies, verify engine, Go import boundaries | agent-home's own [`verify`](../verify) |
| `pok version` | Print the build version | — |

## When to add a tool

Add a command when a workflow step makes agents either:

- compose many shell commands and reason over the output (as scanning did), or
- get a deterministic answer wrong, such as checking that paths exist or that a schema is valid.

Name the workflow step it serves. A tool with no caller is not added.

## Contract

Every command follows these rules. Reviewers check them, and `cmd/pok/main_test.go` covers
each command's exit codes.

### Interface

- `pok <verb> [flags] [dir]`. Flags come before `dir`, and `dir` defaults to `.`.
- Add `--json` when the output is structured data another program may consume.
- No interactive prompts and no colour. Output must be the same in CI and in a terminal.

### Output

- One fact per line, aligned keys, sorted deterministically.
- Problems use the shared finding format from [output.go](../internal/cli/output.go):
  `file:line: problem → fix`. Every finding says what to do next.
- End with a one-line summary (`knowledge: ok`, `knowledge: 3 problems`).
- Keep output short. Show the first relevant lines and say how to see the rest.

### Exit codes

`0` ok · `1` checks ran and found problems · `2` usage error or unusable input.

### Errors

Never panic on user input. Report an unreadable file as a finding, or skip it,
and never crash. Error messages name the fix ("… is not a directory: create it first").

### Code layout

- `internal/<tool>/`: logic, with no dependency on `cmd/` and no global state.
- `cmd/pok/main.go`: flag parsing and dispatch only, plus a line in its usage text.
- No dependencies outside the Go standard library unless the gain is large. Discuss it first.

### Testing

- Table-driven tests in `internal/<tool>/`, against fixtures in [`testdata/`](../testdata/).
- Test failing inputs as well as passing ones. Each finding type needs a test that triggers it.
- One end-to-end case per exit code in `cmd/pok/main_test.go`.

### Documentation

A row in the table above, and the workflow step that uses it.
