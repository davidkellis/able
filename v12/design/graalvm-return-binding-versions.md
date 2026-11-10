# Local binding versions at early returns

An inferred function can return one local value before a later assignment
changes that local's type. The compiler now retains the binding version visible
at each explicit return, matching §§5.3.1 and 7.1.1 without widening ordinary
straight-line locals to an erased carrier.

For example, `x := Problem {}; if failed { return x }; x = 11; x` must infer
both the earlier Error and the later integer. Previously local version planning
excluded this case because return inference read every return expression using
the final binding environment.

## Implementation

The existing local version eligibility proof still excludes deferred captures,
conditional writes, typed targets and compound writes. It no longer excludes
an otherwise eligible local solely because an inferred return precedes a write.

During scanning, `local_return_versions.go` records visible eligible bindings
at each return. When return inference revisits that edge, it temporarily restores
those versions, preserving unrelated pattern and handler bindings. It restores
the final environment afterwards so tail inference sees the final versions.
Emission retains the preceding typed-slot machinery and commits each new version
only after its RHS is evaluated and stored. Callable scheme rules are unchanged.

The new regression covers Error/integer and String/integer branches, multiple
successive versions, generic substitutions, returns inside loops, returned
lambdas and integer width. An independent recursive probe also agrees with both
Go modes. Three existing captured/conditional probes remain rejected by the JVM;
they are missing implementation, not accepted language behavior.

## Repository evidence repairs

The July 31 static-boundary census referenced a frontier subsequently replaced
in place. Its exact original bytes were recovered from commit
`f1c8a926`, verified against the original recorded SHA-256, and retained in
`2026-07-31-static-boundary-census-frontier-input.json`. The integrity test now
reads that historical input; the original report and current frontier are
unchanged. A provenance sidecar records both identities. This repairs historical
replay and makes no current-code performance claim.

The opcode census also omitted `PrepareFieldCall`, introduced by the existing
callee-before-arguments correction. That operation snapshots the selected
callable and receiver, so it belongs to required call semantics. The inventory
now contains 145 opcodes, 139 semantic and six transport operations. Original
profile counts and budget thresholds are unchanged. The coverage checks pass.

The repository wrapper proceeds past both checks, then stops at the native hot
tier design's stale spec fingerprint (`2dbcd789…` versus the current `6c9e40e3…`).
Do not change that fingerprint without reviewing the underlying design evidence.
The complete repository gate remains unpassed.

## Validation and continuation

The complete JVM short suite passes in 502.597 seconds; focused checks pass in
3.326 seconds and scoped vet passes. A fresh 440-fixture comparison reports
407 passes, with all source/oracle hashes and all prior statuses unchanged.
All 73 checksum smokes pass: 146 excluded warmup and 730 timed checksums, with
all 179 benchmark inputs unchanged. These short smokes are correctness checks.

The six exact sources agree in both Go modes. The JVM passes the ordinary,
early-return and composite return-edge cases; its captured, placeholder-captured
and conditional-write cases remain unsupported. The independent recursive source
returns `47` and `stop` in all three runtimes. The prior compiler's rejected
return cases are retained alongside the corrected results.

The selected compiler and closed-overlay rebuild have SHA-256
`abee152d0b2cc8be8106f1e52d6068d3012ae89e7c3c3e4e4701c971fb935bc9`.
The build closure contains 6,456 inputs and the same two inherited deletions.
Root evidence-tool changes and the recovered frontier are retained separately
with the selected source/documentation bundle.

The Go reference artifact and 3,693 interpreter/checker/parser/fixture/module
inputs are unchanged from the parameter-storage checkpoint. Its full strict Go
checks retain that qualification; exact fresh CLI probes supplement them.

Continue with general captured mutable storage and conditional joins, first-use
generic interface slots/proofs, distinct nominal representation conversion and
namespace publication/lifetime. The 227-heading normative review remains open.
No new performance window has been attempted for this selected compiler.
Full v12 conformance and warmed execution within 2% of native Go remain unmet.

The dated [record](../docs/perf-baselines/2026-10-30-graal-return-binding-versions.md)
links the archived source and evidence manifest.
