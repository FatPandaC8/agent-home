# 0005: Skills have one source, and pok adopt installs them

This record explains where skills live and how projects get them. Decision 0024 supersedes
the destination only: projects now receive the skills under `.agents/skills/`.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

The owner wants the template to give projects agent-home's skills. A second copy inside the
template would drift from `skills/`.

## Options considered

- Copy the skills into `templates/engineering/skills/` and check that the copies match.
- Embed `skills/` into `pok` and let `pok adopt` install each skill folder.

## Decision

Skills live only in `skills/`. `pok` embeds them, and `pok adopt` installs each skill folder into
the project's `.agents/skills/`.

## Reasons

One copy needs no sync check. Projects get the skills from the same binary that gives them the
template.

## Consequences

The template's README names `skills/` but does not contain it. `embed.go` must sit at the
repository root.

## Enforced by

`pok/internal/adopt/adopt_test.go` checks that adoption installs the skills.
