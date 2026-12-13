# 0023: A change to source code needs a task

This record explains why `pok check diff` fails a code change that comes without a task.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

`AGENTS.md` tells agents to do every task through the task-execution workflow. Only that text
held the rule. An agent could change code, pass `./verify` and commit without a task or a plan,
and CI stayed green.

## Options considered

1. Keep the rule in `AGENTS.md` only.
2. Require a task id in each commit message.
3. Fail a diff that changes source code but changes nothing in `progress/`.

## Decision

`pok check diff` reports "source code changed without a task" when the diff changes a source
file and no file under the progress directory. A source file is a file whose language `pok`
knows, outside the directories that `pok` skips, such as `testdata/`. A decision record does not
cover this finding. `--progress-dir` names the progress directory.

## Reasons

Every task changes `progress/tasks.yaml` when it starts and when it finishes, so a real task
always leaves a change there. The check needs no new format. A commit message is easy to write
without doing the work, and pok does not read it. CI already runs `pok check diff`, so the rule
reaches every project without a new step.

## Consequences

A commit that only fixes a typo in code still needs a task. The check looks at the whole diff
of a push or a pull request, so one change in `progress/` covers several commits. It does not
prove that the task matches the code. The plan scope check in decision 0022 does that.

## Enforced by

`CheckTask` in [diffcheck.go](../../pok/internal/diffcheck/diffcheck.go), tested in
[diffcheck_test.go](../../pok/internal/diffcheck/diffcheck_test.go) and
[main_test.go](../../pok/main_test.go).
