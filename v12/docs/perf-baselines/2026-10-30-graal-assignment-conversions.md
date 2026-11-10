# Converted assignment values

Session started 2026-10-30; final checker validation updated 2026-10-31.

The selected implementation follows the maintainer's post-conversion rule.
`x: i64 := 0; r := (x = 13_i32)` produces two i64 values; the source literal
keeps its i32 annotation. Typed guards precede destination conversion and do not
replace the declared destination type. Destructuring returns its original RHS.
Sections 5.3, 6.1.1 and 14.1.1 state the rule.

Compiler SHA-256:
`b03b26486a04a41565796af89aa3b7b7d4bf278bb78b8b5cde79d84db227953b`.
Reference SHA-256:
`6f1f1ef32a1eb0994e6bf77f504c0f4a41e74a26757084b1f66dfc838aa4f71c`.
Spec SHA-256:
`ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.

Both full strict Go interpreter suites pass in 209.952s/208.642s; full JVM
short passes in 483.380s. Complete runtime/checker/parser/AST packages, scoped
vet, focused short AOT Result/destructuring controls, architecture checks and
the evidence-ledger check pass. The earlier binding-metadata race pass retains
identical runtime inputs. Compiler/reference rebuilds match; the preceding
location artifacts also reproduce after masking later Go files.

Fresh compatibility is 412/445: nine compile errors, three output mismatches,
ten diagnostic cases and eleven setup cases remain. All preceding 442 fixture
source inventories, oracles and statuses are unchanged. The three new shared
fixtures pass. Fourteen additional sources pass on all three runtimes, for
14 JVM and 28 strict Go executions. Tests use narrow-first guards, actual
integer suffixes, interface identity and an arithmetic overflow boundary.
All 227 numbered normative sections still need complete review.

All 73 checksum workloads pass with 179 unchanged benchmark inputs and 146
warmup/730 sample checksums. These are checksum smokes. Candidate 7 completes a quiet 73-row timing window: 66 means are within 1.02,
with seven misses retained. All 730,000 warmup and 122,000 timed checksums match.
Three workloads show sample movement; JIT phase review is not recorded in that
window. These timings remain unqualified. Candidate 9 then corrects serial-union
annotation ownership; no earlier timing score transfers to this final compiler. The
native-Go <=1.02 goal remains open, and preceding scores do not transfer.

The root wrapper still fails its historical native-tier design spec fingerprint
(expected `2dbcd78914900066394fb363ecd9a66182504a056aa7e1834b0c510b04c411c1`).
No historical fingerprint was advanced. The evidence ledger retains 23
invalidated closures and zero current closures.

The archive retains selected and intermediate source closures, binaries,
positive/negative controls, raw reports, 543 stdlib/kernel/configuration inputs,
and slower floating prototypes. The initial stderr environment error, failed
expectations, prematurely stopped own checks and plan-identity correction remain
explicit records. The canonical external stdlib working tree is captured by
content; no stdlib source is changed.

[Implementation and next work](../../design/graalvm-assignment-conversions.md),
[source manifest](2026-10-30-graal-assignment-conversions-source-manifest.json).
Seven preceding timing misses are float arithmetic (1.056823x Go), large
boolean arrays (1.072412x), task handoff (1.220933x), recursive quicksort
(1.210848x), canonical ratio arithmetic (1.022363x), nullable dynamic fields
(1.477705x) and dynamic interface adapters (1.069450x). Preserve them all.

Full v12 conformance, the repository gate and universal warmed native speed
remain unmet.
