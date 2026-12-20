# 0026: Permanent mistake controls and research traceability

This record explains the modules and verify stage added for mistake ratchets and research adoption.

- **Status:** accepted
- **Date:** 2026-12-20

## Context

Agent mistakes need deterministic checks. The existing harness could protect files and proofs,
but it did not have a rule ratchet, tool approval, or traceability for research reports.

## Options considered

1. Keep all controls as prose in AGENTS.md and workflows.
2. Add only runner prompts for mistakes.
3. Add protected modules, a rule test format and executable research checks.

## Decision

Option 3. `pok` now owns `pok/internal/adopt/catalog.go`, `pok/internal/rules/rules.go`,
`pok/internal/rules/rules_test.go`, `pok/internal/research/research.go`, and
`pok/internal/research/research_test.go`. The architecture graph names `adopt -> cli`,
`pok -> research`, and `pok -> rules`. `templates/engineering/verify` includes a rules stage,
with its skip state allowed only when a project has no rules tool configured.

## Reasons

A rule must fire on a violating sample and pass on a bypass sample. Research checks prove
source traceability rather than truth. Existing tools win over newly installed tools.

## Consequences

The rules stage is protected and a project cannot remove it without a decision and approval.
Research adoption installs a separate template; source truth remains a human judgment.

## Enforced by

The [rules package](../../pok/internal/rules/rules.go) and
[research package](../../pok/internal/research/research.go), package tests, `pok rule`,
`pok source add`, `pok research check`, and the rules stage in
[templates/engineering/verify](../../templates/engineering/verify).
