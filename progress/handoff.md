# Handoff

## State

- **Date:** 2026-12-13
- **`./verify`:** `verify: 6 passed, 0 failed, 0 skipped`
- **`pok tasks --run`:** `5 proofs run, 0 regressions`

## This session

- Done: `foundation-go-core`, `engineering-template`, `pok-scan-adopt`,
  `shared-workflows-policies`, `self-hosting`. agent-home went from an empty repository to a
  self-hosting foundation.
- In progress: none.

## Learned

- `embed.FS` drops file modes, so `pok adopt` restores the execute bit on `verify` explicitly.
- `sh -c` timeouts must kill the whole process group, or a child such as `sleep` keeps the
  output pipe open (see `pok/internal/progress/proc_unix.go`).
- The verify engine exists twice (template and root). `pok check repo` keeps the two identical.

## Later session: pstack skills (2026-12-13)

- Done: `import-pstack-skills`. Seven skills from Lauren Tan's pstack at
  `c6a1d764ee9eb0308ee099e17c04e566c76128b9`; `pok adopt` now installs `skills/` into projects.
- Upstream `architect` (rewritten in `2f87c854`) depends only on `arena`, not on `how`.
- Done: `decide-arena-import`. arena and four principle skills imported; poteto-mode is not
  (it would pull in most of pstack), and arena says so when it falls back.

## Next step

Push to GitHub and confirm the `verify` workflow passes (`ci-first-run`).

## Open questions and risks

- The template has been exercised on fixtures only. Adopting it in a real project is the next
  real test of the initialization workflow.
- `pok adopt` never updates files a project already has. A template-update path
  (`template-update-path`) needs a design decision first.
