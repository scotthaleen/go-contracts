# go-contracts

`go-contracts` checks whether Go code follows the rules your team sets for application development. It runs through `go vet`, locally or in CI, with no runtime dependencies.

The first checks cover application lifecycle and dependency access. They work with [go-app](https://github.com/scotthaleen/go-app) and compatible local implementations.

## Quick start

Install with Go 1.26.4 or later:

```sh
go install github.com/scotthaleen/go-contracts@v0.1.0
```

With `go-contracts` on your `PATH`, run both commands from your Go module:

```sh
go vet ./...
go vet -vettool="$(command -v go-contracts)" ./...
```

Keep the standard `go vet` step. The custom tool runs its own checks.

If your lifecycle package lives in `internal/app`, use this for the second command:

```sh
go vet -vettool="$(command -v go-contracts)" -lifecycle=internal/app ./...
```

See [Checks and configuration](docs/checks.md) for examples, rule settings, and analysis limits.
