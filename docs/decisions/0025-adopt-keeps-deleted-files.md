# 0025: pok adopt keeps a deleted project file deleted

This record explains which missing template files `pok adopt` and `pok adopt update` create.

- **Status:** accepted
- **Date:** 2026-12-16

## Context

Both commands created every template file that was missing. Since decision 0024, a fresh clone
needs `pok adopt` to restore the gitignored `.agents/` copies, and the template CI runs it on
each build. A project can delete a file that it owns. For example, a project on another CI
system deletes `.github/workflows/verify.yml`, as the enforcement guide says. The next run
created that file again.

## Options considered

1. Create every missing file, as before. The project must delete the same file after each run.
2. Restore only missing files under `.agents/`. Shared files outside it, such as
   `progress/plans/README.md`, then stay missing.
3. Use the lock and the ownership rule of decision 0019. A missing file that the lock lists
   stays deleted when the project owns it. A missing file that agent-home owns is restored.
4. Add a list of unwanted files to the project.

## Decision

Option 3, for both commands. agent-home owns the shared files and `verify`. The project owns
every other template file. If a project-owned file is in `progress/template.lock` but not on
disk, the command does not create it and keeps its lock entry. The report names the file and
tells how to restore it: remove its line from the lock, then run `pok adopt`. A missing file
without a lock entry is created. `--force` does not restore a deleted file.

## Reasons

The lock already shows that pok installed the file, so its absence means that someone removed
it. No new file or flag is necessary. One ownership rule for edits and deletions is easier to
remember than two. Both commands need the rule, because either one can bring the file back.

## Consequences

pok cannot tell a deliberate deletion from an accident. A project-owned file that someone lost
by mistake stays missing, but each run names it. A project cannot delete a shared file or
`verify` for good. A project without a lock gets every missing file, as before. This record
replaces the statement in 0018 that update creates every missing file.

## Enforced by

`deletedHere` in [update.go](../../pok/internal/adopt/update.go), which `install` in
[adopt.go](../../pok/internal/adopt/adopt.go) also uses, tested in
[deleted_test.go](../../pok/internal/adopt/deleted_test.go).
