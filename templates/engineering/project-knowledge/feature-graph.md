# Feature graph

Maps each user-visible feature to the code that implements it, the tests that prove it and
the documents that explain it. Use it to answer "what do I touch, and what proves it still
works?" before changing a feature.

## Overview

A picture for humans: features and the features they build on. Keep it small; the table
below is the source of truth and the only part that is checked.

<!-- fill: replace the example nodes with your top-level features. -->

```mermaid
flowchart LR
  signup[Sign-up] --> auth[Authentication]
  checkout[Checkout] --> auth
```

## Features

<!-- fill: one row per user-visible feature, then delete this marker. -->

| Feature | Code | Tests | Docs |
| --- | --- | --- | --- |

## Rules

`./verify knowledge` enforces these:

- Every path in a cell is a `` `backticked` `` path relative to the project root, and must exist.
  Globs such as `` `src/billing/*.py` `` must match at least one file.
- **Code** lists at least one path.
- **Tests** lists at least one path, or says `untested: <reason>`. The reason is reviewed by
  humans, so make it specific.
- **Docs** is optional.
- Feature names are unique.

## When to update

- You add, remove, rename or move a feature's code or tests: update its row in the same change.
- `./verify knowledge` reports a missing path: the graph is wrong; fix the row, not the check.
