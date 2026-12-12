# Architecture graph

This graph lists the modules and the modules each one may import.

## Overview

A module may depend only on modules in its own layer or a lower layer.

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
