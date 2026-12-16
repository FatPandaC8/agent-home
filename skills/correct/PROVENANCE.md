# Provenance: correct

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/correct/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `e5136d82418d2db3165ea1050d17577cd618cc05`)
- **Upstream blob:** `c45e06f48a0982ae19f92c6e83a8cd05988097a3`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 2 changes for compatibility

## Changes

### Change 1

agent-home requires descriptions to say when to use a skill (`Use when`), so agents without slash commands can match it.

Upstream:

```text
Use for /correct."
```

agent-home:

```text
Use when invoked as /correct."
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

- The rule table goes in the agent instruction file. In projects adopted from agent-home that is `AGENTS.md`, which `pok check knowledge` limits to 60 lines; a long table may need to live in `.agents/enforcement/README.md` with a link from `AGENTS.md`.
