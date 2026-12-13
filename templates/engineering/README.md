# Engineering template

A language-agnostic starting point that makes a project understandable and checkable by
coding agents and humans alike. `pok adopt <project>` copies it into a project. This README
is the only file it does not copy. `pok adopt` also installs agent-home's skills into the
project's `skills/`; they live in [agent-home's `skills/`](../../skills/README.md), not here, so
there is one copy to maintain.

## What a project gets

| Path | Purpose |
| --- | --- |
| [`AGENTS.md`](AGENTS.md) | The single, agent-neutral entry point: a short map to everything below |
| [`verify`](verify) | The quality gate: `format → lint → types → test → architecture → knowledge` |
| [`.github/workflows/verify.yml`](.github/workflows/verify.yml) | CI: installs `pok`, runs `./verify` and the task proofs |
| [`enforcement/`](enforcement/README.md) | Which mechanism enforces what, and what each `verify` stage must check |
| [`project-knowledge/overview.md`](project-knowledge/overview.md) | Purpose, scope, stack, commands, glossary |
| [`project-knowledge/architecture.md`](project-knowledge/architecture.md) | Layers, invariants, data flow |
| [`project-knowledge/feature-graph.md`](project-knowledge/feature-graph.md) | Feature → code → tests → docs, checked against the filesystem |
| [`project-knowledge/architecture-graph.md`](project-knowledge/architecture-graph.md) | Module → layer → allowed dependencies, checked for consistency |
| [`project-knowledge/decisions/`](project-knowledge/decisions/0000-template.md) | Decision records that name their enforcement |
| [`progress/`](progress/README.md) | `tasks.yaml` (schema-checked, each task carrying its proof) and `handoff.md` |
| [`workflows/`](workflows/README.md) | Where project-specific agent procedures go |
| `skills/` | agent-home's [skills](../../skills/README.md#imported-skills) (`correct`, `reflect`, `architect`, `how`, `why`, `in-your-own-words`, `sharpen`), each with its license and provenance |

## Adopting it

1. `pok scan <project>`: see what the project already has.
2. `pok adopt <project>`: copies the template. Existing files are never overwritten.
3. `cd <project> && ./verify`. It fails at first, and that is intended: the failures are
   the adoption checklist.
   - `knowledge` lists every unfilled `<!-- fill: … -->` marker and every empty graph.
   - `SKIP` stages are the ones still to write. Write each one with the project's own tools,
     following `enforcement/README.md`.
4. Work through the list until `./verify` passes. The shared
   [initialization workflow](../../workflows/initialization/SKILL.md) is the step-by-step version.

If a file already existed (often `AGENTS.md`), `pok adopt` reports it as skipped. Merge the
template's structure into it by hand.

## Updating it

`pok adopt update <project>` brings the project to the latest template. Run it with `--dry-run`
first, and review the result with `git diff`.

`pok adopt` and `pok adopt update` write `progress/template.lock`. It records the hash of each
file that pok installed, so update can tell a local edit from an old template version. Commit it.

| File | What update does |
| --- | --- |
| Not edited since pok installed it | Replaces it with the latest version |
| Shared, and edited here: `skills/`, `enforcement/`, `progress/README.md`, `progress/plans/README.md`, `project-knowledge/decisions/0000-template.md`, `workflows/README.md`, the `verify` engine | Reports a `conflict`, keeps the file and exits 1. `--force` replaces it |
| Filled in by the project (`AGENTS.md`, project knowledge, tasks, CI), and edited here | Never overwrites it. When the template changed too, reports `merge by hand` once |
| Removed from the template | Deletes it. If it was edited here, reports a `conflict`. `--force` deletes it |
| Missing | Creates it |
| Not installed by pok | Never reads or writes it |

`verify` keeps its stages above the engine marker. Do not edit shared files: put project rules
in `AGENTS.md` and project skills in their own directory under `skills/`. To keep a change to a
shared file, move it into a file of your own, then run `pok adopt update --force`.

## Customizing

- **Stages:** replace `skip` lines in `verify` with real commands. Add a stage by adding a
  `stage_<name>` function and listing it in `STAGES`. Do not edit below the engine marker.
- **Locations:** if the project already keeps docs elsewhere, move `project-knowledge/` and run
  `pok check knowledge --knowledge-dir <dir> .` in the `knowledge` stage.
- **Language-specific configuration** (linter rules, import contracts) belongs in the project,
  next to its tools, never in this template.

## What the template does not decide

The project's language, tools, layers, tool versions and CI system. The template fixes the
*shape* of the contract (one gate, ordered stages, checkable knowledge, resumable progress)
and leaves the contents to the project.
