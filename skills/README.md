# Skills

Reusable, specialised agent capabilities: guidance for one recognisable, recurring problem.
`pok adopt` installs every skill here, and every workflow from `workflows/`, into a project's
`.agents/skills/`. This README stays in
agent-home.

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

## Skills written here

| Skill | What it does |
| --- | --- |
| [re-bugs](re-bugs/SKILL.md) | Recreates a bug in a safe copy of the real environment, proves the cause, then proposes a solution |

## Imported skills

Skills taken from elsewhere keep their upstream methodology and text. agent-home changes only
what compatibility requires, and records every change.

| Skill | What it does | Upstream |
| --- | --- | --- |
| [correct](correct/SKILL.md) | Turns repeated agent mistakes into architecture, types, lints or tests, highest level first | pstack |
| [reflect](reflect/SKILL.md) | Mines the session for durable learnings and proposes edits to existing skills | pstack |
| [architect](architect/SKILL.md) | Sketches two shapes (types, signatures, modules) before code and picks one; uses arena for large designs | pstack |
| [arena](arena/SKILL.md) | Runs N parallel candidates on one task, picks a base by rubric and grafts the best of the rest | pstack |
| [how](how/SKILL.md) | Explains how a subsystem works, through one read-only exploring subagent | pstack |
| [why](why/SKILL.md) | Explains why something is the way it is, from commits and PR discussions, with citations | pstack |
| [in-your-own-words](in-your-own-words/SKILL.md) | Restates the user's goals and problem before work starts | pstack |
| [sharpen](sharpen/SKILL.md) | Rewrites a task to be deeper rather than bigger | pstack |
| [principle-laziness-protocol](principle-laziness-protocol/SKILL.md) | Smallest change, one source of truth for each decision | pstack (used by arena) |
| [principle-prove-it-works](principle-prove-it-works/SKILL.md) | Verify against the real artifact, not a proxy | pstack (used by arena) |
| [principle-redesign-from-first-principles](principle-redesign-from-first-principles/SKILL.md) | Integrate a requirement as if it had been foundational | pstack (used by arena) |
| [principle-separate-before-serializing-shared-state](principle-separate-before-serializing-shared-state/SKILL.md) | Remove sharing between concurrent actors before adding locks | pstack (used by arena) |

pstack is Lauren Tan's skill collection in [cursor/plugins](https://github.com/cursor/plugins/tree/main/pstack),
MIT-licensed. Each skill's `PROVENANCE.md` pins the upstream commit and lists every change as
upstream text next to agent-home text, plus the limitations that remain.

Dependencies outside this set:

- `architect` uses `arena`; `arena` uses the four principle skills above. All are imported.
- `arena` also reads the Subagents section of pstack's `poteto-mode` to pick reasoning levels.
  `poteto-mode` is not imported: it is pstack's whole operating mode (22 playbooks, scripts,
  about 25 more skills and a second Cursor plugin). Without it, arena keeps each runner's
  default level and says so.
- `arena`'s model routing comes from a Cursor rule file written by pstack's `setup-pstack`. Other
  agents pick runners from the model families they can run, as `arena`'s compatibility changes say.
- `how` and `why` refer to each other, and both are imported.

To import a skill:

1. Copy upstream `SKILL.md` and its supporting files unchanged.
2. Copy the upstream license verbatim to `LICENSE` in the skill directory.
3. Make only compatibility changes: agent-specific tool calls, paths and trigger wording.
   Keep the agent-specific form as an example next to the neutral one.
4. Write `PROVENANCE.md` with `Author`, `Upstream`, `Path`, `Revision` (full commit SHA),
   `License` and `Modified` fields, each change as upstream text next to agent-home text,
   and the remaining limitations.

## Checked rules

`pok check repo` enforces these for every `SKILL.md` in `skills/` and `workflows/`:

- Frontmatter exists, with `name` and `description`.
- `name` equals the directory name, is kebab-case and at most 64 characters.
- `description` is at most 1024 characters and contains `Use when`, so agents know when to
  apply it.
- The body has `## Steps` and `## Done when` sections: procedures with exit criteria, not essays.
  Imported skills (those with a `PROVENANCE.md`) are exempt, so their upstream text stays intact.
- An imported skill has a non-empty `LICENSE` and a `PROVENANCE.md` with every required field,
  pinned to a full commit SHA.
- All links resolve.

## Maintenance

- A skill that has not helped in recent use should be updated or deleted. Stale guidance is
  worse than none.
- When a step becomes automatable, move it into `pok` and shorten the skill.
