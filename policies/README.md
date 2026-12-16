# Policies

Cross-project rules for agents and humans using agent-home. Each policy names its enforcement:
code that fails when the policy is broken, or `human review` with the reason no code can
decide it. `pok check repo` rejects any policy that points only at prose.

How these become mechanisms in a project is described in
[the engineering template's enforcement guide](../templates/engineering/.agents/enforcement/README.md).

## Policies

### 1. Done means the gate passed

Work is complete only when `./verify` exits 0. A skipped stage is reported as unverified,
never as passed. A gate that verified nothing fails.

**Enforced by:** [verify](../templates/engineering/verify) (exit status, "nothing was verified" failure)

### 2. One agent-neutral entry point

Each project has one `AGENTS.md` of at most 60 lines. Agent-specific files may exist only as
pointers to it, so instructions never fork per agent.

**Enforced by:** [entrypoint.go](../pok/internal/knowledge/entrypoint.go)

### 3. Knowledge matches the code

Graph rows point at paths that exist. When the code and a document disagree, the code wins
and the document is fixed in the same change.

**Enforced by:** [featuregraph.go](../pok/internal/knowledge/featuregraph.go), [archgraph.go](../pok/internal/knowledge/archgraph.go), [coverage.go](../pok/internal/knowledge/coverage.go) (every non-test source file belongs to a module)

### 4. Every feature names its proof

Each feature lists its tests, or states `untested: <reason>` where people can review it.

**Enforced by:** [featuregraph.go](../pok/internal/knowledge/featuregraph.go)

### 5. Architecture is declared, acyclic and layered

Every dependency between modules is declared, has no cycles, and never points to a higher
layer. Whether code obeys the declaration is the project's `architecture` stage.

**Enforced by:** [archgraph.go](../pok/internal/knowledge/archgraph.go), [coverage.go](../pok/internal/knowledge/coverage.go) (the architecture stage cannot skip once two modules are declared), [imports.go](../pok/internal/repocheck/imports.go) (agent-home's own Go code)

### 6. Every task carries its acceptance and its proof

A task in progress states observable acceptance criteria. It cannot be `done` until a command
proves it, and `pok tasks done` runs that command first. A proof that stops passing is a
regression.

**Enforced by:** [tasks.go](../pok/internal/progress/tasks.go), [edit.go](../pok/internal/progress/edit.go)

### 7. Never overwrite a project's files

`pok adopt` adds files and reports conflicts. It never replaces or deletes what is there.
`pok adopt update` replaces a template file only when nobody edited it since pok installed it.
It reports each local edit to a shared file as a conflict, and replaces it only with `--force`.
It never overwrites a file that the project fills in, and never touches a file that pok did not
install.

**Enforced by:** [adopt.go](../pok/internal/adopt/adopt.go) (`O_EXCL` writes), [update.go](../pok/internal/adopt/update.go) (the lock and the shared list)

### 8. Shared resources stay neutral

agent-home holds nothing specific to one project or one agent: no project facts, no
`CLAUDE.md`-style files.

**Enforced by:** [repocheck.go](../pok/internal/repocheck/repocheck.go) (agent-specific files); human review for project-specific content, because no check can recognise it

### 9. Fix the mechanism, not the prompt

When an agent repeats a mistake, prefer a design change, check or test over another
sentence of instructions.

**Enforced by:** human review: choosing the right mechanism is a judgement call

### 10. Never weaken a check to pass

Deleting or skipping tests, adding suppressions, loosening configuration, or softening a
`verify` stage needs explicit human approval and a decision record.

**Enforced by:** [diffcheck.go](../pok/internal/diffcheck/diffcheck.go) (a decision record must name each weakened check); human review: whether the human approved it

### 11. Decisions are recorded with their reasons

A decision that shapes structure, boundaries, invariants or tooling gets a numbered record. The
record lists the options considered, the decision, the reasons, the consequences and what
enforces it. Each project keeps at least one record.

**Enforced by:** [decisions.go](../pok/internal/docrules/decisions.go) (format and completeness), [diffcheck.go](../pok/internal/diffcheck/diffcheck.go) (new dependencies, modules, edges and top-level directories need a record); human review for other decisions

### 12. Docs are short, structured and plain

Every document starts with one H1 and a purpose line and never skips a heading level. It has at
most 300 content lines. At least 80% of its sentences follow the checkable ASD-STE100 rules.

**Enforced by:** [docrules.go](../pok/internal/docrules/docrules.go), [ste.go](../pok/internal/docrules/ste.go)

### 13. Every task runs from a plan, and protected paths need approval

The agent writes a DAG plan before it acts, with the paths it will change in `touches`. `pok`
checks completeness, executability and verifiability. When `touches` include a path in
`progress/protected.yaml`, the agent stops. The human reads the plan, confirms correctness and
scope, and runs `pok plan approve` themselves. Other plans run without approval. `pok tasks done`
refuses a change outside `touches`. A node is completed only with evidence that `pok` records. A
change to the plan after approval needs a new approval.

**Enforced by:** [check.go](../pok/internal/plan/check.go) (structure, approval hash, evidence, the protected-path gate), [scope.go](../pok/internal/plan/scope.go) (protected paths), `scope` in [main.go](../pok/main.go) (the diff against `touches`); human review: correctness and scope of approved plans, and that the human, not the agent, ran `pok plan approve`

### 14. Irreversible actions need a human

Destructive migrations, data deletion, force pushes, publishing and anything visible outside
the repository need explicit human confirmation first.

**Enforced by:** human review: the agent's own tooling and permissions must back this up
