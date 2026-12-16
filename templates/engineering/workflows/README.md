# Project workflows

Procedures specific to this project, for agents and humans. `pok adopt` installs the shared
workflows (initialization, task execution, continuity) into `.agents/skills/`. agent-home's
[`workflows/`](https://github.com/FatPandaC8/agent-home/tree/main/workflows) holds their
source, so change them there.

Add a workflow here only for a procedure that recurs in *this* project and that an agent
would otherwise get wrong, such as a release, a schema migration or a data backfill.

## Format

One directory per workflow, with a `SKILL.md`, so agents that load skills can install it:

```text
workflows/
└── release/
    └── SKILL.md
```

```markdown
---
name: release
description: Cut a release of this project. Use when asked to release, tag or publish a version.
---

# Release

## When

Trigger conditions.

## Steps

1. Numbered, each with the exact command or the concrete output to produce.

## Done when

- Checkable conditions, ideally "`./verify` passes" plus something observable.
```

- `name` matches the directory name, in kebab-case.
- `description` says what it does *and* when to use it; agents choose workflows by it.
- Steps are commands and checks, not advice. If a step can be a script, make it one
  and call the script.
