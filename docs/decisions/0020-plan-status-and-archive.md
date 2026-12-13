# 0020: Plans carry a status, and pok archives done work

This record explains why plans have a status and why done tasks move to an archive.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

`progress/tasks.yaml` and `progress/plans/` grew with each finished task. A reader had to skip
done work to find the open work. A plan showed its state only through the status of each node.
The owner wants a status on each plan, and a `pok` command that moves finished tasks and plans
to an archive.

## Options considered

1. Delete done tasks and plans, and rely on `git log`.
2. Keep everything in place, and filter the output of `pok tasks`.
3. Move done tasks and their plans to `progress/archive/` with one command, and keep their proofs.

## Decision

Each plan has a top-level `status`: `draft`, `approved`, `running`, `blocked` or `completed`.
`pok` derives it from the approval and the nodes, and writes it each time it saves the plan.
`pok plan check` rejects a missing or unknown status, and `completed` when a node is not
completed.

`pok tasks archive` moves each `done` task to `progress/archive/tasks.yaml`, and its plan to
`progress/archive/plans/`. It refuses the whole move when the plan of a done task is not
completed. One command moves tasks and plans together, so an active task never loses its plan.

## Reasons

Proofs are the regression suite, so deletion would lose them. A filter would not make the files
shorter. `pok` writes the status, so the agent does not have to keep it correct by hand. `pok
tasks --run` runs the archived proofs too, so archiving never weakens the checks.

## Consequences

`pok tasks add` refuses an id that is in the archive. `pok check knowledge` checks the archive:
each archived task is done, no id is both active and archived, and each archived plan is
completed. Links to a plan file break when the plan moves, so documents link to the plan folder.

## Enforced by

`Derive` in [plan.go](../../pok/internal/plan/plan.go), `Archive` and `CheckArchive` in
[archive.go](../../pok/internal/plan/archive.go), and
[archive.go](../../pok/internal/progress/archive.go), tested in
[archive_test.go](../../pok/internal/plan/archive_test.go) and
[plan_test.go](../../pok/internal/plan/plan_test.go).
