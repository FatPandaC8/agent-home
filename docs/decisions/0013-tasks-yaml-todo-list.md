# 0013: Tasks are a YAML to-do list that agents change through pok

This record explains the task list format and how it differs from a plan. It replaces
[0009](0009-tasks-carry-proof.md) and keeps its rule that a done task needs a proof.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

Plans and tasks looked alike, and both held an id and a goal. The owner defined the difference:
a plan is the work on one task now, and a task is anything that needs doing. Every task needed
acceptance criteria, even a rough idea. Agents edited the JSON file by hand.

## Options considered

1. Remove the task list and keep only plans.
2. Merge each task and its plan into one file.
3. Keep a separate to-do list in YAML, with requirements that grow with the status, and `pok`
   commands that change it.

## Decision

`progress/tasks.yaml` is the to-do list, in priority order. A `todo` needs an id and a goal. An
`in-progress` task also needs acceptance criteria and a plan. A `blocked` task needs notes. A
`done` task needs a proof command. `pok tasks add`, `start`, `block` and `done` change a task and
check what the new status needs. `pok tasks done` runs the proof and checks the plan first.

## Reasons

A to-do list must accept a rough idea, or agents stop recording the work they find. Plans are
too heavy for ideas that wait. YAML matches the plans and is easy to read. Status changes through
`pok` cannot skip a requirement, and `done` needs a passing proof, not the agent's claim.

## Consequences

`tasks.json` is no longer read, and `pok check knowledge` reports a file that is left over. Only
one task is in progress at a time. `pok` rewrites the file, so YAML comments are lost. The
`scan` module now imports `progress` to learn the file name.

## Enforced by

[tasks.go](../../pok/internal/progress/tasks.go) and [edit.go](../../pok/internal/progress/edit.go)
in `pok tasks` and `pok check knowledge`.
