---
name: task-execution
description: Carry one change from objective to verified result in small, checked steps. Use when implementing a feature, fixing a bug or refactoring in a repository that has AGENTS.md, ./verify and progress/tasks.json.
---

# Task execution

Take one change from its objective to a verified result, in small steps that each end in a check.

## Steps

1. **Define done before coding.** Add or update an entry in `progress/tasks.json`:
   - `goal`: the outcome, not the activity.
   - `acceptance`: observable conditions.
   - `verify`: the command that will prove it, usually a specific test path that does not
     exist yet.
   - Set `status` to `in-progress`.

   If you cannot write `acceptance`, the objective is unclear: ask before writing code.
2. **Locate.** Find the feature's row in `project-knowledge/feature-graph.md` (its code, tests
   and docs) and the module's row in `architecture-graph.md` (its layer and allowed
   dependencies). Read those files first; widen the search only when they are not enough.
3. **Check boundaries.** If the change needs a dependency that "May depend on" does not allow,
   stop. That is a design decision: propose it as a decision record and get agreement first.
4. **Plan.** Break the work into steps small enough that `./verify` can run after each one.
   For each step, note the risks: public API changes, data migrations, security, performance.
   Get human confirmation before anything irreversible, such as destructive migrations,
   deleting data or publishing.
5. **Prove the problem.** Where feasible, write the test first and watch it fail for the
   expected reason.
6. **Execute one step at a time.** After each step, run the task's `verify` command and the
   relevant stage (`./verify test`, `./verify lint`, …).
   - Better: keep the step.
   - Worse, and the fix is not obvious: revert the step (`git restore <files>`) and rethink,
     instead of stacking fixes.
7. **Update knowledge in the same change**: graph rows for moved, added or removed code and
   tests, invariants in `architecture.md`, and a decision record for structural choices.
8. **Gate.** Follow the [verification](../verification/SKILL.md) workflow. Set `status: done`
   only when both the task's `verify` command and `./verify` pass.

## Done when

- The task's `verify` command exits 0, and every `acceptance` condition holds.
- `./verify` exits 0.
- The task is `done` in `progress/tasks.json`.
- The report includes the `./verify` summary line and the remaining risks.
