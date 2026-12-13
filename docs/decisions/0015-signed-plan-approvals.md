# 0015: A plan approval is a commit signed by a listed human

This record explains how `pok` proves that a human, not an agent, approved a plan.

- **Status:** superseded by 0017
- **Date:** 2026-12-13

## Context

An agent could run `pok plan approve` itself, and the approval block cannot show who wrote it.
Correctness and scope are the human's decision, so the approval must come from the human.

## Options considered

1. Trust the `by` field and rely on review.
2. Refuse to approve outside an interactive terminal. Agents can work around that.
3. Require that the commit which writes the approval carries an SSH signature from a listed
   human, and verify it in CI.

## Decision

`progress/approvers` lists the approvers' SSH keys in git's allowed signers format. The human
runs `pok plan approve` and commits the plan with `git commit -S`. In CI,
`pok plan check --signed` finds the newest commit that set the current approval block. It
requires a valid signature, and the signer must be the approval's `by`. The approvers file is
trusted on first use. Each later change to it needs a signature from an approver in the previous
version.

## Reasons

Agents do not hold the human's private key, so they cannot make the signature. Git verifies SSH
signatures without extra tools. The chain on the approvers file stops an agent from adding its
own key.

## Consequences

Each approver sets up SSH commit signing once. The check reads history, so it runs in CI and
not in `./verify`. It proves which key signed. If an agent can use a key without a passphrase,
it can sign too, so approvers protect their keys with a passphrase or a hardware key. The new
`signed.go` in the `plan` module runs `git`. Its test, `pok/internal/plan/signed_test.go`,
skips when `ssh-keygen` is missing, because it makes real signatures. CI runners have it.

## Enforced by

`signed.go` in `pok plan check --signed`, run by CI, until 0017 removed it. Commit `9b99061`
holds the code.
