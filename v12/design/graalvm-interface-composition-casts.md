# GraalVM composed interface casts

Date: 2026-10-24
Status: correction to the partial interface-composition checkpoint

A statically proven explicit interface cast now uses the same composition and
captured receiver as an implicit upcast. The old checked-cast path compared the
nominal payload identity with the incoming interface identity and could reject
`Read T as View T` despite the visible `impl View T for Read T`.

The regression covers an explicit generic interface cast followed by exact
`Self` and a provided-interface call. Unproven casts retain the existing checked
payload path. The implementation is shared by all interfaces.

The compiler is `/var/tmp/ablegraal-v12-interface-composition-final2`, SHA256
`d5b72b814d1a03235451f1d0fe8c0dd538a470b2f8d689c54831834b60398431`.
The snapshot is `/var/tmp/able-graal-interface-composition-casts-final-source`.
Evidence uses `2026-10-24-graal-interface-composition-casts-`. The preceding
[composition checkpoint](graalvm-interface-composition.md) retains its original
binary, snapshot, benchmark ratios, and tests.

The full Go reference suites are reused from that checkpoint because none of
their source inputs changed. The final backend short suite passes in 24.181s. The full exec
corpus remains 122/296, with 153 compile errors, four mismatches, ten unverified
diagnostics, and seven unverified setup cases. No earlier pass regresses and no
compiler panics. The same 227 spec-heading review obligations remain.

Five alternating process cohorts retain ten warmups and ten samples per
implementation. All 1,600 warmup and 1,600 timed checksums match. Compilation,
launch, and warmup are excluded from sample time.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 0.97265 |
| array | 1.59729 |
| bool_array | 0.80592 |
| text_array | 1.15863 |
| wide_array | 1.58482 |
| wide_bool_array | 0.67965 |
| wide_text_array | 1.31229 |
| text | 0.34819 |
| float_arithmetic | 1.38505 |
| spawn_roundtrip | 0.21841 |
| spawn_yield | 0.71380 |
| spawn_handoff | 10.06056 |
| interface_values | 0.74115 |
| wide_integer | 0.16209 |
| wide_integer_division | 0.87609 |
| interface_composition | 0.03507 |

Ten rows meet 1.02 and six miss. The composition kernel is 0.03507 of its
idiomatic Go control, while blocking handoff is still 10.06056. This is kernel
evidence, not application parity. Virtual-thread allocation data remains
unavailable, not zero.

The preceding design's remaining work applies in full: general generic and
coherence rules, kernel/stdlib methods and externs, Index/IndexMut, Awaitable,
non-i64 dynamic interchange, diagnostics/setup, and representative application
parity. Full v12 and the universal 2% objective are unfulfilled. The repository
wrapper's historical evidence-ledger failure remains recorded and unchanged.
