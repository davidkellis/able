# Typed local storage versions

Unannotated straight-line locals can now change their value type without losing
native JVM storage. For example, `value := Problem {}; value = 11` previously
kept the first nominal slot and rejected the integer assignment. The unchanged
`06_11_truthiness_boolean_context` fixture now passes.

## Lowering

`local_versions.go` proves eligibility for unannotated declarations in a normal
function's root sequence. Incompatible subsequent assignments receive new typed
JVM slots. RHS inference and evaluation use the preceding binding; the new
binding becomes current only after the store. Nominal values use the existing
general nominal translation, preserving mutations through aliases. Numeric
literal adoption and callable-scheme invariance retain their existing rules.

Deferred reads, placeholder captures, conditional writes, compound writes and
typed targets exclude a binding. Inferred early-return paths also exclude it
until return inference records each edge's environment. Unreachable trailing
writes do not disable an earlier optimization. Generator-frame probes and global
initializers keep their existing paths.

Emission restores only declarations with actual versioned writes. Restoring every
eligible declaration would overwrite later whole-body storage optimizations for
unchanged locals. Whole-body scalar-array, UTF-8 snapshot and finite-callable
planning are skipped only in functions with actual type-changing versions,
because those analyses currently assume one storage type per name.

`emitAssign` moved into `emit_assignment.go` to keep files below 1,000 lines.
There is no interpreter fallback or erased field carrier for the new path.

This is a partial extension. Captured mutable cells, conditional joins, inferred
early returns and general heterogeneous callable reassignment still need wider
inference and native union/flow storage. Four independently expected probes pass
both Go references and remain rejected by the JVM; those rejections are recorded
as missing implementation, never as successful language behavior.

## Selected validation

The selected compiler is `/var/tmp/able-graal-local-versions-compiler4`, SHA-256
`81addac929eeb18b07c23f35c2861c01cd950493db44136e4a3a8d38e0fcc801`.
The closed-overlay rebuild has the same hash. The complete build-input closure
contains 6,440 files and the same two inherited deletions.

- The full JVM short suite passes in 453.489 seconds; scoped vet passes.
- Compatibility improves from 403/438 to 404/438. Every original fixture source
  and oracle is unchanged; only the truthiness fixture changes status.
- Fresh exact probes check the ordinary type changes, aliasing, assignment result,
  inferred tail result, explicit early-return result and numeric width in all
  three runtimes. The four unsupported cases remain explicit.
- All 73 checksum smokes pass: 146 excluded warmups and 730 timed checksums.
  The new local-version control adds five inputs; all preceding 174 are unchanged.
- Go production, interpreter/checker tests and shared fixtures are unchanged from
  the preceding shared-nominal checkpoint. Its full strict tree-walker/bytecode
  package checks are qualified by matching source hashes and the unchanged
  reference CLI. Fresh CLI probes supplement that retained evidence.
- The preceding root-wrapper performance-ledger failure is unresolved. Unicode
  was not rerun. Full normative review of 227 headings remains open.

## Performance disposition

An earlier compiler in this tranche (`compiler3`, hash beginning `3bf09b28`) ran
a preregistered, monitored 73-workload plan, stopping at its first ratio above
1.02. With no observed interference, the three completed rows measured:

| Workload | JVM / native Go |
| --- | ---: |
| `local_versions` | 0.975036 |
| `bool_array` | 0.672071 |
| `float_arithmetic` | 1.079905 |

The partial run is not an accepted full frontier and does not transfer to the
selected compiler. Each completed row retains five cohorts, 1,000 excluded
warmups and 100 timed samples per implementation. The float miss remains open.

A narrower-counter trial (`compiler5`, hash beginning `86df268e`) is unselected.
Its focused correctness checks pass. A four-row quiet pilot fails admission
without timing because unrelated Go builds remain active. A separate concurrent
diagnostic records all 60,000 warmup and 6,000 timed checksums correctly, but is
unranked. Its float ratio is 1.084733 versus Go and 0.910313 versus the preceding
JVM. Mixed scalars regress 2.8% in that same diagnostic.

Inspecting only `Program::$profileBody$run` initially missed the runtime's hidden
argument-specialized classes. The complete assembly review covers both hidden
variants: preceding/current code sizes are 1,248 bytes for plain and 1,880 for
paired, with the same conversion and bit-move counts. There is no demonstrated
elimination of checks or code-size reduction. Do not attribute the noisy timing
difference to the trial. Its source and binaries remain separate; its unfinished
broad checks were stopped by their owner before validating the selected source.

Further profiling must inspect the actually selected argument-specialized body
and preserve float cast NaN, infinity and endpoint behavior. The native Go float
assembly uses separate multiply/add instructions; fused arithmetic does not
explain this miss.

## Language follow-up

The maintainer confirmed that §7.6.1 remains literal: pipes do not supply an
implicit receiver for `#member`. The pipe-subject prototype remains unselected.
Correct both Go modes and their historical examples in the next tranche; retain
the JVM's rejection of `#member` in a parameterless function. See the separate
[fixture/spec audit](graalvm-fixture-spec-audit.md) for scheduler and invalid-input
distinctions. No spec or fixture oracle changed in this checkpoint.

Full v12 implementation and universal warmed 1.02 remain unmet. The archived
source manifest and evidence index are linked from the dated performance record.
