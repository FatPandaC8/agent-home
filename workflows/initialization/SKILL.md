---
name: initialization
description: Make a repository legible and checkable for agents by adopting the engineering template. Use when starting in a repository with no AGENTS.md or project knowledge, when pok scan reports knowledge as none or partial, or when asked to set a project up with agent-home.
---

# Initialization

Turn an unfamiliar repository into one with a short entry point, a working `./verify` gate
and project knowledge that is checked against the code.

## Requires

- `pok` on `PATH`: `go install github.com/FatPandaC8/agent-home/pok@latest`.
- Permission to add files to the repository. `pok adopt` never overwrites existing files.

## Steps

1. **Scan.** Run `pok scan .`. Note the languages, the tool found for each stage, the
   commands, the CI files and the agent instruction files.
2. **Read existing instructions.** Read every file listed under `agent files`, plus
   `README*`, `CONTRIBUTING*` and the CI configuration. Collect the commands and rules they
   state. Treat them as claims; step 4 tests them.
3. **Adopt.** Run `pok adopt --dry-run .` and review it, then run `pok adopt .`. For each
   `skipped` file (usually `AGENTS.md`), keep the existing content and add the template's
   sections (Done means `./verify` passes, Where to look, Working rules). Stay within 60
   lines by moving detail into `project-knowledge/`. Reduce agent-specific files such as
   `CLAUDE.md` to a one-line pointer to `AGENTS.md`. If an agent that the team uses does not
   read `AGENTS.md`, add such a pointer for it, for example `CLAUDE.md` with `@AGENTS.md`.
4. **Configure `verify`, one stage at a time**, in order: `format`, `lint`, `types`, `test`,
   `architecture`.
   - Start from the tool `pok scan` found for that category. Prefer the project's existing
     command (for example `npm run lint`) over a new one.
   - Write the stage body yourself with the project's tools. `.agents/enforcement/README.md` says what
     each stage must check. agent-home ships no ready-made commands.
   - Run `./verify <stage>` after each.
   - If the stage fails on existing code: apply purely mechanical fixes (the formatter) in
     their own commit. Otherwise ask the human whether to fix now or use the tool's baseline
     or ignore mechanism, and record the answer in `project-knowledge/decisions/`. Never
     weaken a check silently.
   - If a stage cannot apply (for example, no type system), leave `skip "<reason>"`.
5. **Write project knowledge from the code, not from prose.** Remove each `<!-- fill: … -->`
   marker as you go.
   1. `overview.md`: from the `pok scan` output and the README.
   2. `architecture-graph.md`: modules from the directory structure and imports. Add a layer
      table only if layering actually exists.
   3. `feature-graph.md`: features from entry points (routes, CLI commands, public API). For
      each, find its tests by searching the test files for the feature's code.
   4. `architecture.md`: invariants, each with the mechanism that enforces it.
6. **Gate.** Run `./verify` until it exits 0.
7. **Hand off.** Use the [continuity](../continuity/SKILL.md) workflow. Record every remaining
   gap as a `todo` task: unconfigured stages, features marked `untested:`, and baseline debt.

## Done when

- `pok scan .` reports `knowledge     adopted`.
- `./verify` exits 0, and every `SKIP` line states a reason.
- `AGENTS.md` is the only agent instruction file with content.
- `progress/tasks.yaml` lists the known gaps.
