---
name: how
description: "Use when asked \"how does X work\", for code walkthroughs before changing something, and placement / ownership / layering questions (\"where should this live\", \"which package owns this\", \"is this the right layer\"). Explains subsystem architecture, runtime flow, onboarding mental models. Use why for motivation."
disable-model-invocation: true
license: MIT (Copyright (c) 2026 Lauren Tan; see LICENSE)
---

# How

Explore the codebase to answer "how does X work?" questions.

If the scope is ambiguous, state your interpretation and explore. The user can redirect.

## 1. Explain

Spawn one read-only, general-purpose subagent that explores and explains in one pass (in Cursor, the Task tool with `subagent_type: generalPurpose` and `readonly: true`; elsewhere, your agent's equivalent). Give it the user's question and this brief:

> You are writing an architectural explanation for a senior engineer. Explore the codebase and write an explanation that a senior engineer unfamiliar with this area could read and walk away with a solid mental model. They should understand the architecture well enough to start working in it confidently. You have read-only access to the codebase.

If your agent cannot spawn subagents, follow the brief yourself without editing any file, and say that no separate subagent wrote the explanation.

## 2. Present

Present the subagent's output. Light edits for clarity or context from the conversation are fine. Do not substantially rewrite it.
