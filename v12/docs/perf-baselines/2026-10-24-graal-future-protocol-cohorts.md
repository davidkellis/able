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
| arithmetic | 2.6747 | 2.6206 | 0.97975 | pass |
| array | 1.3907 | 2.2577 | 1.62341 | MISS |
| bool_array | 3.5844 | 2.8643 | 0.79910 | pass |
| text_array | 3.1433 | 3.6330 | 1.15576 | MISS |
| wide_array | 5.5289 | 8.7040 | 1.57425 | MISS |
| wide_bool_array | 2.0050 | 1.4012 | 0.69886 | pass |
| wide_text_array | 3.4869 | 4.7337 | 1.35757 | MISS |
| text | 10.8741 | 3.5443 | 0.32593 | pass |
| float_arithmetic | 1.1456 | 1.5911 | 1.38888 | MISS |
| spawn_roundtrip | 3.5443 | 0.7668 | 0.21635 | pass |
| spawn_yield | 4.3676 | 3.2195 | 0.73714 | pass |
| spawn_handoff | 4.1384 | 41.1427 | 9.94169 | MISS |

The pure and contextual bounded task lanes run only closed, primitive, bounded
bodies in a permitted child-first schedule. The yielding lane installs/restores
its private task context. Both retain terminal Future publication and failure
memoization without creating independently runnable work. Captured, blocking,
effectful, recursive, and unbounded tasks retain virtual-thread execution. The
blocking handoff forces actual scheduling and remains a 9.942x miss.

Virtual-thread allocation counters are unavailable (-1/null), not zero.
Six array/float/handoff misses remain; no aggregate score removes them.

A separate A/B uses the checked pre-optimization compiler and the eager build.
It retains 450 warmup and 450 timed checksums across Go/before/current. The
control runtime source was recovered by reversing the recorded patch and its
exact bytes verified inside the preserved Go compiler binary. The final build
adds canonical FutureError shadowing and reachable-branch stack corrections after that A/B; the full
twelve-row table above uses the final build and matching conformance hash.

| Workload | Before / Go | Eager / Go | Eager / before |
|---|---:|---:|---:|
| spawn_roundtrip | 0.24075 | 0.22160 | 0.92048 |
| spawn_yield | 2.86416 | 0.73338 | 0.25606 |
| spawn_handoff | 10.19497 | 10.37898 | 1.01805 |

Conformance is 108/290 with all previous 95 passes retained and no compiler panics.
Three result fixtures now return Error values rather than catch raise through or,
as required by spec 11.3; expected outputs are unchanged and both Go interpreters pass. Three serial-order
fixtures and the preceding ensure-error diagnostic mismatch remain recorded.
Source scope, tests, limitations, and next work are documented in
`../../design/graalvm-future-protocol.md`.
