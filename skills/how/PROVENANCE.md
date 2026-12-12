# Provenance: how

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/how/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `bf0c7cd80abdbf7fe47b634978a7d1b4071f71a7`)
- **Upstream blob:** `dbddbecf2a911a5216c3a611f20bf95db809a938`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 4 changes for compatibility

## Changes

### Change 1

agent-home requires descriptions to say when to use a skill (`Use when`), so agents without slash commands can match it.

Upstream:

```text
Use for \"how does X work\", code walkthroughs
```

agent-home:

```text
Use when asked \"how does X work\", for code walkthroughs
```

### Change 2

Upstream names Cursor's Task tool parameters. The behaviour (one read-only, general-purpose subagent, one pass, this brief) is kept, and the Cursor call stays as an example.

Upstream:

```text
Spawn one Task subagent with `subagent_type: generalPurpose` and `readonly: true` that explores and explains in one pass. Give it the user's question and this brief:
```

agent-home:

```text
Spawn one read-only, general-purpose subagent that explores and explains in one pass (in Cursor, the Task tool with `subagent_type: generalPurpose` and `readonly: true`; elsewhere, your agent's equivalent). Give it the user's question and this brief:
```

### Change 3

Not every agent can spawn subagents. The fallback keeps the brief and the read-only constraint, and states the lost property (a fresh, separate context).

Upstream:

```text
> You are writing an architectural explanation for a senior engineer. Explore the codebase and write an explanation that a senior engineer unfamiliar with this area could read and walk away with a solid mental model. They should understand the architecture well enough to start working in it confidently. You have read-only access to the codebase.
```

agent-home:

```text
> You are writing an architectural explanation for a senior engineer. Explore the codebase and write an explanation that a senior engineer unfamiliar with this area could read and walk away with a solid mental model. They should understand the architecture well enough to start working in it confidently. You have read-only access to the codebase.

If your agent cannot spawn subagents, follow the brief yourself without editing any file, and say that no separate subagent wrote the explanation.
```

### Change 4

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

- Without subagents the explanation comes from the same context that asked the question, so it is less independent.
