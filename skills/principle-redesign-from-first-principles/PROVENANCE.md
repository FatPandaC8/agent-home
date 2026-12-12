# Provenance: principle-redesign-from-first-principles

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/principle-redesign-from-first-principles/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `00b14f1df36b32a8dd1529324a3a459f6563b127`)
- **Upstream blob:** `5ca5246cbb0fa08884ce17b0d22c117ae1ad67b8`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 2 changes for compatibility

## Changes

### Change 1

agent-home requires descriptions to say when to use a skill (`Use when`), so agents without slash commands can match it.

Upstream:

```text
"Apply when integrating
```

agent-home:

```text
"Use when integrating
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
