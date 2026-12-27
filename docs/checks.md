# Checks and configuration

See the [quick start](../README.md#quick-start) to install the checker.

| Rule | What it flags | What to review |
|---|---|---|
| `APP001` | A goroutine uses the startup context. | Can the goroutine outlive startup? |
| `APP002` | An HTTP handler calls `app.Get` or `app.MustGet`. | Can startup supply the dependency directly? |

Review findings before making this a required CI check. Both checks are enabled
by default. Pass `-app001=false` or `-app002=false` before `./...` to
disable an individual check.

## Local lifecycle packages

If the application keeps its lifecycle implementation in `internal/app`, run:

```sh
go vet -vettool="$(command -v go-contracts)" -lifecycle=internal/app ./...
```

The checker resolves `internal/...` relative to each analyzed package's
module. For module `example.com/product`, this selects exactly
`example.com/product/internal/app`. You can also supply a full import path.
The flag adds one package alongside the public `go-app` path. Use an exact
path, such as `internal/app`. Patterns such as `internal/app/...` and
relative paths such as `./internal/app` are invalid. A valid path that
matches no imports produces no local findings. Local copies
must retain the `WithOnStart`, `Get` or `MustGet` names for the corresponding
checks. Import aliases are fine.

## Reviewing findings

### APP001: Choose the context for the worker's lifetime

In this startup callback, `consume` can lose its context as soon as startup
finishes. The checker flags `go consume(ctx)`:

```go
func startConsumer(consume func(context.Context)) app.ComponentOption {
    return app.WithOnStart(func(ctx context.Context) error {
        go consume(ctx) // APP001
        return nil
    })
}
```

For a worker that should run until application shutdown, replace the launch
with these two lines:

```go
runtime := app.MustGet[app.RuntimeContext](ctx)
go consume(runtime.Context)
```

The worker must honor cancellation. Its owner should wait for it to exit
during shutdown. For startup-only work, keep the startup context and verify
that every return path waits for the goroutine. APP001 can flag safe cases
because it cannot verify those waits.

### APP002: Supply dependencies when building the handler

This handler assumes the application registry is available on every request:

```go
func greet(w http.ResponseWriter, r *http.Request) {
    greeting := app.MustGet[string](r.Context()) // APP002
    _, _ = io.WriteString(w, greeting)
}
```

Resolve the greeting at startup and capture it in the handler. Keep using
`r.Context()` for operations that should stop when the client disconnects.

```go
func registerGreeting(mux *http.ServeMux) app.ComponentOption {
    return app.WithOnStart(func(ctx context.Context) error {
        greeting := app.MustGet[string](ctx)
        mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
            _, _ = io.WriteString(w, greeting)
        })
        return nil
    })
}
```

### Analysis limits

APP001 examines direct `WithOnStart` registrations within one package. It
recognizes explicit type arguments and callback conversions. It follows
simple aliases and standard context constructors that propagate cancellation,
including `ctx, cancel := context.WithCancel(ctx)`. Indirect callbacks,
fields and other reassignments can hide
violations. APP002 checks direct registry calls in functions matching
`net/http` and Echo v4 handler signatures, even if no route uses them.
Neither check follows calls through arbitrary helper functions.

## Reporting a finding

For a [false positive or missed finding](https://github.com/scotthaleen/go-contracts/issues/new),
include the rule ID, a minimal Go example, the command and flags, the Go and
checker versions, and the expected and actual output. Remove sensitive data.

## Verify the analyzer

From the repository root, run `task check` to format, test, vet and build
`./go-contracts`. The tests compare diagnostics against `// want` comments in
[the fixtures](../testdata/cases). To see the diagnostics directly, run these
commands individually after building:

```sh
cd testdata
go vet -vettool=../go-contracts ./cases
go vet -vettool=../go-contracts -lifecycle=internal/app ./local ./other
```

Both vet commands should exit with a nonzero status. Expect nine findings
in `./cases`, two in `./local` and none in `./other`.
