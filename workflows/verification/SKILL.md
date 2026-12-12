---
name: verification
description: Establish with external evidence whether work is actually done, and report the result honestly. Use when about to claim a task is complete, before committing, and whenever asked whether something works.
---

# Verification

The gate decides, not the agent's confidence.

## Steps

1. **Run the gate.** `./verify`. Do not substitute your own selection of commands. If something
   you need is not in `verify`, that is a gap: add a stage or a task.
2. **Read failures top down.** The first `FAIL` often causes later ones. Iterate with
   `./verify <stage>`; use `./verify -v <stage>` for full output.
3. **Fix causes, not signals.** Without explicit human approval, never:
   - delete, skip or weaken a test;
   - add a lint suppression or loosen a tool's configuration;
   - change `verify` to skip or soften a stage.

   If the human approves one of these, record it in `project-knowledge/decisions/`.
4. **Check behaviour directly** when the change is user-visible: run the real command, send the
   real request, or open the real page, and compare what you observe with the task's
   `acceptance`. Tests only prove what they test.
5. **Check for regressions.** `pok tasks --run` re-runs every task's proof; a `done` task that
   fails is a regression.
6. **Report.**
   - Paste the `./verify` summary line, e.g. `verify: 5 passed, 0 failed, 1 skipped`.
   - List every `SKIP` with its reason. Skipped means unverified, not passed.
   - For anything still failing: the stage, the key output lines, and what you tried.
   - State what you checked by hand and what you observed.
   - Never write "should work". Write what was run and what it showed.

## Done when

- `./verify` exits 0, and `pok tasks --run` reports 0 regressions.
- Or the report names exactly what fails, with evidence, and does not claim completion.
