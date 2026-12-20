# Harness audit

This document helps contributors decide whether agent-home mechanism or advice holds each rule.

## Summary

agent-home has one quality gate, strict project knowledge, progress tasks and a human-approved plan
workflow. It advises agents with Markdown and files. It does not launch or supervise an agent.
Code checks enforce the strongest available boundaries. Documents and workflows remain the fallback
for judgment.

## Components

| Component | Enforcement | Advises only |
| --- | --- | --- |
| `AGENTS.md` | Length and links are checked by `pok check knowledge` | Its workflow and style guidance |
| `./verify` | Executes each stage and returns exit 1 for failures or an all-SKIP gate | Stage configuration names |
| `verify` stages | The commands chosen by the project enforce format, lint, types, tests and knowledge | Project-specific policy text |
| Architecture graph | Paths and dependencies are checked by `pok check knowledge` and imports by `pok check repo` | The prose reasons for boundaries |
| Feature graph | Code, test and doc paths are checked by `pok check knowledge` | Feature priorities |
| Progress tasks | YAML schema and proof commands are checked; proofs run by `pok tasks` | Task selection order |
| DAG plans | Schema, approvals and node evidence are checked by `pok plan` | How the agent performs a node |
| Protected paths | `pok tasks done` rejects protected changes under an unapproved plan | The protected list itself |
| Diff check | Weakening checks, structural changes and untracked source changes fail | Human judgment for acceptable changes |
| Policies | Required links and policy structure are checked | The policy statements |
| Workflows | Structure and links are checked | Planning depth and task procedure |
| Skills | Metadata and license provenance are checked | Skill content and when to load it |
| Harness completion | `pok done` runs gate and proof and appends hash-chained evidence | Human reasons in `pok protect --reason` |
| Tool selection | A human-approved tool file is recorded; doctor tests missing controls | Existing-tool detection by `pok scan` |
| Deterministic rules | `pok rule add` requires violation and bypass samples and the gate runs it | `pok garden` cleanup guidance |
| Research | Source snapshots, exact quotes and citations are checked | Truth and factual correctness |

## Conclusion

The result was not a controlled runtime. The worker could choose not to read advice, grade its own
work or stop without an independent check. The next work adds executable boundaries, harness-owned
evidence and a runner that owns the final gate.

## Adapter decisions

OpenCode provides headless `opencode run`, native project permissions and plugin/server events.
This design uses `opencode run` as the work adapter, native permissions for protected edit and
dangerous shell rules, and the SDK or event stream as a later structured meter source. The
current runner starts with CLI JSON when the installed OpenCode supports it. It wraps the CLI
because the executable in this environment is not the OpenCode agent binary, so native live
stream validation was not possible here.

Claude Code hooks map to the same boundaries. PreToolUse blocks protected writes. PostToolUse
runs the fast check. Stop is handled by the harness, not by agent prose. Claude support needs
a future adapter and a hook bridge. Freehand's lean prompt, model-managed context and meter are
applied through the runner. A bash-only loop and its workflow presets are not copied.
