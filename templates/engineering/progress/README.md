# Progress

State that must survive the end of a session. A new session reads these files and
re-runs the proofs instead of reconstructing the conversation.

| File | Holds | Format |
| --- | --- | --- |
| [tasks.yaml](tasks.yaml) | The to-do list: what needs doing, in priority order, and how to prove each | YAML, changed through `pok tasks` |
| [handoff.md](handoff.md) | What the last session learned that the task list cannot say | Markdown, overwritten each session |
| [approvers](approvers) | The SSH keys of the humans who may approve plans | git allowed signers format |
| [plans/](plans/README.md) | One approved DAG plan per task, with each node's status and evidence | YAML, checked by `pok check knowledge` |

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
| `pok tasks --run` | Runs every `verify` again. A `done` task that fails is a regression. |

Edit `goal`, `acceptance`, `verify` and the order by hand. Then run `pok check knowledge`.
