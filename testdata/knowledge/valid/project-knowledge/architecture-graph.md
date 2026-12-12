# Architecture graph

## Layers

| Layer | Level |
|---|---|
| domain | 0 |
| service | 1 |

## Modules

| Module | Path | Layer | May depend on |
|---|---|---|---|
| billing | `src/billing/` | domain | none |
| audit | `src/audit.py` | domain | — |
| auth | `src/auth/` | service | billing, audit |
