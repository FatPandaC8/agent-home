# 0024: pok adopt installs pok-owned files under .agents/, gitignored

This record explains where `pok adopt` puts the files agent-home owns, and why a project does
not commit them.

- **Status:** accepted
- **Date:** 2026-12-15

## Context

`pok adopt` copied everything to the project root: the skills and workflows into a root-level
`skills/`, and the enforcement guide into `enforcement/`. Nothing wrote a `.gitignore`. A root
`skills/` directory is discovered by no agent: the cross-agent convention is `.agents/skills/`
(for example in the Agent Skills documentation), and the user's own skills live in
`~/.agents/skills/`. Every adoption therefore committed about forty vendored files that pok
owns and later replaces, and the installed skills were invisible to skill discovery.

## Options considered

1. Keep copying to the root, and commit the copies. Fresh clones work with no further step, but
   vendored files fill every commit and no agent discovers a root `skills/`.
2. Install under `.agents/` and ignore the whole directory. One `.gitignore` line, but a project
   can then never commit a skill of its own placed under `.agents/skills/`.
3. Install under `.agents/` and ignore exactly the directories pok installed, through one
   managed `.gitignore` block that pok rewrites. A project's own skills under `.agents/skills/`
   are not in the block and stay committable.

## Decision

Option 3. `pok adopt` and `pok adopt update` install the skills and workflows into
`.agents/skills/` and the enforcement guide into `.agents/enforcement/`. They maintain a marked
block in the project's `.gitignore` with one line per pok-installed directory
(`/.agents/skills/<name>/` and `/.agents/enforcement/`), derived from `progress/template.lock`.
Project-owned files stay at the root and committed: `AGENTS.md`, `verify`, `.github/`,
`project-knowledge/` and `progress/` hold project facts, and CI runs `./verify` from a fresh
clone. This record supersedes the destination parts of 0005, 0012, 0018 and 0019; their
mechanisms (one source, workflows installed as skills, lock-based update) are unchanged.

## Reasons

`.agents/skills/` is where agents look, so installed skills load without instructions to find
them. Ignoring only pok-installed directories keeps `git status` clean without giving up
project skills under `.agents/skills/`. Regenerating from the embedded binary needs no network
and no second source: the binary that runs `pok adopt update` already carries the files.

## Consequences

A fresh clone runs `pok adopt` once before the `.agents/` links resolve and `./verify` can
pass; CI must do the same after checkout. The first update of a project adopted under the old
layout deletes its untouched root-level `skills/` and `enforcement/` copies (an edited one is a
conflict, as before) and creates the `.agents/` copies. Editing a file inside the managed
`.gitignore` block is lost on the next adopt or update; lines outside the markers are never
touched. In `templates/engineering/verify` and `verify`, only the enforcement path inside the
stage messages changed; no stage was added, removed, or newly skipped.

## Enforced by

`SkillsDir` and `syncGitignore` in [adopt.go](../../pok/internal/adopt/adopt.go) and
[gitignore.go](../../pok/internal/adopt/gitignore.go), tested in
[gitignore_test.go](../../pok/internal/adopt/gitignore_test.go),
[adopt_test.go](../../pok/internal/adopt/adopt_test.go) and
[update_test.go](../../pok/internal/adopt/update_test.go). `pok check repo` checks that the
documents name the new destinations.
