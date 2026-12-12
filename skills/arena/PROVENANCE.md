# Provenance: arena

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/arena/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `dd24b6707267cd89c6621c4efc6fa91a1d0666ec`)
- **Upstream blob:** `e908a7c6221cdb06d381b4621e265745955d4b2d`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 6 changes for compatibility

## Changes

### Change 1

agent-home requires descriptions to say when to use a skill (`Use when`), so agents without slash commands can match it.

Upstream:

```text
Use for /arena, 'arena this',
```

agent-home:

```text
Use when invoked as /arena, or for 'arena this',
```

### Change 2

poteto-mode is not imported: it is pstack's whole operating mode (22 playbooks, scripts, about 25 further skills and a second Cursor plugin), and arena uses only its Subagents section. `pstack-models.mdc` and the default slugs are Cursor-specific. The Cursor behaviour is kept verbatim; the added sentences cover agents without it and make each loss visible.

Upstream:

```text
Pick each subagent's reasoning level per the Subagents section of the **poteto-mode** skill.
```

agent-home:

```text
Pick each subagent's reasoning level per the Subagents section of the **poteto-mode** skill when it is installed, otherwise keep each runner's default level and say so. Outside Cursor, where `pstack-models.mdc` does not exist, pick runners from at least two model families your agent can run and say which you used. If your agent cannot choose a model per subagent, run the parent model N times and say that vendor diversity was lost.
```

### Change 3

`run_in_background` is a Cursor and Claude Code Task parameter. The requirement (parallel, independent runners) is kept.

Upstream:

```text
Spawn all N subagents in one message with `run_in_background: true`,
```

agent-home:

```text
Spawn all N subagents in one message with `run_in_background: true` (or your agent's way of running subagents in parallel),
```

### Change 4

Arena's method needs independent runners. Without subagents it cannot be faithfully emulated, so the skill says so instead of pretending.

Upstream:

```text
If a candidate produces no output, proceed with N-1 and note the dropout.
```

agent-home:

```text
If a candidate produces no output, proceed with N-1 and note the dropout. If your agent cannot spawn subagents, arena cannot run: say so and produce a single design instead.
```

### Change 5

The cross-judge pool lives in a Cursor rule file. The vendor-separation rule is kept for other agents.

Upstream:

```text
If the Task tool rejects a slug, use the nearest valid slug of the same family, then the next such entry, or skip the judge, and say so.
```

agent-home:

```text
If the Task tool rejects a slug, use the nearest valid slug of the same family, then the next such entry, or skip the judge, and say so. Outside Cursor, pick a judge model from another vendor if your agent can select one, otherwise skip the judge and say so.
```

### Change 6

Added a `license` frontmatter field so the license travels with the file.

Upstream:

```text
(no license field)
```

agent-home:

```text
license: MIT (Copyright (c) 2026 Lauren Tan; see LICENSE)
```

## Limitations

- Needs subagents. Model diversity and the cross-judge need an agent that can pick a model per subagent; otherwise the skill runs one model N times, or skips the judge, and says so.
- Reasoning levels come from **poteto-mode**, which is not imported (see Change 2). Without it each runner keeps its default level.
- Default model slugs are Cursor's and may not exist in other agents.
