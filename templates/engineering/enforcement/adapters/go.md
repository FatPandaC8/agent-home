# Go adapter

Stage bodies for [`verify`](../../verify). Only `staticcheck` and `go-arch-lint` need installing.

```sh
stage_format() {
  files=$(gofmt -l .)
  [ -z "$files" ] || { printf 'not gofmt-ed:\n%s\n' "$files"; exit 1; }
}

stage_lint() {
  go vet ./...
  staticcheck ./...        # or: golangci-lint run
}

stage_types() {
  go build ./...
}

stage_test() {
  go test ./...
}

stage_architecture() {
  go-arch-lint check       # rules in .go-arch-lint.yml
}
```

## Architecture

- Prefer compile-time boundaries first: code under `internal/` cannot be imported from outside
  its parent, so put each private layer there.
- For boundaries between packages that can see each other, `.go-arch-lint.yml` declares
  components and their allowed `mayDependOn` lists. Mirror the architecture graph's
  "May depend on" column exactly.
- With no extra tooling, a test that runs `go list -deps` per package and asserts forbidden
  imports is a workable fallback.
