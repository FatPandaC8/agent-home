# 0010: Plans are YAML, and every Go module is declared

This record explains why `pok` now uses one module outside the standard library. It replaces
[0001](0001-go-cli-standard-library-only.md).

- **Status:** accepted
- **Date:** 2026-12-13

## Context

Task plans are DAGs that humans read and approve. The Go standard library reads JSON but not
YAML. Record 0001 allowed the standard library only.

## Options considered

1. JSON plans. They need no new module, but people read them less easily.
2. A small YAML parser in `pok`. YAML has many edge cases, so it would read some files wrongly.
3. A maintained YAML module, with a rule that every module is declared.

## Decision

Plans are YAML. `pok` uses `go.yaml.in/yaml/v3`, which the YAML organization maintains. Every
module in `go.mod` must have a row under "External dependencies" in `docs/architecture.md`.

## Reasons

The owner reads and approves plans, so readability comes first. A maintained parser reads YAML
correctly. The declaration rule keeps the supply chain small and visible, which was the reason
for 0001.

## Consequences

`pok` still builds into one binary, and projects still need no Go modules at run time. A new
module needs a decision record and a table row. `pok` rewrites plan files, so YAML comments are
lost.

## Enforced by

`CheckDependencies` in [repocheck.go](../../pok/internal/repocheck/repocheck.go), run by
`pok check repo`.
