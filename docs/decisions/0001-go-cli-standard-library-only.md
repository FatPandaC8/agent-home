# 0001: pok is a Go CLI that uses only the standard library

This record explains the language and dependency rule for agent-home's tooling.

- **Status:** superseded by 0010
- **Date:** 2026-12-12

## Context

Agents need deterministic tools for scan, adopt and check. Projects must install the tools
easily. The owner maintains the code and prefers Go.

## Options considered

- Python scripts: no build step, but each project needs a matching Python and its packages.
- Shell scripts: no install, but hard to test and to parse Markdown with.
- Go with third-party modules: rich libraries, but a supply chain to audit.
- Go with the standard library only: one static binary and no dependencies.

## Decision

`pok` is one Go binary. Its `go.mod` requires no third-party module.

## Reasons

A static binary installs with one command and behaves the same in CI and locally. The standard
library covers Markdown reading, JSON, file walks and process control. The owner can maintain Go.

## Consequences

`pok` has a small, hand-written Markdown reader. Projects need Go to install `pok` until prebuilt
binaries exist.

## Enforced by

`CheckStdlibOnly` in `pok check repo` fails when `go.mod` requires a module.
