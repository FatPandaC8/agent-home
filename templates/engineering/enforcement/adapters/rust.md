# Rust adapter

Stage bodies for [`verify`](../../verify). Everything here ships with rustup.

```sh
stage_format() {
  cargo fmt --all --check
}

stage_lint() {
  cargo clippy --all-targets --all-features -- -D warnings
}

stage_types() {
  cargo check --all-targets
}

stage_test() {
  cargo test --all
}

stage_architecture() {
  skip "enforced by crate boundaries: see architecture-graph.md"
}
```

## Architecture

- The strongest boundary is a crate. In a workspace, a crate can only use what its
  `Cargo.toml` declares, so the compiler enforces the architecture graph's "May depend on"
  column. Keep the two in sync.
- Inside a crate, use `pub(crate)` and private modules to keep internals unreachable.
- If boundaries live inside one crate and need checking, replace the `skip` with a check
  such as `cargo modules` output compared against an allow-list, or a test.
