# Provenance: in-your-own-words

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/in-your-own-words/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `dbf49813a39c1a5389c5e28cb8e4c1c2379e2454`)
- **Upstream blob:** `4b2a476a9017863032c8dba9d12f0a2026943292`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 2 changes for compatibility

## Changes

### Change 1

agent-home requires descriptions to say when to use a skill (`Use when`), so agents without slash commands can match it.

Upstream:

```text
Use for /in-your-own-words."
```

agent-home:

```text
Use when invoked as /in-your-own-words."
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

- None known.
