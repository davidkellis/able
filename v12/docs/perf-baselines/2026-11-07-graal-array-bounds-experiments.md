# Withdrawn kernel bounds variants — complete pipe replay

Baseline is equivalent standalone handwritten native Go, never Able-to-Go output.
The actual selected compiler remains 07ba062680286e645d1d6dee8e59d0aef7500b79c48be0ea5c9ac5e3026818a9.

| Excluded JVM warmups | Current compiler / Go | Prototype / Go | Current clean JIT windows | Prototype clean JIT windows | Qualified |
| ---: | ---: | ---: | --- | --- | --- |
| 40000 | 3.565505 | 3.343717 | 4/5 | 3/5 | No |
| 80000 | 3.330562 | 3.206498 | 5/5 | 5/5 | No |

These rows use two distinct prototypes. The second trial/current paired
descriptive interval is 0.898165–1.027589; the apparent 3.73% mean improvement
is uncertain. Neither variant is shipped. All 1201000 warmup and 30000 measured
checksums pass, with all five cohorts retained. Warmup, raw streams, JIT XML,
native Go ELFs and Graal JARs are preserved. Both sizes keep 65536 bytes/checksum
8189175; sources are unchanged. Normal host activity is permitted.

All 561 baseline class instances exactly match the audited application's
classes without normalization. The second row refreshes the actual compiler's
pipe miss; it does not qualify other workloads or either prototype. The separate
counting-channel diagnostic reports one complete write per payload in all ten
runs, so repeated partial-write slicing is not observed there.

[Design, validation and next steps](../../design/graalvm-array-bounds-experiments.md).
