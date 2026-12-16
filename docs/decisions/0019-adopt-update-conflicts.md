# 0019: pok adopt update reports conflicts and deletes removed files

This record explains how `pok adopt update` tells a local edit from an old template version.
Decision 0024 supersedes the destinations only: shared installs now live under `.agents/`.
Decision 0025 adds the rule for files that the project deleted.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

Decision 0018 replaced shared files without a check, so a local edit to a shared file was lost.
Files removed from the template stayed in the project. Update could not tell whether a project
had edited a file, or whether the template had changed it. The owner wants a report of each
conflict, and wants removed template files deleted.

## Options considered

1. Compare each file with the latest template only, as 0018 does.
2. Keep a copy of the installed template in the project, and do a three-way merge.
3. Keep a lock file with the hash of each file that pok installed.

## Decision

`pok adopt` and `pok adopt update` write `progress/template.lock`, a YAML map from each
installed path to the sha256 of its content. For `verify`, the hash covers only the engine.
Update compares the project file, the lock and the latest template:

- If nobody changed a file since pok installed it, update writes the template version.
- If the project changed a shared file or the `verify` engine, update reports a conflict. It
  keeps the file, keeps the old hash so that the conflict stays, and exits 1. `--force` writes
  the template version.
- Update never writes over a project-owned file that the project changed. When the template
  changed too, update reports `merge by hand` once.
- If a path is in the lock but not in the template, update deletes it. If the project changed
  it, update reports a conflict, and `--force` deletes it.
- If a shared file has no lock entry and differs from the template, update reports a conflict.
  Update keeps a project-owned file that has no lock entry.

## Reasons

A hash is small and shows whether the project or the template changed a file. A three-way merge
would need a copy of every old template file in each project. Hashes need only one line for each
file. A conflict stops CI and scripts, so an edit is not lost without notice. Only files that
pok installed can be deleted, so project files stay safe.

## Consequences

Projects commit one more file. A project adopted before this change has no lock, so its first
update reports each edited shared file as a conflict. `merge by hand` is reported once. After
that, the owner compares the file with agent-home without a reminder.

## Enforced by

`Update`, `removeStale` and `ReadLock` in [update.go](../../pok/internal/adopt/update.go) and
[lock.go](../../pok/internal/adopt/lock.go), tested in
[update_test.go](../../pok/internal/adopt/update_test.go).
