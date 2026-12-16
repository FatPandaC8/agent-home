# Architecture

This document gives the shape of the system and the properties that must always hold.
[architecture-graph.md](architecture-graph.md) holds the module structure, and
`./verify knowledge` checks it.

## Context

<!-- fill: replace the diagram with the real system: users, this system, external services. -->

```mermaid
flowchart LR
  user([User]) --> app[This system]
  app --> db[(Datastore)]
  app --> ext[External service]
```

## Layers

<!-- fill: each layer, what belongs in it, and what it must not know about. Keep names identical to the Layer | Level table in architecture-graph.md. -->

## Invariants

Properties that must hold everywhere. Each one names the mechanism that enforces it; see
[enforcement/README.md](../.agents/enforcement/README.md#the-pyramid) for how to choose one.

| Invariant | Why | Enforced by |
| --- | --- | --- |
| <!-- fill: e.g. "Money is never a float" --> | <!-- fill --> | <!-- fill: type, lint rule, test path, or "review" --> |

## Data flow

<!-- fill: the main request or data path from entry to storage and back, in numbered steps. -->

## External dependencies

| Dependency | Used for | Failure behaviour |
| --- | --- | --- |
| <!-- fill --> | | |

## Keeping this accurate

- Changing a layer, boundary or invariant is a decision: record it in [decisions/](decisions/).
- When an invariant moves from "review" to a real check, update its row.
- If the code contradicts this document, fix the document, or fix the code and say why.
