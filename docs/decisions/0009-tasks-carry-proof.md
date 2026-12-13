# 0009: Tasks carry their own proof

This record explains the format of `progress/tasks.json`.

- **Status:** superseded by 0013
- **Date:** 2026-12-12

## Context

A new session has no memory of the last one. A narrative note can claim work is done when it
is not.

## Options considered

- A Markdown progress log.
- A JSON task list where each task has acceptance criteria and a proof command.

## Decision

`progress/tasks.json` lists tasks with an id, goal, acceptance, status and a `verify` command. A
task cannot be `done` without that command.

## Reasons

A new session re-runs the proofs and knows the real state. JSON with unknown fields rejected
resists silent edits better than prose.

## Consequences

Each session updates the file. `handoff.md` keeps the reasoning that JSON cannot hold.

## Enforced by

`tasks.go` in `pok check knowledge`, and `pok tasks --run` for regressions.
