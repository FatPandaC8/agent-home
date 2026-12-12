# Provenance: principle-prove-it-works

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/principle-prove-it-works/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `2f87c854fe3e2fcda44ca86b46ede35aad3c46b7`)
- **Upstream blob:** `1c293b3c3ad0f7cb021858b17e7588d30a0a1acb`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 2 changes for compatibility

## Changes

### Change 1

agent-home requires descriptions to say when to use a skill (`Use when`), so agents without slash commands can match it.

Upstream:

```text
"Apply after completing a task, before declaring done.
```

agent-home:

```text
"Use when a task is complete, before declaring done.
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
