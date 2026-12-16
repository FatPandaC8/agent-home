# Architecture graph

Modules, the layer each belongs to, and which modules each may depend on. This is the spec
that the `architecture` stage of `./verify` enforces with a language-specific tool
(see [enforcement/README.md](../.agents/enforcement/README.md#architecture)).

## Overview

<!-- fill: replace the example with your modules; arrows point from a module to what it depends on. -->

```mermaid
flowchart TD
  api[api] --> service[service]
  service --> domain[domain]
  infra[infra] --> domain
```

## Layers

Level 0 is the most foundational. A module may depend only on modules in its own layer or
a lower one.

<!-- fill: your layers, then delete this marker. Remove the table if the project has no layering. -->

| Layer | Level |
| --- | --- |

## Modules

<!-- fill: one row per module or top-level component, then delete this marker. -->

| Module | Path | Layer | May depend on |
| --- | --- | --- | --- |

## Rules

`./verify knowledge` enforces these:

- Every **Path** is a `` `backticked` `` path that exists.
- **Layer** names a row of the Layers table, if that table has rows.
- **May depend on** is a comma-separated list of module names, or `none`. Every name must be
  declared in this table.
- There are no dependency cycles.
- No module depends on a module in a higher layer.

Whether the *code* obeys this table is checked by the `architecture` stage, not by `pok`.
The table states the intent and the stage enforces it; keep both in sync.

## When to update

- You add, split, merge or move a module: update its row.
- You need a new dependency edge: add it here first. If it breaks a layer rule, that is a
  design decision; record it in [decisions/](decisions/).
