# 0018: pok adopt update replaces only the shared template files

This record explains how an adopted project gets template changes without losing its own work.
Decision 0024 supersedes the destinations named here (`skills/` and `enforcement/`).

- **Status:** superseded by 0019
- **Date:** 2026-12-13

## Context

`pok adopt` copies the template once and never overwrites. Template changes, such as new
workflows or a fixed verify engine, did not reach adopted projects. Some template files are
shared rules. Others are starting points that the project fills in.

## Options considered

1. A command that only lists the files that differ.
2. A command that replaces every template file.
3. A command that replaces only the shared files and the verify engine, creates missing files,
   and keeps the files that the project fills in.

## Decision

`pok adopt update` replaces the shared files: `.agents/skills/`, `.agents/enforcement/`, `progress/README.md`,
`progress/plans/README.md`, the decision template and `workflows/README.md`. In `verify`, it
replaces the engine below the engine marker and keeps the stages. It creates template files
that are missing. It never overwrites `AGENTS.md`, project knowledge, tasks, the handoff or CI.
It never reads or writes a file that is not in the template. `--dry-run` shows each action.

## Reasons

The owner wants one command that brings a project to the latest version. Replacing every file
would erase the project's knowledge. The shared files hold no project facts, so replacing them
loses nothing that belongs to the project. Git shows each change and can undo it.

## Consequences

A local edit to a shared file is lost on the next update, so the docs tell projects not to edit
those files. Files removed from the template stay in the project. Changes to a project-owned
file in the template, such as a new section in `AGENTS.md`, need a manual merge.

## Enforced by

`Shared` and `Update` in [update.go](../../pok/internal/adopt/update.go), tested in
[update_test.go](../../pok/internal/adopt/update_test.go).
