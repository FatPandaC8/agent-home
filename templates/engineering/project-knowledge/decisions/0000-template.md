# 0000: Decision record template

Copy this file to `NNNN-short-title.md` with the next free number. Record each decision that
changes structure, boundaries, invariants or tooling. Without a record, a future session can
undo the decision by accident. `./verify knowledge` checks every record against this scaffold.

- **Status:** proposed | accepted | rejected | superseded by NNNN
- **Date:** YYYY-MM-DD

## Context

Describe the problem that forced a decision, and the constraints.

## Options considered

List each option you examined, with one line on what it gives and what it costs.

## Decision

State the chosen option as a rule.

## Reasons

Say why this option beats the others. Give evidence: a measurement, a failure, a constraint.

## Consequences

Say what becomes easier and what becomes harder. Name what people must now maintain.

## Enforced by

Name the check, test, type or tool configuration that keeps this decision true. If no tool can
keep it true, write `review` and the reason.
