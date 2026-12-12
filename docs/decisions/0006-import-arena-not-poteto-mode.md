# 0006: Import arena and its principle skills, not poteto-mode

This record explains how far the pstack import goes.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

`architect` uses `arena`. `arena` names four principle skills and the Subagents section of
`poteto-mode`. `poteto-mode` is pstack's whole operating mode.

## Options considered

- Import `arena` only and leave its references broken.
- Import `arena`, the four principle skills and `poteto-mode`.
- Import `arena` and the four principle skills, and let `arena` say so when `poteto-mode` is absent.

## Decision

agent-home imports `arena` and the four principle skills. It does not import `poteto-mode`.

## Reasons

`poteto-mode` has 22 playbooks, scripts, about 25 more skills and a second Cursor plugin. `arena`
uses one section of it, to pick reasoning levels. A visible fallback keeps `arena` honest at a
small fraction of the scope.

## Consequences

Without `poteto-mode`, `arena` keeps each runner's default reasoning level and says so.

## Enforced by

Each skill's `PROVENANCE.md` records the change; `pok check repo` requires the provenance and
license of every imported skill.
