# Overview

This document says what agent-home is, what it covers and how to work on it. Read it first if
you have no context.

## Purpose

agent-home makes software projects legible and checkable for coding agents. It gives every
project the same entry point, the same quality gate and knowledge that `pok` checks against code.
It works with any language and any agent.

## Scope

| In scope | Out of scope |
| --- | --- |
| A project template, shared workflows, skills and policies | Running, orchestrating or hosting agents |
| `pok`, a CLI that scans, adopts and checks projects | A graph database or a codebase graph |
| Rules that `pok` enforces on docs, decisions and tasks | Project-specific configuration for one codebase |
| Imported skills with license and provenance | Automatic sync of template updates into projects |

## Stack

| Concern | Choice |
| --- | --- |
| Language | Go for `pok` (standard library plus one YAML module); POSIX shell for `verify`; Markdown for everything else |
| Build | `go build` |
| Test runner | `go test` |
| Lint | `go vet`, `shellcheck`, `markdownlint-cli2` (pinned) |
| CI | GitHub Actions, which runs `./verify` only |

## Commands

| Command | Purpose |
| --- | --- |
| `./verify` | Full quality gate. Done means this exits 0. |
| `go test ./pok/...` | Go tests only |
| `go run ./pok check repo .` | agent-home self-checks |
| `go run ./pok check knowledge --knowledge-dir docs .` | Checks this folder against the code |
| `go run ./pok tasks --run .` | Re-runs the proof of every task |

## Glossary

| Term | Meaning |
| --- | --- |
| Gate | The `verify` script. Its exit code decides whether work is done. |
| Stage | One step of the gate: format, lint, types, test, architecture, knowledge. |
| Finding | One problem that `pok` reports, as `file:line: problem → fix`. |
| Adopt | Copy the template and skills into a project with `pok adopt`. |
| Proof | The `verify` command of a task in `progress/tasks.yaml`. |
| Provenance | The record of where an imported skill came from and what agent-home changed. |
| STE | ASD-STE100 Simplified Technical English, the writing style for docs. |
