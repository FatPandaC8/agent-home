# 0014: Changes that weaken a check or alter the structure need a named decision record

This record explains `pok check diff`. It turns policies 10 and 11 from human review into a check.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

Policy 10 forbids weakening a check without approval. Policy 11 asks for a record of each
structural decision. Only a human reviewer enforced them, and a diff makes both kinds of change
easy to see.

## Options considered

1. Keep both policies as human review.
2. Fail any change to tests, configuration or dependencies.
3. Find the risky changes in the diff, and require a decision record in the same change that
   names each one.

## Decision

`pok check diff --base <ref>` compares the working tree with the merge base. It finds deleted test
files, new suppressions and skipped tests, changed lint or type configuration, new `skip` lines
in `verify`, new dependencies, new modules or module edges, new top-level directories and
destructive SQL. Each one needs a decision record, added or changed in the same diff, that names
it inside backticks. CI runs the check on every push and pull request.

## Reasons

A rule in a diff is mechanical, so a machine can enforce it. A record that must name the change
cannot be a typo fix in an unrelated record. Changes stay possible: the check asks for a reason,
not for a fixed state.

## Consequences

The patterns cover common tools in Go, Python, JavaScript, TypeScript, Rust, Ruby, Java and
shell. Other tools need new patterns. A record cannot prove that the human approved a weakened
check; review still covers that part. Version bumps do not count as new dependencies. The
check reads `git`, so it needs a repository with history.

## Enforced by

[diffcheck.go](../../pok/internal/diffcheck/diffcheck.go) in `pok check diff`, run by CI. The
new `diffcheck` module imports `cli`, `docrules`, `knowledge` and `markdown`. The `pok` command
imports `diffcheck`, and policies 10 and 11 in `policies` link to it.
