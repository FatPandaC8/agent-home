# 0021: The template ships no language adapters

This record explains why the template no longer ships ready-made `verify` stage commands.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

The template shipped five adapter files with stage commands for Python, TypeScript, Go, Rust and
shell. `pok adopt` copied the files that matched the languages it detected. Each new ecosystem
needed one more file in agent-home, and the commands were only starting points: each project
still chose its own tools and versions.

## Options considered

1. Keep the five adapters, and let `pok adopt` write the stage commands from them.
2. Keep the five adapters as they are, and add more when a project needs them.
3. Remove the adapters. Each project writes its own stages when it adopts the template.

## Decision

The template ships no adapters. `pok adopt` copies the same files for every project and does
not detect languages. The initialization workflow tells the agent to write each stage with the
project's own tools. `pok scan` lists the tools it finds, as hints. `.agents/enforcement/README.md`
says what each stage must check.

## Reasons

The owner wants each project to build its tooling when it adopts the template. A command that
agent-home ships for every project fits no project exactly. An agent can write a stage from the
stage definition and the tools that `pok scan` finds. agent-home has less to maintain.

## Consequences

A new project starts with every tool stage at `SKIP` until the agent writes it. For a project
adopted earlier, `pok adopt update` deletes the adapter files that the project never edited,
because the lock lists them and the template no longer has them. An edited adapter file is a
conflict.

## Enforced by

`sources` in [adopt.go](../../pok/internal/adopt/adopt.go) copies the template without a
language filter, tested in [adopt_test.go](../../pok/internal/adopt/adopt_test.go).
