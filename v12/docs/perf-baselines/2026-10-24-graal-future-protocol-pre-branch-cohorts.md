# Warmed typed-Future and kernel measurements

Date: 2026-10-24

Six of twelve rows exceed 1.02 native Go time. These are dynamic-call kernels,
not representative application parity or full v12 conformance.

Five independent alternating cohorts run ten warmups followed by ten timed
samples per implementation. All 1,200 warmup and 1,200 timed checksums match
independent expected values. Timed scope excludes source compilation, first
definition, process startup, and recorded warmups. JSON retains exact flags,
CPU affinity, toolchains, hashes, raw samples, install times, and process means.

| Workload | Go ms | JVM ms | JVM / Go | <=1.02 |
|---|---:|---:|---:|:---:|
| arithmetic | 2.6211 | 2.5896 | 0.98797 | pass |
| array | 1.3710 | 2.2826 | 1.66487 | MISS |
| bool_array | 3.5855 | 2.8593 | 0.79748 | pass |
| text_array | 3.1525 | 3.6643 | 1.16234 | MISS |
| wide_array | 5.6653 | 9.3108 | 1.64347 | MISS |
| wide_bool_array | 2.0078 | 1.3878 | 0.69121 | pass |
| wide_text_array | 3.5301 | 4.6661 | 1.32180 | MISS |
| text | 11.0435 | 3.5571 | 0.32210 | pass |
| float_arithmetic | 1.1473 | 1.6345 | 1.42473 | MISS |
| spawn_roundtrip | 3.5654 | 0.7920 | 0.22214 | pass |
| spawn_yield | 4.4305 | 3.2536 | 0.73437 | pass |
| spawn_handoff | 4.1604 | 40.7061 | 9.78427 | MISS |

The pure and contextual bounded task lanes run only closed, primitive, bounded
bodies in a permitted child-first schedule. The yielding lane installs/restores
its private task context. Both retain terminal Future publication and failure
memoization without creating independently runnable work. Captured, blocking,
effectful, recursive, and unbounded tasks retain virtual-thread execution. The
blocking handoff forces actual scheduling and remains a 9.784x miss.

Virtual-thread allocation counters are unavailable (-1/null), not zero.
Six array/float/handoff misses remain; no aggregate score removes them.

A separate A/B uses the checked pre-optimization compiler and the eager build.
It retains 450 warmup and 450 timed checksums across Go/before/current. The
control runtime source was recovered by reversing the recorded patch and its
exact bytes verified inside the preserved Go compiler binary. The final build
adds a canonical FutureError shadowing correction after that A/B; the full
twelve-row table above uses the final build and matching conformance hash.

| Workload | Before / Go | Eager / Go | Eager / before |
|---|---:|---:|---:|
| spawn_roundtrip | 0.24075 | 0.22160 | 0.92048 |
| spawn_yield | 2.86416 | 0.73338 | 0.25606 |
| spawn_handoff | 10.19497 | 10.37898 | 1.01805 |

Conformance is 105/290 with all previous 95 passes retained. Three serial-order
fixtures and the preceding ensure-error diagnostic mismatch remain recorded.
Source scope, tests, limitations, and next work are documented in
`../../design/graalvm-future-protocol.md`.
