# Tools

Executable utilities that improve how agents interact with projects. Every tool is a
subcommand of one Go binary, `pok`, so there is one thing to install and one set of
conventions to learn.

## Commands

The command list, install instructions and code layout are in [pok/README.md](../pok/README.md).
This page defines what every command must satisfy.

## When to add a tool

Add a command when a workflow step makes agents either:

- compose many shell commands and reason over the output (as scanning did), or
- get a deterministic answer wrong, such as checking that paths exist or that a schema is valid.

Name the workflow step it serves. A tool with no caller is not added.

## Contract

Every command follows these rules. Reviewers check them, and `pok/main_test.go` covers
each command's exit codes.

### Interface

- `pok <verb> [flags] [dir]`. Flags come before `dir`, and `dir` defaults to `.`.
- Add `--json` when the output is structured data another program may consume.
- No interactive prompts and no colour. Output must be the same in CI and in a terminal.

### Output

- One fact per line, aligned keys, sorted deterministically.
- Problems use the shared finding format from [output.go](../pok/internal/cli/output.go):
  `file:line: problem → fix`. Every finding says what to do next.
- End with a one-line summary (`knowledge: ok`, `knowledge: 3 problems`).
- Keep output short. Show the first relevant lines and say how to see the rest.

### Exit codes

`0` ok · `1` checks ran and found problems · `2` usage error or unusable input.

### Errors

Never panic on user input. Report an unreadable file as a finding, or skip it,
and never crash. Error messages name the fix ("… is not a directory: create it first").

### Code layout

- `pok/internal/<tool>/`: logic, with no dependency on `pok/main.go` and no global state.
- `pok/main.go`: flag parsing and dispatch only, plus a line in its usage text.
- Every module outside the Go standard library needs a decision record and a row in
  `docs/architecture.md` under "External dependencies". `pok check repo` enforces the row.

### Testing

- Table-driven tests in `pok/internal/<tool>/`, against fixtures in [`testdata/`](../testdata/).
- Test failing inputs as well as passing ones. Each finding type needs a test that triggers it.
- One end-to-end case per exit code in `pok/main_test.go`.

### Documentation

A row in the command table in [pok/README.md](../pok/README.md#commands), and the workflow step that uses it.
