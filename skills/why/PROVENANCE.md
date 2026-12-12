# Provenance: why

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/why/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `bf0c7cd80abdbf7fe47b634978a7d1b4071f71a7`)
- **Upstream blob:** `99397830ddc11c8d7118272a4a3b2e59c8803891`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 2 changes for compatibility

## Changes

### Change 1

agent-home requires descriptions to say when to use a skill (`Use when`), so agents without slash commands can match it.

Upstream:

```text
Use for 'why does X work this way',
```

agent-home:

```text
Use when asked 'why does X work this way', or for
```

### Change 2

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

- Reading PR discussions needs access to the forge (for example the `gh` CLI or an MCP server). Without it the skill works from git history only and, as it instructs, says what the record does not answer.
