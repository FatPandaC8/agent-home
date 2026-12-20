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
| Repository scan | `pok/internal/scan/` | `pok/internal/scan/scan_test.go`, `testdata/scan/` | `tools/README.md` |
| Template adoption | `pok/internal/adopt/`, `embed.go`, `skills/` | `pok/internal/adopt/adopt_test.go` | `templates/engineering/README.md` |
| Quality gate | `templates/engineering/verify`, `verify` | `pok/verify_engine_test.go` | `templates/engineering/.agents/enforcement/README.md` |
| Knowledge check | `pok/internal/knowledge/` | `pok/internal/knowledge/knowledge_test.go`, `testdata/knowledge/valid/` | `templates/engineering/.agents/enforcement/README.md` |
| Task tracking, proofs and archive | `pok/internal/progress/` | `pok/internal/progress/tasks_test.go`, `pok/internal/plan/archive_test.go` | `templates/engineering/progress/README.md` |
| Docs rules (scaffold, size, decisions, ASD-STE100) | `pok/internal/docrules/` | `pok/internal/docrules/docrules_test.go`, `pok/internal/docrules/ste_test.go` | `docs/decisions/0008-docs-rules.md` |
| Documentation style gate | `pok/internal/docrules/style.go`, `style/ste.yaml` | `pok/internal/docrules/style_test.go` | `docs/style.md` |
| Task plans (DAG, status, approval, evidence) | `pok/internal/plan/`, `workflows/task-execution/SKILL.md` | `pok/internal/plan/plan_test.go` | `templates/engineering/progress/plans/README.md` |
| Diff checks (weakened checks, structural changes) | `pok/internal/diffcheck/` | `pok/internal/diffcheck/diffcheck_test.go` | `docs/decisions/0014-diff-checks-need-decision-records.md` |
| Graph coverage and architecture stage | `pok/internal/knowledge/coverage.go`, `pok/internal/source/` | `pok/internal/knowledge/coverage_test.go`, `pok/internal/source/source_test.go` | `docs/decisions/0016-graph-coverage-and-architecture-stage.md` |
| Markdown links and diagrams | `pok/internal/markdown/` | `pok/internal/markdown/markdown_test.go` | `docs/contribution.md` |
| Repository self-check | `pok/internal/repocheck/` | `pok/internal/repocheck/repocheck_test.go` | `docs/contribution.md` |
| pok command line | `pok/`, `pok/internal/cli/` | `pok/main_test.go`, `pok/internal/cli/output_test.go` | `tools/README.md` |
| Autonomous runner and evidence | `pok/internal/harness/` | `pok/internal/harness/` tests | `docs/audit.md`, `pok/README.md` |
| Tool approval, research template and deterministic rules | `pok/internal/adopt/catalog.go`, `pok/internal/research/`, `pok/internal/rules/` | `pok/main_test.go`, package tests | `docs/audit.md`, `pok/README.md` |
| Goal contracts, scenarios and review packs | `pok/internal/harness/goal.go`, `pok/main.go` | `pok/internal/harness/harness_test.go`, `pok/main_test.go` | `docs/status.md`, `docs/trial.md`, `workflows/orchestrator.md` |
| Guard mode and harness completion | `pok/internal/harness/guard.go`, `pok/main.go` | `pok/internal/harness/harness_test.go`, `pok/main_test.go` | `INSTALL.md`, `docs/threat-model.md` |
| Imported pstack skills | `skills/*/SKILL.md`, `skills/*/PROVENANCE.md` | untested: prompts for agents; metadata, license and provenance are checked by `pok check repo` (`pok/internal/repocheck/repocheck_test.go`) | `skills/README.md` |
| Agent workflows | `workflows/` | untested: procedures for agents; structure and links are checked by `pok check repo`, effectiveness by use | `docs/contribution.md` |
| Engineering template content | `templates/engineering/` | `pok/internal/knowledge/knowledge_test.go` | `templates/engineering/README.md` |
