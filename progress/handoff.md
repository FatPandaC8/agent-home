# Handoff

This note gives the state of agent-home at the end of the last session. The next session starts from it.

## State

- **Date:** 2026-12-16
- **`./verify`:** `verify: 6 passed, 0 failed, 0 skipped`
- **`pok tasks --run`:** `29 proofs run, 0 regressions`

## This session

- Done: `foundation-go-core`, `engineering-template`, `pok-scan-adopt`,
  `shared-workflows-policies`, `self-hosting`.
- Done: `import-pstack-skills` and `decide-arena-import`. The repository has twelve skills from
  Lauren Tan's pstack at `c6a1d764ee9eb0308ee099e17c04e566c76128b9`.
- Done: `pok-own-folder`. The CLI is in `pok/`. Only `embed.go` stays at the root.
- Done: `docs-rules`. The new `pok/internal/docrules` package checks scaffold, size, decision
  records and the ASD-STE100 score. agent-home records nine decisions in `docs/decisions/`.
- Done: `dag-plan-workflow`. The task-execution workflow now has five steps: plan, check the
  plan, execute, verify and report. The new `pok plan` commands support it. The owner chose
  YAML, so decision 0010 replaces the stdlib-only rule with declared dependencies.
- Done: `projects-carry-workflows`. `pok adopt` installs the workflows into `skills/`. The gate
  fails without `pok`, and an `in-progress` task needs a plan (decision 0012).
- Done: `tasks-yaml-todo`, `project-ci-template`, `diff-checks` and `graph-coverage`
  (decisions 0013, 0014 and 0016). Tasks are a YAML to-do list changed through
  `pok tasks`. CI runs `./verify`, the task proofs and `pok check diff`. Coverage and the architecture stage are part of `pok check knowledge`.
- Done: `ci-first-run` (CI on GitHub is green again) and `template-update-path`
  (`pok adopt update`, decision 0018).
- Done: `adopt-update-conflicts` (decision 0019). `progress/template.lock` records what pok
  installed. Update reports conflicts and exits 1, `--force` takes the template version, and
  update deletes files that the template removed.
- Done: `archive-done-work` (decision 0020). Plans have a `status` that pok keeps up to date.
  `pok tasks archive` moved the 21 done tasks and their plans to `progress/archive/`. The
  `prebuilt-pok-binaries` to-do is dropped: the owner runs pok with Go.
- Done: `grep-check-rule`. Step 1 of the task-execution workflow now says how to write a grep
  check.
- Done: `drop-adapters` (0021): the template ships no language adapters; each project writes
  its own `verify` stages.
- Done: `sign-when-judgment` (0022): plans declare `touches`; only a plan that touches a path
  in `progress/protected.yaml` needs approval, and `pok tasks done` checks the diff against
  `touches`.
- Done: `code-needs-task` (0023): `pok check diff` fails code changes without a task.
- Done: `adopt-agents-dir` (0024): `pok adopt` installs skills, workflows and the enforcement
  guide under `.agents/` (skills at `.agents/skills/`, the discovery convention) instead of a
  root-level `skills/` that no agent looks in. A managed block in the project's `.gitignore`
  lists each pok-installed directory, derived from `template.lock`; project-owned files stay at
  the root and committed. The first update of an old adoption deletes the untouched root copies.
- Done: `fix-agents-dir-followups`. The enforcement guide links have no `)]` typo, and its CI
  section names `pok adopt`. The template CI runs `pok adopt` before `./verify`, so a fresh
  clone gets the gitignored `.agents/` copies. Tests cover migrating an old adoption to
  `.agents/`. `Report` counts updated files separately from created ones. An adopt with no
  `.agents/` entries creates no `.gitignore`. The agent deleted the workspace `.kilo/`
  directory and removed its layout line.
- Done: `keep-deleted-files` (0025). `pok adopt` and `pok adopt update` no longer recreate a
  project-owned file that the lock lists and the project deleted. Both reports name the file and
  how to restore it. Files that agent-home owns still come back.
- Done: `re-bugs-skill`. The first skill written here: it recreates a bug in a safe copy of the
  real environment, proves the cause and proposes a solution. Agents can start it themselves. One
  trial on a fixture with a production-only time zone bug found the defect. It also showed gaps
  in the first draft, such as no result for a partly reproduced bug. No second trial has run.
- In progress: none. The to-do list is empty.

## Learned

- `embed.FS` drops file modes, so `pok adopt` sets the execute bit on `verify`.
- A timeout must kill the whole process group. Otherwise a child process keeps the pipe open.
- The verify engine exists twice. `pok check repo` keeps the two copies identical.
- Upstream `architect` depends only on `arena`. We did not import poteto-mode, because it
  pulls in most of pstack. arena tells the user when it falls back.
- The STE check covers sentence length, paragraph length and passive voice. It does not
  check the licensed STE dictionary.
- A broad `coverage.*` line in `.gitignore` hid `coverage.go`, so `main` broke on GitHub while
  the local gate passed. The `ci-first-run` proof now runs `./verify` in a fresh clone.
- In `remove-signed-approvals`, the node that deleted code failed twice. Its verification read
  docs that a later node owned. `node-boundaries-rule` added the two rules to the plan step.

- In `adopt-update-conflicts`, the gate used `grep -q edit`, but the skill already contained
  "editing". A plan check that greps for a marker must use a unique marker or a whole-line match.
- Twice, a plan check used grep for a word that the checked files or the plan itself already
  contained, so the check could not pass and the plan needed a new approval. The task-execution
  workflow now has a rule for this (`grep-check-rule`).
- `pok check diff` flags suppressions and skips in new test code too. Build such test data
  from split strings, and use `t.Fatal`, not `t.Skip`, when a tool is missing.
- Signed approvals (0015) were built and then removed (0017). The owner approves by running
  `pok plan approve` in their own terminal. `remove-signed-approvals` is the first task that ran
  from an approved plan.
- A root-level `skills/` is discovered by no agent. `.agents/skills/` is the cross-agent
  convention, so pok-owned installs go there and into `.gitignore` (one line per installed
  directory, never the whole `.agents/`, so a project's own skills stay committable). A fresh
  clone now needs one `pok adopt` before `.agents/` exists; CI must run it after checkout.

## Next step

Use `pok adopt` and `pok adopt update` on a real project, including one adopted under the old
root-level `skills/` layout. The unit tests cover that migration. A real project remains the
real test.

## Open questions and risks

- Only fixtures have used the template so far. A real project is the next real test.
- The passive-voice check is a heuristic. It can miss some passive sentences and flag some
  active ones.
