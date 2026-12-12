# Provenance: sharpen

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/sharpen/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `bf0c7cd80abdbf7fe47b634978a7d1b4071f71a7`)
- **Upstream blob:** `2a03402b704012a626e9351b4db9c05cfd3afd20`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 2 changes for compatibility

## Changes

### Change 1

agent-home requires descriptions to say when to use a skill (`Use when`), so agents without slash commands can match it.

Upstream:

```text
Use for /sharpen."
```

agent-home:

```text
Use when invoked as /sharpen."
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

- Step 4 and the prototyping instruction assume the agent can run experiments (code, commands) in the environment.
