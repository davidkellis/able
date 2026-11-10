# GraalVM indexed assignment measurements — 2026-11-04

Selected compiler:
`dd6f4df6c01f8701f19dc7a9314cfbb7dd2f49322cb41f72695cf916c06af3af`.
Cold frozen rebuild matches. Raw evidence:
`/var/tmp/able-graal-indexed-stores-d_rzs3t6`.
JDK 25.0.4-graal / Go 1.26.5; normal host activity is allowed.

| Selected compiler/window | Able / Go mean | Cohorts ≤1.02 | Interval upper | Result |
|---|---:|---:|---:|---|
| Open field writes | 0.233813 | 5/5 | 0.341583 | Qualified |
| Open returned field mismatches | 0.255121 | 5/5 | 0.388554 | Qualified |
| Open Future polling | 0.460810 | 5/5 | 0.785276 | Qualified |
| Wrapped await | 0.768577 | 5/5 | 0.959257 | Qualified |
| Checked field/local stores | 0.674318 | 4/5 | 1.128466 | Unqualified |
| Result propagation | 1.873948 | 3/5 | 4.235879 | Unqualified |
| Indexed assignments, three-compiler comparison | 2.003981 | 0/5 | 2.974887 | Unqualified |
| Indexed assignments, additional baseline | 1.019409 | 4/5 | 1.060672 | Unqualified |

The seven primary windows use five alternating paired cohorts. Each native Go
cohort has 100 excluded warmups. JVM warmups/samples: indexed and checked stores
200000/10000; propagation 200000/10000; await 50000/10000; polling/fields
200000/100; open mismatch 20000/100. All 5353500 excluded warmup and 403000 sample
payloads for the selected compiler/native comparisons match. Other compiler
labels in the same campaigns retain their own checksums and results separately.
All 35 primary selected phases are JIT-clean, including harness/library activity
and a 2ms margin, with active Graal-compiled guest methods before sampling.

Flags remain `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`. The indexed
comparison uses affinity 2; the other six selected windows use affinity 3. The
additional baseline/isolated guard comparison uses affinity 4. Each paired native
control uses the same affinity as its JVM cohort. Actual commands and host
observations remain. Different affinities and host activity preclude attributing
cross-campaign changes to the compiler. No quiet-host admission was imposed.

The indexed workload performs known and open checked writes, rejects two String
writes per iteration across its two loops, increments both locations, and checks
4*n with n=10000. The independent Go control checks the same conversions, bounds,
updates and failures. Its initial any success result escaped and boxed; that
window is retained but is not the final native reference. Returning i64 and
constructing bounds diagnostics lazily permits Go inlining (reported cost 51)
without changing the guest. Separate native controls verify widening, mismatch,
unchanged aliases, bounds payloads and counts 0/1/2/7/37/10000.

The selected indexed paired ratios in the three-compiler comparison are
2.879218, 2.678368, 1.258636, 2.051112 and 1.244066. The additional same-compiler
baseline has ratios 1.013370, 1.017482, 1.073880, 0.982897 and 1.008382. Both
complete windows remain. The isolated integer-kind guard averages 1.010778x Go
and 0.991534x the selected build; its relative interval [0.971540, 1.012480]
does not establish improvement, and its native upper bound 1.047870 misses.
It remains unselected despite passing focused controls.

All earlier compiler5/compiler6 windows, including the optimized-control short
and long misses, remain. Earlier passing qualifications do not transfer. The
checked projector's reduction from 437 to 293 bytecode bytes is structural
evidence; no normal execution speedup is claimed from it.

Default JFR diagnostics show the marker version reaching over 409 million
recorded Throwable constructions, versus at most 78 recorded startup/install
exceptions with direct outcomes. The selected build's 1000 diagnostic sample
checksums match, with mean 24693ns versus 1000684ns in the marker recording.
These instrumented timings are not native qualifications. One selected allocation
sample has estimated weight 708672 bytes; sampled weights are not exact bytes.
Virtual ThreadMXBean counters return -1, so no zero-allocation claim is made.
Pure contextual integer adoption and existing nominal setters can still use
internal marker exceptions.

All 128 short checksum rows pass with 256 warmup and 1280 sample payloads;
their timings are unranked. All preceding 334 inputs remain unchanged; four new
indexed and three unchanged propagation inputs bring the common scope to 341.
The propagation inputs were already hashed by older timing plans and now also
receive common inventory/checksum coverage. Full v12 conformance and universal
warmed 1.02x remain unestablished.

[Validation](../graal-indexed-assignment-stores-2026-11-04.json) and
[implementation/next steps](../../design/graalvm-indexed-assignment-stores.md).
