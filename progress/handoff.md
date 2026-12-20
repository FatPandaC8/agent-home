# Handoff

This handoff records the current harness state for a new session.

## State

- **Date:** 2026-12-20
- **`./verify`:** `verify: 6 passed, 0 failed, 0 skipped`
- **Worktree:** harness audit, gate, runner and docs are committed

## This session

- Added a harness audit and lean entry points.
- Added `--fast`, mutation-style gate tests and capped actionable output.
- Added protected manifests, append-only evidence and a fixed task contract.
- Added `pok run` with an OpenCode adapter, retries, budgets, final gate and escalation.
- Added the knowledge provenance design.

## Learned

- OpenCode in this environment was another executable, so native live stream validation was not possible.
- The harness uses native OpenCode permissions when it creates `.opencode/opencode.jsonc`.
- Existing OpenCode config is not overwritten.
- The runner state and evidence live in the user cache outside the project.

## Next step

Run `pok run` against a real project with an installed OpenCode agent binary.
Verify native permissions and JSON events in that environment.

## Open questions and risks

- OpenCode JSON event fields may differ by installed version.
- Claude Code and Freehand adapters remain unimplemented.
- The cost meter depends on provider and adapter fields.
