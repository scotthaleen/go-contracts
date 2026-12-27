# go-contracts

`go-contracts` brings application-level checks to `go vet`. Run it locally or in CI without adding dependencies to your application.

The current checks cover lifecycle and dependency access in applications built with [go-app](https://github.com/scotthaleen/go-app) or a compatible local implementation.

## Quick start

Install with Go 1.26.4 or later:

```sh
go install \
  github.com/scotthaleen/go-contracts@v0.1.0
```

With `go-contracts` on your `PATH`, run the standard checks and the application checks from your Go module:

```sh
checker=$(command -v go-contracts)
go vet ./...
go vet -vettool="$checker" ./...
```

If your lifecycle package lives in `internal/app`, add the `-lifecycle` flag:

```sh
go vet -vettool="$checker" \
  -lifecycle=internal/app ./...
```

See [Checks and configuration](docs/checks.md) for examples, rule settings, and analysis limits.
