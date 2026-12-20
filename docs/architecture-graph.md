# Architecture graph

agent-home's modules, their layers, and which may depend on which. `pok check knowledge`
checks this table for consistency, and `pok check repo` checks every Go import against it
(see [imports.go](../pok/internal/repocheck/imports.go)).

## Overview

```mermaid
flowchart TD
  pok[pok] --> scan & adopt & knowledge & plan & progress & harness & repocheck & diffcheck & rules & research & template
  diffcheck --> knowledge & docrules & source
  scan & knowledge --> source
  knowledge --> plan
  plan --> progress & cli
  repocheck --> knowledge & markdown & docrules
  knowledge --> docrules
  docrules --> markdown
  scan --> knowledge & progress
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
| cli | `pok/internal/cli/` | foundation | none |
| markdown | `pok/internal/markdown/` | foundation | cli |
| docrules | `pok/internal/docrules/` | foundation | cli, markdown |
| source | `pok/internal/source/` | foundation | none |
| template | `embed.go`, `templates/engineering/`, `skills/` | resources | none |
| progress | `pok/internal/progress/` | checks | cli |
| harness | `pok/internal/harness/` | checks | cli, progress |
| plan | `pok/internal/plan/` | checks | cli, progress |
| knowledge | `pok/internal/knowledge/` | checks | cli, docrules, markdown, plan, progress, source |
| scan | `pok/internal/scan/` | checks | knowledge, progress, source |
| adopt | `pok/internal/adopt/` | checks | cli |
| rules | `pok/internal/rules/` | checks | cli |
| research | `pok/internal/research/` | checks | cli |
| repocheck | `pok/internal/repocheck/` | checks | cli, docrules, knowledge, markdown |
| diffcheck | `pok/internal/diffcheck/` | checks | cli, docrules, knowledge, markdown, source |
| pok | `pok/` | command | cli, diffcheck, docrules, harness, knowledge, plan, progress, scan, adopt, research, rules, repocheck, template |
| workflows | `workflows/` | guidance | pok, template |
| policies | `policies/` | guidance | diffcheck, knowledge, plan, progress, adopt, repocheck, template |
| conventions | `skills/`, `tools/`, `docs/` | guidance | pok, template, workflows, policies |

## Notes

- `adopt` takes the template as an `fs.FS` parameter instead of importing it. That keeps it
  testable against any template and keeps the `template` module free of dependencies.
- Guidance modules "depend" on code by linking to it; `pok check repo` verifies those links.
- `embed.go` also embeds `workflows/`, so `pok adopt` can install them. Embedding is not an
  import, so the table has no edge for it.
- A new edge is a design change: update this table in the same commit as the import.
