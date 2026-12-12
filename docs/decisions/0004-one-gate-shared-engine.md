# 0004: One verify gate with a shared engine

This record explains why every project has one `verify` script with fixed stages.

- **Status:** accepted
- **Date:** 2026-12-12

## Context

Agents guess which checks to run, skip some and then claim the work is done.

## Options considered

- Document the commands in prose.
- Use a task runner such as make or just.
- Ship one POSIX shell script with ordered stages and a shared engine.

## Decision

Every project has `./verify` with the stages format, lint, types, test, architecture and
knowledge. The part below the engine marker is identical in every copy.

## Reasons

A single command gives an exit code that decides "done". POSIX shell runs everywhere without
an install. A shared engine gives the same output format in every project.

## Consequences

Projects fill the stage functions themselves. Engine changes start in the template.

## Enforced by

`CheckVerifyEngine` in `pok check repo` and `pok/verify_engine_test.go`.
