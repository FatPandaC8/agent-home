# 0003: Graph tables are the source of truth, Mermaid is illustration

This record explains the format of the Feature Graph and the Architecture Graph.

- **Status:** accepted
- **Date:** 2026-12-12

## Context

Hand-drawn graphs go stale when code moves. Nothing tells the reader that a graph is wrong.

## Options considered

- Mermaid diagrams only: easy to read, but impossible to check simply.
- A graph database: queryable, but heavy and out of scope.
- Markdown tables with backticked paths, plus a small Mermaid overview.

## Decision

Each graph is a Markdown table. `pok` checks every path, test and dependency in it. Mermaid
diagrams are for people and `pok` does not compare them with the tables.

## Reasons

A table is easy for agents and people to read and easy for a short program to check. A failed
check points at the exact row to fix.

## Consequences

Authors keep the Mermaid overview in step by hand. The table always wins when they disagree.

## Enforced by

`featuregraph.go` and `archgraph.go` in `pok check knowledge`; `imports.go` checks agent-home's
own Go imports against its table.
