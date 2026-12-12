# Feature graph

What agent-home does for its users, and the code and tests behind each feature.

## Overview

```mermaid
flowchart LR
  scan[Repository scan] --> adopt[Template adoption]
  adopt --> gate[Quality gate]
  gate --> kcheck[Knowledge check]
  kcheck --> tasks[Task proofs]
  self[Self-check] --> gate
```

## Features

| Feature | Code | Tests | Docs |
| --- | --- | --- | --- |
| Repository scan | `internal/scan/` | `internal/scan/scan_test.go`, `testdata/scan/` | `tools/README.md` |
| Template adoption | `internal/adopt/`, `embed.go`, `skills/` | `internal/adopt/adopt_test.go` | `templates/engineering/README.md` |
| Quality gate | `templates/engineering/verify`, `verify` | `verify_test.go` | `templates/engineering/enforcement/README.md` |
| Knowledge check | `internal/knowledge/` | `internal/knowledge/knowledge_test.go`, `testdata/knowledge/valid/` | `templates/engineering/enforcement/README.md` |
| Task tracking and proofs | `internal/progress/` | `internal/progress/tasks_test.go` | `templates/engineering/progress/README.md` |
| Markdown links and diagrams | `internal/markdown/` | `internal/markdown/markdown_test.go` | `docs/contribution.md` |
| Repository self-check | `internal/repocheck/` | `internal/repocheck/repocheck_test.go` | `docs/contribution.md` |
| pok command line | `cmd/pok/`, `internal/cli/` | `cmd/pok/main_test.go`, `internal/cli/output_test.go` | `tools/README.md` |
| Imported pstack skills | `skills/*/SKILL.md`, `skills/*/PROVENANCE.md` | untested: prompts for agents; metadata, license and provenance are checked by `pok check repo` (`internal/repocheck/repocheck_test.go`) | `skills/README.md` |
| Agent workflows | `workflows/` | untested: procedures for agents; structure and links are checked by `pok check repo`, effectiveness by use | `docs/contribution.md` |
| Engineering template content | `templates/engineering/` | `internal/knowledge/knowledge_test.go` | `templates/engineering/README.md` |
