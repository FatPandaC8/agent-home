# TypeScript / JavaScript adapter

Stage bodies for [`verify`](../../verify). Replace `npx` with your package manager's runner
(`pnpm exec`, `yarn`, `bunx`) if you use one. Pin versions in `package.json`.

```sh
stage_format() {
  npx prettier --check .
}

stage_lint() {
  npx eslint . --max-warnings 0
}

stage_types() {
  npx tsc --noEmit
}

stage_test() {
  npx vitest run           # or: npx jest
}

stage_architecture() {
  npx depcruise src --config .dependency-cruiser.cjs
}
```

## Configuration

- `tsconfig.json`: `"strict": true`. Turning it off is a level-1 regression.
- `.dependency-cruiser.cjs`: one `forbidden` rule per boundary in the architecture graph, for example:

```js
module.exports = {
  forbidden: [
    {
      name: "domain-is-pure",
      comment: "architecture-graph.md: domain may depend on nothing",
      severity: "error",
      from: { path: "^src/domain" },
      to: { path: "^src/(api|infra)" },
    },
    { name: "no-circular", severity: "error", from: {}, to: { circular: true } },
  ],
};
```

- Plain JavaScript: keep `types` as `skip "no static types"`, or add `// @ts-check` and run
  `tsc --noEmit --allowJs --checkJs`.
