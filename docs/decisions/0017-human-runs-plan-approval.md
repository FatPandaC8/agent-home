# 0017: The human approves a plan by running pok plan approve, without commit signing

This record explains why signed approvals were removed. It replaces
[0015](0015-signed-plan-approvals.md).

- **Status:** accepted
- **Date:** 2026-12-13

## Context

Decision 0015 required each approval to be a commit with the human's SSH signature. The owner
uses agent-home alone and watches every session. Setting up keys and signing each approval cost
more than the risk it removed.

## Options considered

1. Keep signed approvals.
2. Keep the code, but make the check optional.
3. Remove signing. The agent stops after `pok plan check`. The human reads the plan file and runs
   `pok plan approve` in their own terminal.

## Decision

Option 3. The task-execution workflow tells the agent to end its turn after `pok plan check` and
never to run `pok plan approve`, even when the human writes "approved" in the chat. The code,
test, `--signed` flag, template approvers file and CI steps are removed. The done task
`signed-approvals` is deleted from `progress/tasks.yaml`, because its proof no longer tests
anything.

## Reasons

The owner wants a simple flow. Unused optional code goes stale. The approval hash still blocks a
plan that changed after approval, and `pok plan next` and `pok plan verify` still refuse an
unapproved plan.

## Consequences

`pok` cannot tell whether the human or the agent ran `pok plan approve`. The workflow rule and the
human's review of the agent's output cover that. If unattended agents run later, commit `9b99061`
holds the signing code.

## Enforced by

[check.go](../../pok/internal/plan/check.go) (approval present and hash unchanged); human review:
who ran `pok plan approve`.
