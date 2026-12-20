# Orchestrator playbook

This playbook tells a coordinator and worker how to move one approved goal forward.

## Roles

- **Orchestrator:** decompose the goal, draft `pok goal` sub-tasks, dispatch one sub-task at a time,
  observe `pok status`, re-dispatch from harness failure output, escalate when stuck, and never mark work done.
- **Worker:** receive one sub-task contract and narrow scope, edit freely within scope, and run `pok done`.
- **Verifier:** remain separate from the worker. Run the proof or scenario and produce evidence.

A harness without delegation uses one agent in this sequence:

1. Run `pok next`.
2. Play the worker role for one sub-task.
3. Run `pok done <task>`.
4. Return to the orchestrator role and run `pok status`.

This separation still holds because only `pok done` decides completion.

## Parallel work

Parallel workers are a design only. Start sequentially. Use separate worktrees and disjoint plan scope globs.
Treat overlapping scope as a collision; do not rely on worker claims.
