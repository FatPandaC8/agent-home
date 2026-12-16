# Enforcement

Reliability comes from mechanisms, not from instructions. This document maps each
quality concern to the `./verify` stage that enforces it, strongest mechanism first.

## Rules, configurations and checks

Keep these three apart. A rule nobody checks is a wish.

| Term | What it is | Example | Lives in |
| --- | --- | --- | --- |
| Rule | A statement of what must hold | "Domain code never imports the HTTP layer" | [architecture.md](../../project-knowledge/architecture.md), decision records |
| Configuration | The rule expressed for a tool | an import-linter contract, an ESLint rule | tool config files in the project |
| Check | A command that fails when the rule breaks | `lint-imports` | a stage in [`verify`](../../verify) |

Every rule should end up as a configuration plus a check. If it cannot, record it in
[AGENTS.md](../../AGENTS.md) under "Project-specific rules", along with the reason.

## The pyramid

Use the lowest level that can hold a rule. Lower levels are cheaper to trust:
the compiler does not forget, and a test does not get tired.

| Level | Mechanism | `verify` stage |
| --- | --- | --- |
| 1 | Architecture, API design, invariants | [architecture](#architecture), [types](#types) |
| 2 | Formatting, linting, static analysis, type checking | [format](#format), [lint](#lint), [types](#types) |
| 3 | Automated tests | [test](#test) |
| 4 | Runtime and knowledge verification | [test](#test), [knowledge](#knowledge) |
| 5 | Prose instructions | [AGENTS.md](../../AGENTS.md) (checked for length and links only) |
| 6 | Human review | not automated: reserve it for judgment calls |

## When an agent makes a mistake

1. Fix the immediate problem.
2. Ask which level could have prevented it, starting at level 1:
   - Can the design make the wrong state impossible, for example with a narrower API or a type?
   - Can a linter rule, type or static check flag it?
   - Can a test reproduce it?
3. Add that mechanism and make sure `./verify` fails without the fix.
4. Only if levels 1–4 cannot hold it, add one line to AGENTS.md, with the reason.

## Stages

Each stage is a function in [`verify`](../../verify). A stage passes when its commands exit 0.
Configure stages in this order; each one makes the next more trustworthy.

### format

- **Catches:** formatting noise in diffs, and churn between agents with different habits.
- **Rule:** the formatter's output is the canonical form. Nobody argues style.
- **Check:** the formatter in check mode. It must fail, not rewrite, inside `verify`.
- **Fix loop:** run the formatter in write mode, then `./verify format`.

### lint

- **Catches:** bug patterns, unsafe constructs, banned APIs, and leftover debug code.
- **Rule:** start from the linter's recommended set; every disabled rule needs a comment saying why.
- **Check:** the linter with warnings treated as errors.
- **Do not:** add inline suppressions to get green. A suppression is a decision and needs a reason.

### types

- **Catches:** interface mismatches, null misuse, and wrong argument shapes, before runtime.
- **Rule:** use the strictest mode the codebase can sustain, ratcheted up over time and never relaxed.
- **Check:** the type checker, or a full compile for compiled languages.
- **No type system:** keep the stage as `skip "language has no static types"`, so the gap stays visible.

### test

- **Catches:** behavior regressions. It is the only stage that checks what the code *does*.
- **Rule:** every feature in [feature-graph.md](../../project-knowledge/feature-graph.md) names its tests;
  the `knowledge` stage enforces that.
- **Check:** the fast test suite. Put slow end-to-end suites in a separate stage only if they
  are too slow to run on every change.
- **Do not:** delete or weaken a failing test to pass. Fix the code, or prove the test wrong.

### architecture

- **Catches:** dependencies that cross the boundaries in
  [architecture-graph.md](../../project-knowledge/architecture-graph.md).
- **Rule:** the "May depend on" column of the module table.
- **Check:** a language-specific import or dependency checker configured to match that table.
  The graph is the spec and the tool is the enforcement; keep them in sync.
- **Strongest form:** make the boundary a compile-time one (separate packages, crates or modules
  with restricted visibility), so no checker is needed.
- **Required:** once the graph declares two or more modules, `pok check knowledge` fails while
  this stage still skips. Every non-test source file must also belong to a module's Path.

### knowledge

- **Catches:** documentation that drifts from the code, and progress records that no longer parse.
- **Check:** `pok check knowledge .` (from agent-home). It verifies that:
  - every path in both graphs exists;
  - every feature has tests or an explicit `untested: <reason>`;
  - architecture dependencies name declared modules, form no cycles and respect layer levels;
  - `progress/tasks.yaml` is valid and every `done` task has a proof command;
  - `AGENTS.md` stays under 60 lines, and agent-specific files only point to it;
  - links and Mermaid blocks in project knowledge are valid;
  - no `<!-- fill: … -->` template markers remain;
  - every document follows the [docs rules](#docs-rules);
  - at least one decision record exists, and every record is complete.

## CI

`pok adopt` installs `.github/workflows/verify.yml`. It installs Go and `pok`, runs `pok adopt`
so the gitignored `.agents/` copies exist in a fresh clone, runs `./verify`,
runs `pok tasks --run` to catch regressions, and runs `pok check diff` against the previous
commit. `pok check diff` also fails when source code changed without a task: a diff that
changes code must also change `progress/`, because every task changes `progress/tasks.yaml`.
Two steps remain for the project:

1. Add the setup steps for its languages, at the marked place.
2. Make the `verify` check required on the main branch (branch protection). Without that rule,
   a failing check does not stop a merge.

A project on another CI system deletes this file and runs the same commands there.

## Docs rules

`pok check knowledge` applies these rules to `AGENTS.md`, `project-knowledge/` and `progress/`.

| Rule | Check |
| --- | --- |
| Scaffold | The first heading is the only H1. A plain sentence follows it. Heading levels never skip. |
| Size | At most 300 non-blank lines. Split larger documents by topic. |
| Style | At least 80% of sentences follow the checkable ASD-STE100 rules: at most 20 words in a numbered step, at most 25 elsewhere, at most 6 sentences in a paragraph, active voice. |
| Typed documents | Required sections, in order, for the documents below. |
| Decisions | `decisions/NNNN-title.md`, a Status and a Date, and every section filled in. |

| Document | Required sections, in order |
| --- | --- |
| `overview.md` | Purpose, Scope, Stack, Commands, Glossary |
| `architecture.md` | Context, Layers, Invariants, Data flow, External dependencies |
| `feature-graph.md` | Overview, Features |
| `architecture-graph.md` | Overview, Modules |
| `progress/handoff.md` | State, This session, Learned, Next step, Open questions and risks |
| `decisions/NNNN-*.md` | Context, Options considered, Decision, Reasons, Consequences, Enforced by |

The style check does not cover the ASD-STE100 dictionary of approved words. ASD licenses that
dictionary, so review covers word choice.

## Writing the stages

The template ships no tool commands. Each project writes its own stage bodies when it adopts
the template, because the right tool and its version belong to the project. Use the tools
that `pok scan` finds, and prefer a command that the project already runs, such as
`npm run lint`. For each stage, choose the formatter, linter, type checker, test runner or
import checker that does what the stage definition above says.
