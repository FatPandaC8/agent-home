# 0008: Docs follow a scaffold, a size limit and ASD-STE100 style

This record explains the rules for every document in agent-home and in adopted projects.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

Agents and people must understand documents fast. Long, unstructured prose costs context and
attention. Decisions without reasons get undone.

## Options considered

- Style guidance in prose only.
- An external prose linter, which adds a dependency.
- Checks in `pok`: a scaffold, a size limit, typed sections, decision records and the checkable
  ASD-STE100 rules.

## Decision

Every document starts with one H1 and a purpose line, and never skips a heading level. It has at
most 300 content lines. At least 80% of its sentences follow the checkable ASD-STE100 rules.
Typed documents and decision records have required sections, and decisions state their reasons.

## Reasons

`pok` already parses Markdown, so the checks cost no dependency. STE's length, paragraph and
active-voice rules are mechanical. A threshold of 80% leaves room for terms and quotations.

## Consequences

The checks do not cover STE's controlled dictionary, which ASD licenses. Imported upstream skills
keep their text and only meet the size limit.

## Enforced by

`pok/internal/docrules` in `pok check knowledge` and `pok check repo`. So `knowledge` and
`repocheck` both import `docrules`.
