# 0002: AGENTS.md is the only agent entry point

This record explains why agent-home and its projects have no agent-specific instruction files.

- **Status:** accepted
- **Date:** 2026-12-12

## Context

Each coding agent reads its own file, such as `CLAUDE.md` or `.cursorrules`. Copies of the same
instructions drift apart. The owner wants agent-home to work with any agent.

## Options considered

- One file per agent, kept in sync by hand.
- One file per agent, generated from a source.
- One neutral `AGENTS.md`, with agent-specific files only as short pointers.

## Decision

`AGENTS.md` is the only entry point. It has at most 60 lines. agent-home has no agent-specific
files. In projects, such files may only point to `AGENTS.md`.

## Reasons

One file cannot drift from itself. A 60-line map keeps the entry point fast to read and pushes
detail into structured knowledge. A generator would add a tool for no gain.

## Consequences

Agents that do not read `AGENTS.md` by default need a one-line pointer file or a setting.

## Enforced by

`entrypoint.go` in `pok check knowledge` and the agent-file check in `pok check repo`.
