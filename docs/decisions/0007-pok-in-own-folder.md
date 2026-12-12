# 0007: pok lives in its own folder

This record explains the layout of agent-home's Go code.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

`cmd/` and `internal/` sat at the repository root next to templates, skills and docs. The owner
wants the CLI separated from the shared resources.

## Options considered

- Keep `cmd/` and `internal/` at the root.
- Move the CLI to `pok/` as a separate Go module.
- Move the CLI to `pok/` inside the root module.

## Decision

The CLI lives in `pok/`, with its packages in `pok/internal/`. The root keeps `go.mod` and
`embed.go`.

## Reasons

Go can only embed files at or below a package's folder. A separate module in `pok/` could not
embed the template or the skills. One module keeps `go install` simple.

## Consequences

`embed.go` is the only Go file at the root. The install path is
`github.com/FatPandaC8/agent-home/pok`.

## Enforced by

`pok check repo` requires `pok/main.go` and `pok/README.md`, and checks the layout tree.
