# Policies

Cross-project rules for agents and humans using agent-home. Each policy names its enforcement:
code that fails when the policy is broken, or `human review` with the reason no code can
decide it. `pok check repo` rejects any policy that points only at prose.

How these become mechanisms in a project is described in
[the engineering template's enforcement guide](../templates/engineering/enforcement/README.md).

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

**Enforced by:** [featuregraph.go](../pok/internal/knowledge/featuregraph.go), [archgraph.go](../pok/internal/knowledge/archgraph.go)

### 4. Every feature names its proof

Each feature lists its tests, or states `untested: <reason>` where people can review it.

**Enforced by:** [featuregraph.go](../pok/internal/knowledge/featuregraph.go)

### 5. Architecture is declared, acyclic and layered

Every dependency between modules is declared, has no cycles, and never points to a higher
layer. Whether code obeys the declaration is the project's `architecture` stage.

**Enforced by:** [archgraph.go](../pok/internal/knowledge/archgraph.go), [imports.go](../pok/internal/repocheck/imports.go) (agent-home's own Go code)

### 6. Every task carries its acceptance and its proof

A task states observable acceptance criteria, and cannot be `done` without a command that
proves it. A proof that stops passing is a regression.

**Enforced by:** [tasks.go](../pok/internal/progress/tasks.go)

### 7. Never overwrite a project's files

Installing shared resources into a project adds files and reports conflicts. It never
replaces or deletes what is there.

**Enforced by:** [adopt.go](../pok/internal/adopt/adopt.go) (`O_EXCL` writes)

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

**Enforced by:** human review: a diff cannot tell a justified relaxation from an evasion

### 11. Irreversible actions need a human

Destructive migrations, data deletion, force pushes, publishing and anything visible outside
the repository need explicit human confirmation first.

**Enforced by:** human review: the agent's own tooling and permissions must back this up
