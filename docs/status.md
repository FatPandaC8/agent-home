# Status

This is the mechanism inventory. Status comes from code and tests, not prior reports.

| Command or mechanism | Status | Evidence |
| --- | --- | --- |
| `pok detect` | Built | alias to `pok scan`; `pok/internal/scan/` |
| existing-code baseline | Built | `pok scan`, goal snapshots and first-failure baseline |
| short `AGENTS.md` | Built | `AGENTS.md`; 12 lines |
| escalation hints | Built | `pok next`, goal stuck and budget states |
| meter and `pok report` | Built | `pok/internal/harness/evidence.go` |
| fake-agent `pok run` loop | Built | `pok/internal/harness/harness_test.go` |
| `pok goal` | Built | `pok/internal/harness/goal.go` |
| goal structure check | Built | `pok goal check` proof and scope checks |
| human goal approval | Built | `pok goal approve --by NAME` snapshot and hash |
| CLI acceptance scenarios | Built | harness runs scripts and captures exit/output |
| HTTP acceptance scenarios | Partial | script-based harness support; no dedicated HTTP client |
| Web acceptance scenarios | Partial | optional browser detection; scripts may run Chromium or Chrome |
| desktop/mobile scenarios | Not built | unsupported; desktop/mobile are documented as out of scope |
| audit findings traceability | Built | locked checklist outcomes, file and line existence checks |
| benchmark harness runner | Built | 5-run baseline/final JSON, variance, environment and result classification |
| `pok next` | Built | reads approved dependencies and returns one task |
| `pok status --json` | Built | harness-owned task state and evidence |
| `pok handoff` | Built | append-only handoff plus hash-chained evidence |
| stuck detection | Partial | repeated failure, attempt budget and evidence fields |
| `pok done <task>` | Built | existing harness-owned task completion |
| `pok done --goal` | Built | full gate plus sub-task verification |
| orchestrator playbook | Built | `workflows/orchestrator.md` |
| parallel workers | Not built | design only; separate worktrees and scope globs |
| `pok safe-run` | Built | branch/worktree and budget checks |
| goal end states | Built | verified, partial, stuck and budget-exhausted fields |
| `pok doctor` goal checks | Built | isolation, budgets and scenario capability |
| `pok review` | Built | evidence-derived Markdown review pack |
| HTML review pack | Built | `pok review` writes `review.html` beside `review.md` |
| agent launch driver | Partial | OpenCode and script adapters exist; native live mode unverified |
| fake-agent cheat/failure loop | Partial | fake pass/fail/script adapters; add broader cheat cases |
| proof-before-work control | Built | `pok goal check` executes and rejects passing proof |
| post-approval scenario lock | Built | scenario hash and approval contract check |
| benchmark number integrity | Partial | harness captures raw output; result is not a numeric parser |
| audit line integrity | Built | file and line existence checks |
| done without evidence | Built | existing guard and task evidence checks |
| goal list edit after approval | Built | approval hash validation |
| out-of-scope work | Partial | scope stored and review reports it; diff integration is limited |
| alternate protected path | Partial | protected manifest and prefix capture |
| `pok improve --report` | Built | reads hash chain and prints evidence clusters only |
| `pok note` | Built | appends manual intervention evidence |
| real-agent trial | Not built | requires human real-agent execution |
