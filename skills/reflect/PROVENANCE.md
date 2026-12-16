# Provenance: reflect

Imported from Lauren Tan's pstack. The methodology is upstream's; agent-home changed only what
is listed below.

- **Author:** Lauren Tan
- **Upstream:** <https://github.com/cursor/plugins/tree/c6a1d764ee9eb0308ee099e17c04e566c76128b9/pstack>
- **Path:** `pstack/skills/reflect/SKILL.md`
- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9` (last change to this file: `2f87c854fe3e2fcda44ca86b46ede35aad3c46b7`)
- **Upstream blob:** `e7bcc3aa18174a4103fdafdf947c8098cc0d8e16`
- **License:** MIT, Copyright (c) 2026 Lauren Tan. Full text in [LICENSE](LICENSE).
- **Modified:** yes, 2 changes for compatibility

## Changes

### Change 1

Upstream names only Cursor's cache and skill directories. The rule (never edit a managed install; edit a project or user copy) is kept, and the Cursor paths stay as examples next to the agent-neutral location.

Upstream:

```text
Never edit a skill under `plugins/cache/`. Before approval, show its destination, `.cursor/skills/<skill>/` or `~/.cursor/skills/<skill>/`. After approval, copy the skill folder there and edit the copy.
```

agent-home:

```text
Never edit a skill inside a managed install location, such as a plugin cache (`plugins/cache/` in Cursor). Before approval, show its destination: the project-level or user-level skill directory your agent loads (in Cursor, `.cursor/skills/<skill>/` or `~/.cursor/skills/<skill>/`; in a project adopted from agent-home, `.agents/skills/<skill>/`, which is already the project's own copy). After approval, copy the skill folder there if it is not already there, and edit the copy.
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

- Reading "the whole transcript" requires an agent that can see its own conversation; agents without that can only reflect on what is in context.
- `disable-model-invocation` is honoured by agents that support it (for example Cursor and Claude Code); others ignore it, so the skill only runs when asked by name.
