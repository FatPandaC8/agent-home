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

## Conclusion

The result was not a controlled runtime. The worker could choose not to read advice, grade its own
work or stop without an independent check. The next work adds executable boundaries, harness-owned
evidence and a runner that owns the final gate.
