---
name: task-execution
description: Plan, check, execute, verify and report any piece of agent work through one approved DAG plan. Use when implementing a feature, fixing a bug, refactoring, or doing any task in a repository that has AGENTS.md, ./verify and progress/tasks.yaml, and when asked whether work is done.
---

# Task execution

Every task goes through one workflow. The agent plans before it acts. A human checks the plan
before it runs. Each result needs evidence that `pok` records.

```mermaid
flowchart LR
  P[1 Plan] --> VP[2 Verify plan]
  VP -- "pok finds problems" --> P
  VP -- "human approves" --> E[3 Execute]
  E --> VE[4 Verify execution]
  VE -- "node fails" --> E
  VE -- "plan is no longer feasible" --> VP
  VE --> R[5 Report]
```

## Steps

1. **Plan.** Write `progress/plans/<task-id>.yaml`. The format is in
   `progress/plans/README.md`, which `pok adopt` installs. In agent-home it is
   `templates/engineering/progress/plans/README.md`.
   - Pick the first `todo` in `pok tasks`, or add the request with `pok tasks add`. Give it
     `acceptance` and `verify` in `progress/tasks.yaml`.
   - Read the feature row in `project-knowledge/feature-graph.md` and the module row in
     `architecture-graph.md` before you choose nodes.
   - Give each node one result, its dependencies, its expected output and its verification.
   - List in `touches` every path that the work will change: files, directories ending in `/`,
     or globs. `pok tasks done` refuses a change outside them. Files in `progress/` belong to
     the workflow and need no entry.
   - Write each verification as a shell command. Use `human review: <what to check>` only when
     no command can prove the result.
   - Keep each verification inside the work of its node. Commands such as `go test ./...`,
     `./verify` or a link check read the whole repository, so they also test other nodes' files.
     Put such commands in the last node.
   - Put a removal or rename in the same node as every document and link that names it.
     Otherwise the node cannot pass until a later node runs.
   - When a verification uses grep, search only the files that the node changes. Do not search
     a folder that holds the plan, because the plan names the same words. Look for a unique
     marker, or match a whole line with `grep -x`. A common word can already be in the file, and
     then the check can never pass.
   - A small task can have one node. Every task has a plan.
2. **Verify the plan.** Run `pok plan check`. It checks three criteria:
   - completeness: every node has a task, an expected output and a verification;
   - executability: ids are unique, every dependency exists, and the plan has no cycle;
   - verifiability: every verification is a command or names what a human reviews.

   Then run `pok plan next <plan>`. A plan needs the human's approval when its `touches`
   include a path in `progress/protected.yaml`, and `pok plan next` then names that path. Also
   ask for approval when a node does something irreversible. Otherwise run
   `pok tasks start <task>` and execute: `pok tasks done` checks the scope from the diff.

   To ask for approval, show the plan to the human and ask two questions: "Does this plan solve
   the right problem?" and "Does it stay inside the task?" Then stop and end your turn. The
   human reads the plan file and, if they agree, runs this in their terminal:

   ```sh
   pok plan approve --by <name> <plan>
   ```

   Never run `pok plan approve` yourself, even when the human says "approved" in the chat.
   Never edit `progress/protected.yaml` to avoid an approval: the file protects itself.
3. **Execute.** Run `pok plan next <plan>`. It lists the `READY` nodes.
   - Set a node to `status: running` before you start it.
   - Run `READY` nodes in parallel only when they do not change the same files.
   - Do not change the nodes, dependencies or verifications. `pok` detects the change through
     the approval hash.
   - If a node needs a change that the plan does not include, stop. Do not widen the scope.
   - Get human confirmation before an irreversible action, even inside an approved plan.
4. **Verify the execution.** Run `pok plan verify <plan> <node>` for each node.
   - On a pass, `pok` sets the node to `completed` and records the evidence.
   - On a fail, fix the cause and verify again. Never weaken a test, a lint rule or `verify`.
   - If you cannot fix it, set `status: blocked` and write the reason in `notes`. Run
     `pok plan next`. It marks the nodes that wait on the blocked node. Continue the branches
     that do not depend on it.
   - If the plan is no longer feasible, stop the affected nodes. Propose a new plan to the
     human and approve it again.
   - When all nodes are completed, run `./verify` and `pok tasks --run`. Then compare the
     whole result with the plan's goal and the task's `acceptance`.
   - Update the graphs, `architecture.md` and the decision records in the same change.
   - Run `pok check diff --base <main branch>`. A weakened check or a structural change needs
     a decision record that names it.
5. **Report.** Tell the human:
   - what the work achieved, compared with the goal;
   - which nodes are completed and which are blocked, with the reason for each block;
   - the evidence: the `./verify` summary line and each node's verification;
   - every `SKIP` in `./verify`, because a skipped stage is not verified;
   - the open problems and risks.

   Write only what ran and what it showed. Never write "should work". Run
   `pok tasks done <task>` after `./verify` passes. It sets `done` only when the proof passes
   and every node is completed. Add work found along the way with `pok tasks add`.

## Done when

- `pok plan check` passes, and the human approved the plan.
- Every node is `completed` with evidence, or `blocked` with notes in the report.
- `./verify` exits 0, and `pok tasks --run` reports 0 regressions.
- The report gives the evidence and the remaining risks.
