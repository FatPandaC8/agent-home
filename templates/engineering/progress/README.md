# Progress

State that must survive the end of a session. A new session reads these files and
re-runs the proofs instead of reconstructing the conversation.

| File | Holds | Format |
| --- | --- | --- |
| [tasks.yaml](tasks.yaml) | The to-do list: what needs doing, in priority order, and how to prove each | YAML, changed through `pok tasks` |
| [handoff.md](handoff.md) | What the last session learned that the task list cannot say | Markdown, overwritten each session |
| [plans/](plans/README.md) | One approved DAG plan per task, with each node's status and evidence | YAML, checked by `pok check knowledge` |
| `archive/` | Done tasks and their completed plans, moved by `pok tasks archive` | YAML, checked by `pok check knowledge` |
| [protected.yaml](protected.yaml) | The paths that change only through a plan the human approved | YAML, edited by the human |

Decisions that outlive a session belong in
[project-knowledge/decisions/](../project-knowledge/decisions/), not here.

## tasks.yaml

`tasks.yaml` is the to-do list for agents. A plan is the work on one task now. A task is
anything that needs doing, now or later. The order of the list is the priority.

```yaml
tasks:
  - id: auth-expiry
    goal: Expired tokens are rejected with 401
    status: in-progress
    acceptance:
      - A request with an expired token returns 401
      - The expiry is logged once
    verify: pytest tests/auth/test_expiry.py
    notes: The clock is injected through auth.clock. Do not use time.time().
  - id: rate-limit
    goal: Login attempts are rate limited
    status: todo
```

A task needs more fields as it moves on:

| Status | Required fields |
| --- | --- |
| `todo` | `id` (kebab-case, never reused) and `goal` (the outcome, in one sentence) |
| `in-progress` | also `acceptance` (observable conditions) and a plan in `plans/<id>.yaml` |
| `blocked` | also `notes`: what blocks it and what it needs |
| `done` | also `verify`: a command, run from the project root, that exits 0 only when the goal is met |

When a contract protects paths, add `protected` and `contract_approved_by`. The human approves
the contract before `pok run` launches it. The runner does not accept the contract itself.

Only one task is `in-progress` at a time. Unknown fields are rejected, so a typo cannot lose
data. `pok` rewrites the file and does not keep YAML comments.

## Commands

Agents read and change the list through `pok`. Each command checks what the new status needs.

| Command | Does |
| --- | --- |
| `pok tasks` | Lists the tasks, most actionable first |
| `pok tasks add [--acceptance A]... [--verify CMD] ID GOAL` | Adds a to-do at the end. Use it for work found along the way. |
| `pok tasks start ID` | Sets `in-progress`. Needs `acceptance` and a plan. |
| `pok tasks block ID REASON` | Sets `blocked` and writes the reason in `notes` |
| `pok tasks done ID` | Runs `verify` and checks the plan. Sets `done` only when both pass. |
| `pok tasks archive` | Moves each `done` task to `archive/tasks.yaml`, and its plan to `archive/plans/`. It refuses a plan that is not `completed`. |
| `pok tasks --run` | Runs every `verify` again, archived tasks included. A `done` task that fails is a regression. |

Edit `goal`, `acceptance`, `verify` and the order by hand. Then run `pok check knowledge`.

## Protected paths

`protected.yaml` lists the paths where a change needs the human's judgment: the gate, CI, the
dependency manifests, the decisions and the architecture graph. Each plan declares the paths it
changes in `touches`. A plan whose `touches` include a protected path waits for the human to run
`pok plan approve`. Other plans run without approval. `pok tasks done` compares the diff since
the task started with `touches`. It refuses a file outside them. Without approval, it also
refuses a protected file and a weakened check. The human edits `protected.yaml`, and the file
protects itself.

## Archive

Run `pok tasks archive` when a session ends, so that `tasks.yaml` and `plans/` hold only open
work. Archived tasks keep their proofs, and `pok tasks --run` still runs them. An archived id is
never used again: `pok tasks add` refuses it.
