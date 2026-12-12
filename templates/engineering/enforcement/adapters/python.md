# Python adapter

Stage bodies for [`verify`](../../verify), assuming [uv](https://docs.astral.sh/uv/) runs the tools.
If you don't use uv, drop the `uv run` prefix and install the tools in your environment.

```sh
stage_format() {
  uv run ruff format --check .
}

stage_lint() {
  uv run ruff check .
}

stage_types() {
  uv run mypy .            # or: uv run pyright
}

stage_test() {
  uv run pytest -q
}

stage_architecture() {
  uv run lint-imports      # import-linter, contracts in .importlinter
}
```

## Configuration

- `pyproject.toml`: `[tool.ruff]` with `lint.select = ["E", "F", "B", "UP", "I"]` as a baseline,
  and `[tool.mypy]` with `strict = true` for new code. Tighten older code module by module.
- `.importlinter`: one contract per row of the architecture graph's "May depend on" column.
  For example, a `layers` contract listing layers from highest to lowest:

```ini
[importlinter]
root_package = myapp

[importlinter:contract:layers]
name = Layers follow architecture-graph.md
type = layers
layers =
    myapp.api
    myapp.services
    myapp.domain
```
