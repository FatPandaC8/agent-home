# 0027: Style and verification follow-ups

This decision records the style and goal-verification layers for maintainers and future agents.

- **Status:** accepted
- **Date:** 2026-12-20

## Context

The goal harness needs benchmark baselines, audit checklists, scope snapshots and HTML review
output. The repository also needs plain-language style checks.

## Options considered

Keep these mechanisms in separate packages, or keep all goal evidence in the harness.

## Decision

Use `docrules` for style checks under `pok`. Keep style configuration under `style/`.
Use `pok/internal/harness/goal.go` for benchmark baselines, audit checklists, scope snapshots
and HTML review output.

## Reasons

- The mechanisms are local and deterministic.
- The standard library is sufficient.
- The repository can verify layout and dependencies directly.

## Consequences

- `pok` depends on `docrules`.
- Fresh projects may omit style configuration and still update a protection baseline.
- Goal evidence remains in the existing harness evidence area.

## Enforced by

- `pok check repo`
- `pok style check`
- `pok/internal/harness/harness_test.go`
