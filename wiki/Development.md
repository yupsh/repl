# Development

## Prerequisites

- Go 1.26+

## Build & run

```bash
cd repl
go build -o yupsh ./cmd/yupsh
./yupsh
```

## Quality gate

`make check` MUST pass before each commit:

```bash
make check
```

The tests cover 100% of the statements of each `internal` package. The integration tests cover `cmd/yupsh`.

## Integration tests

The integration tests build `yupsh` and give it scripts. They check what the shell does: pipelines, expansion, files, quotes and errors. They do not check the programs, because each program has its own tests.

The build tag `integration` keeps them out of `make check`:

```bash
make integration          # or: go test -tags integration ./...
```

If you change what the shell does, change its test too.

## Contributing

1. Branch from `main`.
2. Make the change; keep every `internal/...` package at 100% coverage and within the gate.
3. If you add or change a user-facing capability, add or update its black-box case in `integration_test.go`.
4. Run `make check` **and** `make integration` — both green.
5. Open a PR with a clear description.

When reporting an issue, include the `version` output, your Go version, OS, and steps to reproduce.
