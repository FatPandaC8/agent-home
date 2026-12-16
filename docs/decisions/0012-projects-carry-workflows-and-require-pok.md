# 0012: Projects carry the workflows, and the gate requires pok

This record explains how agent-home makes any agent in a project follow its workflows and use
`pok`. Decision 0024 supersedes the destination only: projects now receive the workflows
under `.agents/skills/`.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

An agent reads the instructions in the repository, and nothing else. Before this decision, a
project had no copy of the workflows. `AGENTS.md` did not name the task-execution workflow.
Without `pok`, the `knowledge` stage skipped, so the gate passed with no check of plans, graphs
or tasks. An agent could also work on a task without a plan.

## Options considered

1. Link to the workflows on GitHub. This needs a network and a public repository.
2. Install the workflows into each project, and make the gate fail when the rules are skipped.
3. Agent-specific hooks, such as a hook that runs `./verify` when the agent stops. These work
   for one agent only.

## Decision

`pok adopt` installs the workflows into `.agents/skills/`, next to the skills. `AGENTS.md` sends every
task to `.agents/skills/task-execution/SKILL.md`. The `knowledge` stage fails when `pok` is missing. An
`in-progress` task without a plan fails the check. A `done` task with open plan nodes fails too.

## Reasons

Agents follow what the repository tells them, so the workflow must be in the repository. A check
that fails cannot be ignored. A skipped stage can be ignored. These rules work for every agent,
because they are files and exit codes.

## Consequences

Agents and CI need `pok` on the `PATH`. Copied workflows do not update. A project gets changes by
copying them again. No rule can force an agent to read a file. The gate and the human review at
plan approval catch an agent that does not.

## Enforced by

`stage_knowledge` in the template's `verify`, `CheckDir` in
[check.go](../../pok/internal/plan/check.go), and the adopt tests in
[adopt_test.go](../../pok/internal/adopt/adopt_test.go).
