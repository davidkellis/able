# Archived: the legacy Go compiler

Archived 2026-11-13 by maintainer decision. It is kept for reference; nobody
works on it, and nothing builds or tests it. The Graal compiler
(`v12/interpreters/go/pkg/graal`, `able build`) replaces it, and the Go
interpreters stay the reference implementation.

Last working commit: `5d8cca93` on `graal-compiler`. At that commit the code
lived at:

| Archived path | Original path |
| :-- | :-- |
| `pkg/compiler` | `v12/interpreters/go/pkg/compiler` |
| `cmd/ablec` | `v12/interpreters/go/cmd/ablec` |
| `cmd/able-generated-boundary-census` | `v12/interpreters/go/cmd/able-generated-boundary-census` |
| `cmd/able/*` | `v12/interpreters/go/cmd/able/` (`able build --target go`, `able test --compiled`, `able cache compiled-tests`) |
| `scripts/*` | `v12/` (the compiler test matrix and `bench_compiler_*`/`bench_compiled_*` evidence scripts) |

`cmd/able/build.go` here is the pre-archive `able build`, with the Go target;
the live CLI's version keeps only the JVM target. The archived `cmd/able`
tests use helpers that were removed from the live CLI tests.

This directory is outside the Go module, so the code does not compile from
here. To run it, check out the last working commit:

```sh
git worktree add --detach /tmp/go-compiler 5d8cca93
cd /tmp/go-compiler/v12/interpreters/go && go build ./cmd/ablec
```

Known state when archived: building a program that imports the stdlib needs
more than 2 GB; `ExitStatus` is not consulted without an interpreter; rescuing
a standard error by type pattern does not work; `go test ./pkg/compiler`
needs more than 3 GiB.

Graal tests that compared their output with this compiler now compare with
the Go interpreter (`pkg/graal/reference_interpreter_test.go`).
