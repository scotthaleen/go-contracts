---
name: go-contracts
description: Run go-contracts with go vet and review startup context and HTTP dependency findings in Go applications.
---

# Go contracts

Use the application's selected Go toolchain. Follow the [README](README.md)
for installation. Keep `go vet ./...` and the custom vet invocation separate.

1. Identify the lifecycle package from imports and startup registration.
   The public `github.com/scotthaleen/go-app` path is built in.
2. Run `go vet -vettool="$(command -v go-contracts)" ./...` from the application module.
   For a local copy, add `-lifecycle=internal/app` or its actual full import
   path before `./...`. Check that it uses `WithOnStart`, `Get` or `MustGet`.
3. For APP001, inspect every return path. Startup work may use the startup
   context if joined before return. For longer work, resolve the runtime
   context before launching and retain a shutdown path.
4. For APP002, resolve dependencies during startup and pass them into the
   handler. Preserve request cancellation for per-request work.
5. Run both vet commands and relevant tests after any fix. Report unresolved
   findings and limitations. A clean scan covers only the patterns described
   in [Checks and configuration](docs/checks.md).
