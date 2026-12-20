# Knowledge provenance design

This document proposes provenance for graph entries and rules. It is design only. It does not add
runtime provenance checks.

## Purpose

The proposed record makes a graph entry or rule traceable to an external source and a code state.
It lets a future harness reject stale knowledge and move rules toward enforcement.

## Record

Each record has these fields:

| Field | Meaning |
| --- | --- |
| `subject` | Feature, module or rule identifier |
| `source_url` | Primary source or repository |
| `source_commit` | Commit, release or immutable document revision |
| `captured_at` | UTC date when the source was captured |
| `checked_at` | UTC date of the latest freshness check |
| `owner` | Human or team responsible for the entry |
| `evidence` | Command or document that confirms the entry |
| `enforcement` | `prose`, `action`, `check` or `human` |

Store records beside the knowledge they describe. Graph rows may reference a record id. Decision
records may become provenance records when they describe a rule.

## Freshness

1. Parse all provenance records with a strict schema.
2. Resolve each source commit or immutable document revision.
3. Compare the source commit with the code commit named by the record.
4. Fail a freshness check when the source is absent, the commit is missing or the maximum age
   exceeds the owner-set interval.
5. Print `file:line: stale knowledge → fix or remove the record`.

A provenance check should run in the `knowledge` stage. It should not fetch a mutable web page
during normal offline verification.

## Enforcement ladder

1. Start at `prose` when no tool can hold the rule.
2. Move to `action` when an edit, command or permission hook can block the rule at use.
3. Move to `check` when tests, a compiler, a linter or `./verify` can fail on violation.
4. Keep `human` only for judgment that code cannot make.

A source must explain why the current level is sufficient. A migration up the ladder adds tests
that break a rule first and pass only after enforcement exists.
