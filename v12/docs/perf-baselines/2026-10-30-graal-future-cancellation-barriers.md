# Future cancellation barriers — 2026-10-30

A new shared fixture verifies cancellation observation with channel barriers and
cleanup, repeated terminal results and cancellation after resolution. The old
scheduling oracles are unchanged. Full strict Go suites pass (130.392s/129.619s),
targeted race/vet/coverage checks pass, and the JVM fixture passes repeatedly.
The compiler is byte-identical to the preceding selected artifact. Its full JVM
suite and 73 checksum smokes retain that qualification; a new fixture executed
20 times extends compatibility to 408/441 using 440 unchanged prior inputs.
The full matrix was not rerun.

The fresh 73-workload comparison fails quiet admission without measurements.
The repository gate and full v12/native-speed goals remain unmet. Isolated
strict Go `!T` argument/return mismatches are retained for the next correction.

See [design and continuation](../../design/graalvm-future-cancellation-barriers.md),
[source manifest](2026-10-30-graal-future-cancellation-barriers-source-manifest.json)
and [evidence index](2026-10-30-graal-future-cancellation-barriers-evidence-index.json).
