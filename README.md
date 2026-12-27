# go-contracts

Check Go application lifecycle and dependency access with `go vet`. The tool
runs separately from the application. It requires Go 1.26.4 or later.

Install with the same Go toolchain you use for `go vet`:

```sh
go install github.com/scotthaleen/go-contracts@v0.1.0
bindir="$(go env GOBIN)"
checker="${bindir:-$(go env GOPATH)/bin}/go-contracts"
```

In the same shell, change to the application module and run both checks:

```sh
go vet ./...
go vet -vettool="$checker" ./...
```

`-vettool` replaces the standard vet checks for that invocation. Review
findings before making this a required CI check. Both checks are enabled
by default. Pass `-app001=false` or `-app002=false` before `./...` to
disable an individual check.

## Local lifecycle packages

If the application keeps its lifecycle implementation in `internal/app`, run:

```sh
go vet -vettool="$checker" -lifecycle=internal/app ./...
```

The checker resolves `internal/...` relative to each analyzed package's
module. For module `example.com/product`, this selects exactly
`example.com/product/internal/app`. You can also supply a full import path.
The flag adds one package alongside the public `go-app` path. Local copies
must retain the `WithOnStart`, `Get` or `MustGet` names for the corresponding
checks. Import aliases are fine.

## Findings

- **APP001** flags startup context arguments and captures in `go` statements
  inside callbacks registered directly with `app.WithOnStart`. It follows
  simple aliases and standard context constructors that inherit cancellation.
  For application-lifetime work, resolve `app.RuntimeContext` before launching.
  For startup-only work, confirm all paths wait for completion. The analyzer
  can flag joined goroutines because it does not verify waits.
- **APP002** flags direct `app.Get` and `app.MustGet` calls in functions
  matching `net/http` or Echo v4 handler signatures. Resolve dependencies
  during startup and pass them to the handler. The check uses signatures
  without verifying route registration.

Analysis stays within a package. Indirect callbacks, helper functions, fields
and reassigned context variables can hide violations.

## Verify the analyzer

From the repository root, run `task check` to format, test, vet and build
`./go-contracts`. The tests compare diagnostics
against `// want` comments in `testdata/cases`. Running the checker directly
on `./cases` should exit unsuccessfully with nine findings. In `testdata`,
checking `./local ./other` with `-lifecycle=internal/app` should produce two
findings in `./local` and none in `./other`.
