# Architecture graph

agent-home's modules, their layers, and which may depend on which. `pok check knowledge`
checks this table for consistency, and `pok check repo` checks every Go import against it
(see [imports.go](../internal/repocheck/imports.go)).

## Overview

```mermaid
flowchart TD
  pok[cmd/pok] --> scan & adopt & knowledge & progress & repocheck & template
  repocheck --> knowledge & markdown
  scan --> knowledge
  knowledge --> markdown & progress
  markdown --> cli
  progress --> cli
  knowledge --> cli
  repocheck --> cli
  guidance[workflows · policies · docs] -.-> pok
  guidance -.-> template
```

## Layers

| Layer | Level |
| --- | --- |
| foundation | 0 |
| resources | 0 |
| checks | 1 |
| command | 2 |
| guidance | 3 |

## Modules

| Module | Path | Layer | May depend on |
| --- | --- | --- | --- |
| cli | `internal/cli/` | foundation | none |
| markdown | `internal/markdown/` | foundation | cli |
| template | `embed.go`, `templates/engineering/`, `skills/` | resources | none |
| progress | `internal/progress/` | checks | cli |
| knowledge | `internal/knowledge/` | checks | cli, markdown, progress |
| scan | `internal/scan/` | checks | knowledge |
| adopt | `internal/adopt/` | checks | none |
| repocheck | `internal/repocheck/` | checks | cli, knowledge, markdown |
| pok | `cmd/pok/` | command | cli, knowledge, progress, scan, adopt, repocheck, template |
| workflows | `workflows/` | guidance | pok, template |
| policies | `policies/` | guidance | knowledge, progress, adopt, repocheck, template |
| conventions | `skills/`, `tools/`, `docs/` | guidance | pok, template, workflows, policies |

## Notes

- `adopt` takes the template as an `fs.FS` parameter instead of importing it. That keeps it
  testable against any template and keeps the `template` module free of dependencies.
- Guidance modules "depend" on code by linking to it; `pok check repo` verifies those links.
- A new edge is a design change: update this table in the same commit as the import.
