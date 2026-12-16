# Plans

This page gives the format of a task plan. Agents write plans, and humans approve them before
the work starts.

Each task has one plan: `progress/plans/<task-id>.yaml`. A plan is a static DAG. Each node is
one step with one result. The [task-execution workflow](https://github.com/FatPandaC8/agent-home/blob/main/workflows/task-execution/SKILL.md)
tells when to write, approve, run and verify it. `pok adopt` installs that workflow as
`.agents/skills/task-execution/SKILL.md`.

## Format

```yaml
task: auth-expiry
goal: Expired tokens are rejected with 401
status: running               # pok keeps this up to date
touches: [src/auth/, tests/auth/]
approval:                     # pok plan approve writes this block
  by: ana
  at: "2026-12-13T10:00:00Z"
  hash: sha256:3f9a0c1d2e4b5a69
nodes:
  - id: clock
    task: Inject the clock into auth
    depends_on: []
    expected_output: auth.clock is used everywhere instead of time.time()
    verification: pytest tests/auth/test_clock.py
    status: completed
    evidence:                 # pok plan verify writes this block
      at: "2026-12-13T10:20:00Z"
      exit: 0
  - id: reject
    task: Reject expired tokens with 401
    depends_on: [clock]
    expected_output: A request with an expired token returns 401
    verification: pytest tests/auth/test_expiry.py
    status: pending
  - id: wording
    task: Write the error message
    depends_on: [reject]
    expected_output: The message tells the user to log in again
    verification: "human review: the message is clear to a non-technical user"
    status: pending
```

| Field | Rule |
| --- | --- |
| `task` | The task id in `progress/tasks.yaml`. The file name is `<task>.yaml`. |
| `goal` | The outcome of the whole plan. |
| `touches` | Every path the work changes: a file, a directory ending in `/`, or a glob. Leave out `progress/`. |
| `status` | Write `draft` in a new plan. Then `pok` sets it each time it saves the plan: `draft` (not approved), `approved` (no node started), `running`, `blocked` (a node is blocked) or `completed` (every node completed). |
| `approval` | Written by `pok plan approve`. Do not edit it. |
| `nodes[].id` | Kebab-case and unique in the plan. |
| `nodes[].task` | One step with one result. |
| `nodes[].depends_on` | The ids that must be `completed` first. Use `[]` for none. |
| `nodes[].expected_output` | What exists or is true after the step. |
| `nodes[].verification` | A shell command that exits 0 only on success, or `human review: <what>`. |
| `nodes[].status` | `pending`, `running`, `completed` or `blocked`. |
| `nodes[].waiting_on` | Written by `pok`: the blocked nodes that this node waits for. |
| `nodes[].notes` | Required when `blocked`: the cause and what the node needs. |
| `nodes[].evidence` | Written by `pok plan verify`. Do not edit it. |

`pok` rejects unknown fields, so a typo cannot drop data. `pok` rewrites the file and does not
keep YAML comments. Write notes in `notes`.

## Rules

- The approval stores a hash of the goal and of each node's id, task, dependencies, expected
  output and verification. A change to any of these needs a new approval.
- Status, notes, `waiting_on` and evidence can change without a new approval.
- The human approves. The agent stops after `pok plan check`. The human reads the plan and runs
  `pok plan approve` in their own terminal. The agent never runs it.
- A node can be `running` or `completed` only after its dependencies are `completed`.
- A node can be `completed` only with evidence: exit code 0, or a human confirmation.
- A plan without approval may run only when no `touches` pattern includes a path in
  `progress/protected.yaml`. Otherwise it waits for `pok plan approve`.
- `pok tasks done` refuses a change outside `touches`.
- A plan can be `completed` only when every node is `completed`. `pok plan next` corrects a
  status that is out of date.
- `pok tasks archive` moves the plan of a `done` task to `progress/archive/plans/`.

## Commands

| Command | Does |
| --- | --- |
| `pok plan check` | Checks every plan. `./verify` runs this check in its `knowledge` stage. |
| `pok plan approve --by <name> <plan>` | Records the human's approval and the hash. The human runs it. |
| `pok plan next <plan>` | Lists ready, running, waiting and blocked nodes. Refreshes `waiting_on`. |
| `pok plan verify <plan> <node>` | Runs the verification and records the evidence. |
| `pok plan verify --confirmed "<text>" <plan> <node>` | Records a human review. |

`pok` checks completeness, executability and verifiability. Only the human can confirm
correctness and scope.
