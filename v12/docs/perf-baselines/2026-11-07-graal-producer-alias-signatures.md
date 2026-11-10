# Producer-private alias signatures — native Go replay

Compiler SHA-256:
`a286bd62042d56f2615b5549ffd50743c3df32858a97d5e22813d29705e7568a`.
Source manifest: `/var/tmp/able-graal-producer-alias-rm_v7ble/source1.json`.
The baseline is standalone handwritten native Go, compiled by ordinary
`go build`. Able-to-Go output is not used for timing.

| Workload | Native Go mean (ns) | Graal mean (ns) | Graal / Go | Upper descriptive 95% interval | Timed JIT windows clean | <=1.02x qualified |
| --- | ---: | ---: | ---: | ---: | --- | --- |
| Runtime-defined consumer, imported default and original private helper with aliased scalar signature | 719,458 | 549,664 | 0.763997 | 0.921892 | Yes, 5/5 | Yes |

The helper uses transparent `Count = i64` and `Identity T = T` aliases.
The native Go counter/helper arithmetic is unchanged from the producer-UFCS
reference; only the cold accepted workload-name argument changes. Both run
one million iterations and validate the independent wrapping checksum
500000500000000000. No runtime alias identity or per-container fast path is added.

All five alternating process cohorts are retained. Each has 40,000 excluded
JVM warmups, 100 excluded Go warmups and 1,000 measured samples per implementation.
The paired cohort ratios are 0.901664, 0.804604, 0.740984, 0.823657 and 0.574008.
The descriptive interval is 0.616075–0.921892. All 200,500 warmup and 10,000
measured checksums pass. Every timed JIT window is clean, including recursively
reviewed compilation spans, and active guest methods are verified.

The recorded CPU affinity is CPU 0; JVM processor count and native Go
`GOMAXPROCS` are one. Actual benchmark Java runs the SDK binary with explicit
`-Xbatch -Xms128m -Xmx512m` flags inside the verified 3 GiB/zero-swap scope.
Compiler/test Java wrappers use their own limits. Normal background host
activity is permitted. Compilation, launch, installation and initial warmup
are outside steady-state sample clocks and retain their separate records.

Raw records, JIT XML, native Go source/ELF, Graal JAR and phase reviews are under
`/var/tmp/able-graal-producer-alias-rm_v7ble/qualification-alias1` and its
retained scratch directory. `native-artifacts1.json` independently verifies
the reference normalization and artifact identities. No cohorts are discarded.

This qualifies one dynamic-call workload. It does not estimate alias overhead
from historical timing differences, refresh the earlier buffered-channel
qualification or close the rendezvous/pipe application misses. Full v12 and
application-wide <=1.02x acceptance remain incomplete.

[Implementation and remaining gaps](../../design/graalvm-producer-alias-signatures.md).
