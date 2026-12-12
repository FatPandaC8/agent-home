# Provenance: architect

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/architect/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `2f87c854fe3e2fcda44ca86b46ede35aad3c46b7`)
- **Upstream blob:** `0c1a1338ff46497bf9086abab9dd9c44d244cd66`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 3 changes for compatibility

## Changes

### Change 1

agent-home requires descriptions to say when to use a skill (`Use when`), so agents without slash commands can match it.

Upstream:

```text
Use for /architect, 'architect this',
```

agent-home:

```text
Use when invoked as /architect, or for 'architect this',
```

### Change 2

arena is not imported into agent-home (it depends on further pstack skills and Cursor model routing). The dependency is kept; the added sentence makes its absence visible instead of silent.

Upstream:

```text
For a large or contested design, run the **arena** skill instead of sketching alone.
```

agent-home:

```text
For a large or contested design, run the **arena** skill instead of sketching alone. If the arena skill is not installed, sketch alone and say that arena was not run.
```

### Change 3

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

- Depends on **arena**, which is not imported. Without it, large or contested designs get one sketcher instead of competing candidates and a cross-judge.
