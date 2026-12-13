---
name: continuity
description: Leave work resumable by a session with no memory of this one, and resume from evidence. Use when ending a session, when the context window is getting full, before handing work to another agent or person, and when starting a session that continues earlier work.
---

# Continuity

The next session will not remember this one. Everything it needs must be in the repository,
and every claim must be re-checkable by a command.

## Steps

### Ending a session

1. **Tasks.** Update `progress/tasks.yaml` through `pok tasks`, truthfully:
   - `pok tasks done <id>` for finished work. It refuses when the proof fails.
   - `pok tasks archive` moves the `done` tasks and their completed plans to
     `progress/archive/`, so the active list holds only open work.
   - Work discovered along the way: `pok tasks add <id> "<goal>"`.
   - Anything waiting on someone else: `pok tasks block <id> "<what it waits on>"`.
   - Each `in-progress` task keeps its plan in `progress/plans/`. Leave the node statuses as
     they are, so the next session sees where the work stopped.
2. **Handoff.** Overwrite `progress/handoff.md`, following its headings. Paste the summary lines
   of `./verify` and `pok tasks --run`. Write one concrete next step.
3. **Decisions.** Record any choice a future session might undo by accident in
   `project-knowledge/decisions/NNNN-title.md`, including how it is enforced.
4. **Knowledge.** `./verify knowledge` passes.
5. **Commit**, if the project's workflow allows it, mentioning the task ids, so `git log` becomes
   part of the record.

### Resuming a session

1. Read `AGENTS.md`, then `progress/handoff.md`.
2. Run `pok tasks` to see what is in progress and what is blocked. For an `in-progress` task,
   run `pok plan next progress/plans/<task>.yaml` to see its next nodes.
3. Establish the actual state with `./verify`, `pok tasks --run`, `git status` and
   `git log --oneline -10`. If this contradicts the handoff, trust the commands and note the
   discrepancy.
4. Continue from the handoff's next step using the [task-execution](../task-execution/SKILL.md)
   workflow.

## Done when

- A reader with only the repository can answer: what is done (with proof), what is in progress,
  what is next, and why the key decisions were made.
- `./verify knowledge` passes.
