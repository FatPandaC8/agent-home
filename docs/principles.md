# Principles

agent-home combines five bodies of work on making coding agents reliable. This page maps each
idea to the mechanism that implements it. An idea without a mechanism is one more instruction
for agents to forget.

## The mapping

| Source | Idea | Mechanism in agent-home |
| --- | --- | --- |
| Lauren Tan: the Potato Pyramid | Reliability comes from enforceable mechanisms, strongest first; prose is a last resort | `verify` stages ordered by pyramid level; [enforcement guide](../templates/engineering/.agents/enforcement/README.md); policies that must name their enforcing code |
| OpenAI: harness engineering | A short entry point that acts as a map; structured knowledge; conventions enforced by checks; actionable errors | `AGENTS.md` limited to 60 lines (checked); `project-knowledge/`; every finding is `file:line: problem → fix`; every `verify` failure prints a hint |
| Andrej Karpathy: autonomous engineering loops | Clear objectives, measurable outcomes, external verification, keep or revert based on results | Tasks carry `acceptance` and a `verify` command; the gate's exit status decides; the task-execution workflow reverts steps that make results worse |
| Anthropic: long-running agents | Persistent progress, structured handoffs, incremental tasks, resumable state | `progress/tasks.yaml` (schema-checked, unknown fields rejected); `handoff.md`; `pok tasks --run` re-establishes state from proofs instead of from memory |
| Princeton: SWE-agent's agent-computer interface | Agents are users of tools; give them fewer, better commands with concise output | One binary (`pok`), deterministic output, one fact per line; `pok scan` replaces a dozen exploratory commands; `./verify` replaces choosing which checks to run |

## Consequences we accept

- **The pyramid decides where a rule lives.** A rule enters `AGENTS.md` only when design, static
  checks and tests cannot hold it. The entry then says why.
- **There are no enforcement tiers.** There is no "required, recommended, optional". A mechanism
  enforces a rule, or the rule goes to human review, and the policy says which.
- **Documents are subordinate to code.** `pok` checks graph tables against the filesystem. It also
  checks agent-home's Go imports against its own architecture graph. When they disagree, the
  document is wrong.
- **Silence is not success.** A gate that verified nothing fails. `verify` reports a `SKIP` as
  unverified. A `done` task whose proof stops passing is a regression.
- **Tools only for real use cases.** Every `pok` command serves a named workflow step. We build
  nothing in anticipation.
- **Agent-neutral by construction.** Plain Markdown, a POSIX shell gate, one Go binary, and
  `SKILL.md`-format procedures. `pok` rejects agent-specific instruction files in agent-home. In
  projects, they may only point to `AGENTS.md`.
- **Docs are short, structured and plain.** Every document has a scaffold, at most 300 lines and
  at least 80% of its sentences in ASD-STE100 style. Every decision records its reasons.

## Sources

- Lauren Tan, "Potato Pyramid" (talks and writing on AI-assisted engineering reliability).
- OpenAI, "Harness engineering" (on building software with Codex agents).
- Andrej Karpathy, on autonomous agent loops with external evaluation.
- Anthropic, "Effective harnesses for long-running agents".
- Yang et al., "SWE-agent: Agent-Computer Interfaces Enable Automated Software Engineering" (Princeton, 2024).
