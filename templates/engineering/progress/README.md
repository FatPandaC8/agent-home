# Progress

State that must survive the end of a session. A new session reads these files and
re-runs the proofs instead of reconstructing the conversation.

| File | Holds | Format |
| --- | --- | --- |
| [tasks.json](tasks.json) | What is planned, in progress, blocked or done, and how to prove each | JSON, checked by `pok check knowledge` |
| [handoff.md](handoff.md) | What the last session learned that the task list cannot say | Markdown, overwritten each session |
| [plans/](plans/README.md) | One approved DAG plan per task, with each node's status and evidence | YAML, checked by `pok check knowledge` |

Decisions that outlive a session belong in
[project-knowledge/decisions/](../project-knowledge/decisions/), not here.

## tasks.json

```json
{
  "tasks": [
    {
      "id": "auth-expiry",
      "goal": "Expired tokens are rejected with 401",
      "acceptance": ["Request with expired token returns 401", "Expiry is logged once"],
      "verify": "pytest tests/auth/test_expiry.py",
      "status": "in-progress",
      "notes": "Clock is injected via auth.clock; do not use time.time()"
    }
  ]
}
```

| Field | Required | Rule |
| --- | --- | --- |
| `id` | yes | kebab-case and unique; never reuse an id |
| `goal` | yes | one sentence describing the outcome, not the activity |
| `acceptance` | yes | at least one observable condition |
| `verify` | when `done` | a shell command, run from the project root, that exits 0 only when the goal is met |
| `status` | yes | `todo`, `in-progress`, `blocked` or `done` |
| `notes` | when `blocked` | what blocks it, or what the next session must know |

Unknown fields are rejected, so a typo cannot silently lose data.

## Commands

- `pok tasks` lists tasks, most actionable first.
- `pok tasks --run` runs every `verify` command. A `done` task whose proof fails is a
  regression, and the command exits 1.
