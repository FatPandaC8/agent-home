# Shell adapter

Stage bodies for [`verify`](../../verify), for projects that are mostly POSIX shell or Bash.

```sh
stage_format() {
  shfmt -d -i 2 .
}

stage_lint() {
  shellcheck $(shfmt -f .)
}

stage_types() {
  skip "shell has no static types"
}

stage_test() {
  bats test/
}

stage_architecture() {
  skip "no module system to enforce"
}
```

## Notes

- `shfmt -f .` finds shell files by shebang as well as by extension. It also finds scripts
  without an extension.
- Set the dialect with a shebang per file; `shellcheck` follows it.
