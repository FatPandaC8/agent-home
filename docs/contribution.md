# Contributing

How to change agent-home. Every change ends with `./verify` passing; CI runs the same command.

## Before any change

1. Read [AGENTS.md](../AGENTS.md) and [architecture.md](architecture.md).
2. Install the tools the gate uses: Go (the version in `go.mod`), Node.js (for `npx
   markdownlint-cli2`), and `shellcheck`.
3. Run `./verify` and confirm it passes before you start.

## Adding a template

1. Create `templates/<name>/` with a `README.md` stating what a project gets, how to adopt the
   template and what it deliberately leaves open.
2. Keep it language-agnostic, or put the language in the name (`templates/go-service/`).
3. If `pok adopt` should install it, embed it in [embed.go](../embed.go), add a `--template`
   flag to `adopt`, and add tests for it to `pok/internal/adopt/`.
4. Add the template to the layout tree in [architecture.md](architecture.md#layout) and to the
   architecture graph.

## Adding a workflow

1. Confirm it applies to most projects. Project-specific procedures belong in a project's own
   `workflows/`.
2. Create `workflows/<name>/SKILL.md` with frontmatter `name` (equal to the directory) and a
   `description` that contains "Use when".
3. Body: `## Steps` (numbered; each step is a command or a concrete output) and `## Done when`
   (checkable conditions). Reference `pok` and `./verify`. Do not restate their logic.
4. If a step is deterministic, build it as a `pok` command instead of describing it.

`pok check repo` enforces items 2 and 3.

## Adding a skill

Follow [skills/README.md](../skills/README.md): the admission criteria, the layout, and the same
frontmatter and section rules as workflows. A skill with no demonstrated recurring problem is
rejected. To import a skill from elsewhere, follow
[Imported skills](../skills/README.md#imported-skills): upstream text unchanged except for
compatibility, with its license and a `PROVENANCE.md`. `pok check repo` enforces both.

## Adding a tool

Follow the contract in [tools/README.md](../tools/README.md):

1. Name the workflow step it serves.
2. Put the logic in `pok/internal/<tool>/` and the dispatch in `pok/main.go`, including a usage line.
3. Add a module row to [architecture-graph.md](architecture-graph.md) with its allowed
   dependencies. `pok check repo` rejects imports the table does not allow.
4. Add a feature row to [feature-graph.md](feature-graph.md) with its tests.
5. Write table-driven tests against fixtures in `testdata/`, covering failing inputs, plus one
   end-to-end case per exit code in `pok/main_test.go`.
6. Add a row to the command table in `tools/README.md`.

## Changing policies

1. A policy must hold across projects and agents. Anything narrower belongs in a template or a
   workflow.
2. Every policy under `## Policies` ends with an `**Enforced by:**` line that links to the code
   or configuration enforcing it, or says `human review:` followed by why no code can decide it.
   `pok check repo` rejects policies that point only at Markdown.
3. Prefer building the enforcement first and writing the policy second.
4. Removing or weakening a policy needs the reason in the commit message.

## Changing the `verify` engine

The part of `verify` below the engine marker is shared between
[templates/engineering/verify](../templates/engineering/verify) and agent-home's own
[verify](../verify). Change the template first, copy the section verbatim, and extend
[verify_engine_test.go](../pok/verify_engine_test.go). `pok check repo` fails if the two copies differ.

## Documentation expectations

- Write for a reader with no context: an agent in a fresh session.
- Instructions are steps with commands, not advice. If a sentence can become a check, make it one.
- Link instead of repeating. Each fact lives in one place.
- When structure changes, update the [layout tree](architecture.md#layout) and both graphs in the
  same change. `./verify` checks them.
- Markdown must pass `markdownlint-cli2`, and all internal links and anchors must resolve.
- Every document follows the
  [docs rules](../templates/engineering/.agents/enforcement/README.md#docs-rules): one H1, a purpose
  line, at most 300 lines, and 80% of sentences in ASD-STE100 style. `pok check repo` enforces them.
- Record each structural decision in [decisions/](decisions/) with its options and reasons.

## Testing expectations

- Go code: `go test ./...` passes, `go vet` is clean, and code is `gofmt`-ed.
- Each new finding type has a test that triggers it, and a passing case.
- Fixtures live in `testdata/`. Prefer one valid fixture that tests break in a temporary copy
  over many near-duplicate broken fixtures.
- Shell: `shellcheck` is clean.

## Commits

One logical change per commit, with a message explaining *why*. Before committing, finish steps 4 and 5
of the [task-execution workflow](../workflows/task-execution/SKILL.md).
