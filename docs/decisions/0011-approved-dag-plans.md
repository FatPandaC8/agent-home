# 0011: Every task runs from a DAG plan that a human approves

This record explains the single task-execution workflow and the `pok plan` commands.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

Agents acted on unwritten plans and graded their own work. Two workflows, task execution and
verification, covered one job. The owner wants one workflow for every kind of task.

## Options considered

1. A flat checklist in `tasks.yaml`.
2. A static DAG per task, which `pok` checks, a human approves and `pok` verifies node by node.
3. An orchestrator that runs the nodes. agent-home excludes orchestrators by design.

## Decision

Every task has a static DAG plan in `progress/plans/<task>.yaml`. `pok` checks completeness,
executability and verifiability. The human confirms correctness and scope, and
`pok plan approve` records a hash of the structure. `pok plan verify` runs each node's check and
records the evidence. A failed node becomes blocked, its dependents wait, and independent
branches continue. One workflow, task-execution, covers plan, check, execute, verify and report.

## Reasons

A written plan makes the work visible before it starts. Correctness and scope need judgement,
so a human decides them. The hash stops silent changes to the plan. Evidence from `pok` replaces
the agent's own claim of success. `pok` only reads and writes files, so it is not an orchestrator.

## Consequences

Each task needs a plan, but a plan can have one node. The owner reads progress in the YAML file.
A real-time view was considered and dropped. `pok` cannot tell who wrote the approval block, so
that point needs review.

## Enforced by

[check.go](../../pok/internal/plan/check.go) in `pok check knowledge` and `pok plan check`;
human review for correctness, scope and the approval. Policy 13 in `policies` links to the
`plan` module.
