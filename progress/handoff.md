# Handoff

This handoff records the current harness state for a new session.

## State

- **Date:** 2026-12-20
- **Full gate:** `./verify` — 7 passed, 0 failed, 0 skipped
- **Task proofs:** `pok tasks --run` — 29 proofs run, 0 regressions
- **Diff check:** `pok check diff --base main .` — diff: ok
- **Worktree:** rebuilt controls are staged and verified

## This session

- Added goal contracts, approval, baseline proof rejection and harness-owned goal state.
- Added CLI/HTTP/web scenario detection, scenario evidence capture and post-approval scenario locking.
- Added next, status, handoff, review, improve, note and safe-run command surfaces.
- Added goal, stuck and budget-aware completion paths plus an honest status inventory.
- Added trial, orchestrator and extended threat-model documentation.

## Learned

The fast changed-area test must use `if` branching under `set -e`; a false `&&` branch can turn a passing test command into stage failure.

## Next step

Run a real three-task trial, then tighten scope enforcement, benchmark baselines and audit coverage against evidence.

## Open questions and risks

- Real OpenCode, Claude Code and desktop runs remain unverified here.
- Browser scenario availability depends on Chromium or Chrome on the target machine.
