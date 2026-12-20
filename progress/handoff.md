# Handoff

This handoff records the current harness state for a new session.

## State

- **Date:** 2026-12-20
- **Full gate:** `./verify` — 8 passed, 0 failed, 0 skipped
- **Task proofs:** `pok tasks --run` — 29 proofs run, 0 regressions
- **Diff check:** `pok check diff --base main .` — diff: ok
- **Worktree:** rebuilt controls are staged and verified

## This session

- Added goal contracts, approval, baseline proof rejection and harness-owned goal state.
- Added CLI/HTTP/web scenario detection, scenario evidence capture and post-approval scenario locking.
- Added next, status, handoff, review, improve, note and safe-run command surfaces.
- Added goal, stuck and budget-aware completion paths plus an honest status inventory.
- Added trial, orchestrator and extended threat-model documentation.
- Applied benchmark baseline modes, audit coverage outcomes, tiered scope and HTML review packs.
- Added the documentation style gate, protected configuration and baseline, warnings and mutation tests.
- Added `pok style check` and the changed-document verify stage.
- Reworked `AGENTS.md`, `INSTALL.md`, key playbooks and style documentation.

## Learned

The fast changed-area test must use `if` branching under `set -e`; a false `&&` branch can turn a passing test command into stage failure.

## Next step

Promote selected style rules to FAIL after a human review.
Keep the protected baseline and test the full style gate in adopted projects.

## Open questions and risks

- Real OpenCode, Claude Code and desktop runs remain unverified here.
- Browser scenario availability depends on Chromium or Chrome on the target machine.
