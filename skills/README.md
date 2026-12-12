# Skills

Reusable, specialised agent capabilities: guidance for one recognisable, recurring problem.
This directory is empty on purpose. A skill is added when a real problem has recurred,
not in anticipation.

## Skill, workflow, tool or policy?

| If it is… | It belongs in | Example |
| --- | --- | --- |
| A sequence of steps that applies to most work | [`workflows/`](../workflows/) | verification before claiming done |
| Specialised know-how for one kind of problem, used on demand | `skills/` | diagnosing flaky tests; writing a database migration safely |
| A deterministic operation an agent would otherwise compose by hand | [`tools/`](../tools/README.md) (`pok`) | scanning a repository |
| A rule that holds everywhere | [`policies/`](../policies/README.md) | never weaken a check to pass |

If the guidance can be executed, prefer a tool: a skill is prose, and prose sits near the
bottom of the enforcement pyramid.

## Admission

Add a skill only when all of these hold:

- The problem has come up at least twice, in different projects or sessions.
- Agents demonstrably got it wrong, or were slow, without guidance.
- It is not project-specific. Project procedures belong in that project's `workflows/`.
- It cannot be fully turned into a tool. If part of it can, build that part as a `pok`
  command and have the skill call it.

## Layout

```text
skills/
└── flaky-test-triage/
    ├── SKILL.md          # required
    ├── scripts/          # optional: helpers the skill runs
    └── references/       # optional: detail loaded only when needed
```

`SKILL.md` uses the same format as the workflows, so agents that load skills can install
either:

```markdown
---
name: flaky-test-triage
description: Find the cause of a test that passes and fails intermittently. Use when a test fails in CI but passes locally, or fails only sometimes.
---

# Flaky test triage

## When
## Steps
## Done when
```

## Checked rules

`pok check repo` enforces these for every `SKILL.md` in `skills/` and `workflows/`:

- Frontmatter exists, with `name` and `description`.
- `name` equals the directory name, is kebab-case and at most 64 characters.
- `description` is at most 1024 characters and contains `Use when`, so agents know when to
  apply it.
- The body has `## Steps` and `## Done when` sections: procedures with exit criteria, not essays.
- All links resolve.

## Maintenance

- A skill that has not helped in recent use should be updated or deleted. Stale guidance is
  worse than none.
- When a step becomes automatable, move it into `pok` and shorten the skill.
