# Handoff

This handoff records the current harness state for a new session.

## State

- **Date:** 2026-12-20
- **Full gate:** `./verify` — 7 passed, 0 failed, 0 skipped
- **Task proofs:** `pok tasks --run` — 29 proofs run, 0 regressions
- **Diff check:** `pok check diff --base main .` — diff: ok
- **Worktree:** rebuilt controls are staged and verified

## This session

- Strengthened the harness-owned completion path and evidence matching.
- Added human tool approval, vetted catalog, deterministic rule samples and the garden report.
- Added a research adoption template, source snapshots and a traceability gate.
- Added plan acceptance coverage and approval snapshots.
- Added mutation and bypass coverage for gate and rule behavior.

## Learned

The fast changed-area test must use `if` branching under `set -e`; a false `&&` branch can turn a passing test command into stage failure.

## Next step

Commit the staged rebuild, then run `./verify` and `pok tasks --run` from the committed state.

## Open questions and risks

- Native OpenCode, Claude Code and desktop harness hooks remain harness-specific and can only be verified in those environments.
- Research traceability proves saved text and citations, not factual truth.
