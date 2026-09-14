# Semantic bytecode program-argument snapshot feasibility authorized

Date: 2026-08-17

Decision: authorize the bounded live implementation. This tranche changed no
production runtime, CLI, compiler, stdlib, language, dependency, nominal
lowering, benchmark behavior, or WASM code.

## Result

One general semantic ownership rule covers all eight projected applications.
Every image contains one reachable call from canonical `os.args()` to the same
zero-arity builtin, `__able_os_args/0`, at `able-stdlib/src/os.able:84`. All
eight currently reach the identical executor rejection. Seven launch with an
empty CLI argument list; `versioned_telemetry_pipeline` launches with
`--short`, so the same snapshot also covers the separate CLI selection gate.

The exact eight-row inventory encoded to 2,924 bytes and repeated three times
at SHA-256
`05ed879fb59ae61a0c75c2cd8391e143e5c3a785e702fa2c5b791aaedbaa7918`.
It contains eight applications with calls, one with explicit arguments, one
with both boundaries, eight reachable calls, and one distinct caller shape.

## Ownership proof

The test-owned model copies and freezes the host argument slice before
selection. It constructs each argument directly as a semantic String and
keeps those immutable String cells in one pinned executor-owned root. Every
`__able_os_args/0` call constructs a new semantic Array whose elements refer
to those String cells. This preserves the legacy observable rule that repeated
reads have different mutable Array identities while safely sharing only
immutable String values.

The model covers empty and non-empty launches, spaces, Unicode, empty strings,
and invalid UTF-8 bytes. Its five-argument deterministic encoding is 80 bytes
at SHA-256
`1de9b2079b9b206b998df437793a1fcc41fb7d54ca034d3a8668b3821ddcbd07`.
It rejects missing, corrupt, mutated, closed, wrong-tag, and wrong-layout
state. Mutation of one returned Array does not affect another. Collection
keeps templates alive while pinned, transfers reachability to frame roots,
and releases both Arrays and all Strings after the last owner closes.

Selection is decided before execution. A valid empty or non-empty snapshot
may select semantic execution once executor preparation succeeds. A rejected
preflight may still start a fresh legacy run, but an error after semantic
execution starts is a program error and may never fall back.

## Verification

- The combined real inventory and ownership/selection model passed three
  times in 9.612 seconds.
- The complete `internal/semanticruntime` package passed in 29.395 seconds.
- Every individual gate remained below one minute.
- The proof files are
  `program_argument_snapshot_inventory_test.go` and
  `program_argument_snapshot_model_test.go`; both remain below 1,000 lines.

## Authorized live tranche

Freeze a copied argument snapshot for every semantic attempt, including the
empty case, before CLI selection. Do not include launch arguments in the
program-image cache key because they do not change the image. After successful
executor preparation, attach directly allocated semantic String templates to
an executor-owned pinned root. Resolve only the general language kernel call
`__able_os_args/0`; each invocation returns a newly allocated semantic Array
over the immutable String cells. Close the pinned owner exactly once during
executor cleanup and retain frame reachability normally.

Only after that executor support is available may the CLI remove the current
non-empty-argument selection rejection. The path must not create
`runtime.Value`, import legacy interpreter/runtime ownership, fall back after
execution starts, add a nominal/container special case, or alter the stdlib.

Live acceptance requires focused empty/non-empty/repeated-read/mutation/
lifetime/malformed-input tests, selection and no-fallback guards, three
identical eight-application admission inventories, and three executions per
newly admitted application with exact verifier output and complete root/heap/
host cleanup. Performance A/B is due for newly selected sustained applications
after correctness and selection are established.
