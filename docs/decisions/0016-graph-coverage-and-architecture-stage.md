# 0016: Every source file belongs to a module, and declared boundaries are enforced

This record explains two checks that keep the architecture graph complete and enforced.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

A graph row points at paths that exist, but new code could sit outside every module. A project
could also declare modules and leave its `architecture` stage at `skip`, so nothing checked the
boundaries.

## Options considered

1. Leave both to review.
2. Check coverage and the stage in `pok check knowledge`, so `./verify` enforces them.
3. Generate import rules for each language from the graph. This needs one generator per tool.

## Decision

Every non-test source file must be under a module's Path: a file, a directory or a glob.
Uncovered files are reported per directory. When the graph has two or more modules, the
`architecture` stage in `verify` must not skip. A new `source` module holds the extension list,
the skipped directories and the test-file patterns. `scan`, `knowledge` and `diffcheck` import
`source`.

## Reasons

A graph that misses code gives wrong answers to "may this depend on that?". A declared boundary
that no tool checks is only a claim. Both checks are mechanical and work for every language. One
`source` module keeps one definition of a test file for all checks.

## Consequences

Test files and directories, `testdata/`, dependencies and hidden directories need no module. A
project with one module may still skip the stage. The check cannot see whether the configured
tool matches the graph; review covers that.

## Enforced by

[coverage.go](../../pok/internal/knowledge/coverage.go) in `pok check knowledge`.
