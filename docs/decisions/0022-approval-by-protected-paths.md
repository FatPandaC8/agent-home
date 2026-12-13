# 0022: A plan needs approval only when it touches a protected path

This record explains when the human approves a plan, and how `pok` checks the scope of the
work without the human.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

Every plan needed the human's approval, even a small change that needed no judgment. The owner
wants every task to keep its plan, and to approve only the plans that need it. The approval
checks two things: correctness and scope. `./verify` and the task proof already check
correctness.

## Options considered

1. Approve after the work, when the diff has a structural change or more than 100 lines.
2. Let the human choose a level of autonomy for each task.
3. Review the result in a pull request, and require a review only for protected paths.
4. Let each plan declare the paths it touches, and require approval only when they include a
   protected path. Check the diff against the declared paths when the task finishes.

## Decision

Each plan has `touches`, a list of path patterns. `progress/protected.yaml` lists the paths
where a change needs the human: the gate, CI, the dependency manifests, the decisions and the
architecture graph. The file protects itself. A plan whose `touches` overlap a protected path
cannot run until the human runs `pok plan approve`. Other plans run without approval.

`pok tasks start` records the commit that the task starts from. `pok tasks done` compares the
diff since that commit with `touches` and refuses a changed file outside them. Under a plan
without approval, it also refuses a changed protected file and a weakened check. An approved
plan without `touches` keeps the earlier rules, so older approvals stay valid.

## Reasons

Option 4 decides before the work, so no work waits for an approval after it is done. It has no
size limit to tune. It turns scope, which the human checked by reading, into a check on each
file. The owner controls it with one list of paths. Option 1 decides too late. Option 2 does not
check scope. Option 3 needs a branch and a pull request for every task.

## Consequences

The agent must list every path it changes, or `pok tasks done` refuses. The overlap test
compares the parts of two patterns before the first wildcard, so a broad pattern such as `*.md`
asks for approval. Files in `progress/` are not checked against `touches`, except
`protected.yaml`.

## Enforced by

`Gate` in [check.go](../../pok/internal/plan/check.go), `Protected`, `Match` and `Overlaps` in
[scope.go](../../pok/internal/plan/scope.go), and `scope` in [main.go](../../pok/main.go),
tested in [plan_test.go](../../pok/internal/plan/plan_test.go),
[scope_test.go](../../pok/internal/plan/scope_test.go) and [main_test.go](../../pok/main_test.go).
