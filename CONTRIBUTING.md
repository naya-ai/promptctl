# Contributing to promptctl

Thanks for your interest in contributing. PRs are welcome.

## Getting started

```bash
git clone https://github.com/naya-ai/promptctl.git
cd promptctl
go test ./...
go build -o bin/promptctl ./cmd/promptctl/
```

Requirements: Go 1.24 or later.

## Making changes

1. Open an issue for large or breaking changes before starting work.
2. Keep PRs focused — one feature or fix per pull request.
3. Add or update tests when behavior changes.
4. Run `go test ./...` and `go vet ./...` before opening a PR.

## Project layout

```
cmd/promptctl/     CLI entrypoint and e2e tests
internal/cli/      Commands and flag parsing
internal/db/       JSON store, locking, persistence
internal/prompt/   Diff and content helpers
```

## Releases

Maintainers tag releases as `v0.x.y` on `main`. Users install with:

```bash
go install github.com/naya-ai/promptctl/cmd/promptctl@latest
```

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
