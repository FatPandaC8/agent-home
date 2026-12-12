# Feature graph

This graph maps each feature to its code, tests and docs.

## Overview

```mermaid
flowchart LR
  export[Invoice export] --> login[Login]
```

## Features

| Feature | Code | Tests | Docs |
|---|---|---|---|
| Login | `src/auth/login.py` | `tests/test_login.py` | — |
| Invoice export | `src/billing/` | `tests/test_*.py` | [graph](architecture-graph.md) |
| Audit log | `src/audit.py` | untested: verified by the ops dashboard alert | |
