# Result values in arguments and returns

The strict Go checker now accepts valid success/Error alternatives in `!T`
arguments, overload selection and explicit or tail returns. For example,
`accept(task.value())` and `fn relay()->!i32 { task.value() }` previously rejected
`i32 | FutureError`, although every alternative belongs to `!i32`.
A concrete user Error implementation passed as an argument had the same gap.
The JVM already accepted these cases.

## Checking rule

The shared expected-context checker recognizes the existing representation of
`!T`. `result_expected_type.go` checks every source union alternative: each must
fit the success type or have an Error implementation. It handles aliases,
instantiated nominal unions, nested Result shapes and nullable success types.
The rule comes from the `!T` syntax contract; it adds no named-container lowering
or runtime fast path.

Ordinary calls, overloaded calls and return checking use that same contextual
judgment. Exact matches keep the existing overload preference over conversions.
The checks retain Array/callable invariance and reject incompatible success
alternatives, even when another alternative is an Error. A type name ending in
Error is not proof. Both legacy return fallbacks that accepted that suffix
after a failed implementation proof have been removed. Builtin implementation proofs are
registered during module checking; standalone unit checks must initialize that
context before testing FutureError.

The shared fixture covers a user Error, Future successes/failure, direct and
indirect calls, overload selection and explicit/tail returns. It changes no
existing fixture source or expected result. The AST and specification are
unchanged.

## Fresh validation

- Both complete strict Go interpreter suites pass: 131.037s and 130.533s.
- Complete checker/parser/AST suites pass (0.110s/0.228s/0.002s); scoped vet passes.
- The full JVM short suite passes in 361.181s; focused shared/negative JVM checks
  pass (0.108s).
- A fresh compatibility run reports 409/442. Every prior 441 source/oracle hash
  and status is unchanged; only the new fixture adds a pass.
- Eight isolated sources meet all 24 current runtime checks. The preceding Go
  references retain their rejected valid arguments/returns alongside corrected
  results. Annotated binding remains valid and a wrong success remains rejected.
- All 73 checksum smokes pass: 146 excluded warmup and 730 timed checksums.
  All 179 benchmark inputs are unchanged. These short runs establish checksums,
  not sustained native-speed performance.
- The compiler and reference closed-overlay rebuilds match their selected
  artifacts. The complete closure contains 6,467 inputs and the two inherited
  deletions. No canonical stdlib source changed.

The selected compiler SHA-256 is
`bf4526f73d56a2459edaa12d7b2bae873e23771f96e0bb70c0458f14c766f7e6`;
the reference SHA-256 is
`f6057b1cb20c253740df2714a49b841972854b47c64100008df73ff279f1e66b`.
Both source prototypes, the intermediate candidate, the expected failing
negative controls and all later checks remain in the evidence archive. Focused
short AOT Result checks pass (0.436s).

Initial broad runs exhausted the user quota on tmpfs-backed `/tmp`. Retained
logs distinguish those environment failures from semantic failures. Final Go
and JVM runs use disk-backed Go and Java temporary directories. The test Java
selector honors `ABLEGRAAL_JAVA`; the retained wrapper selects the same JDK
with `java.io.tmpdir` moved to disk. This changes no production compiler code.

The root wrapper still stops at the historical native hot tier design's stale
spec fingerprint. Its historical census/input and opcode checks pass. The
selector remains current with all 23 historical closures invalidated. No timing
window was attempted for this artifact; the preceding selected window failed
quiet admission with zero measured rows.

## Remaining work

Captured/conditional heterogeneous storage, first-use generic interface
slots/proofs, nominal representation conversion, namespace publication/lifetime
and the 227-heading review remain open. The full v12, repository and universal
warmed 1.02 gates remain unmet. Measure/profile the remaining native-speed gaps
without transferring any earlier scores.

See the [dated record](../docs/perf-baselines/2026-10-30-graal-result-value-contexts.md)
for the source and evidence manifest.
