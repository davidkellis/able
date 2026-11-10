# GraalVM open callable spawn — 2026-11-04

Compiler `50745697f413f3d29a488d63338524201115023410cd6ce22b95ca9bdc6eab62` matches a cold-cache rebuild at the original
source paths. JDK 25.0.4-graal / Go 1.26.5. Normal host activity is permitted.
Raw evidence: `/var/tmp/able-graal-index-transport-il5mmxix`.

| Current workload | Able / Go mean | Cohorts ≤1.02 | Interval upper | Result |
|---|---:|---:|---:|---|
| Private channel round-trip | 0.052154 | 5/5 | 0.083862 | Qualified |
| Indexed assignments | 1.396735 | 0/5 | 1.628592 | Unqualified |
| Result propagation | 0.943399 | 3/5 | 1.105088 | Unqualified |
| Wrapped await | 0.859962 | 5/5 | 0.972254 | Qualified |
| Generic Apply | 0.144808 | 5/5 | 0.164214 | Qualified |
| Checked field/local stores | 0.491578 | 5/5 | 0.608230 | Qualified |
| Open field writes | 0.173278 | 5/5 | 0.194420 | Qualified |
| Open returned field mismatches | 0.201422 | 5/5 | 0.207644 | Qualified |
| Open Future polling | 0.298611 | 5/5 | 0.320648 | Qualified |
| Open callable spawn/join | 1.239832 | 0/5 | 1.296609 | Unqualified |

7/10 windows qualify. Unqualified: index_assignments, dynamic_result_propagation, open_callable_spawn.
All five paired cohorts and the descriptive 95% paired interval upper must meet
1.02, with no compilation/invalidation events or spans in the timed JVM phase.
Library and harness events count with 2ms clock margins. All payloads are
checked. Earlier scores do not transfer; means alone do not pass.

The new spawn row performs 100 calls of a callable obtained across a dynamic
package boundary. Producer preparation converts and captures native arguments
in the caller, then the normal executor runs a virtual thread. Each result is
joined before the next iteration. The independent native Go reference snapshots
a function value and argument, starts a goroutine, and joins via a completion
channel. GOMAXPROCS and JVM active processor count are one, pinned to CPU 2.
The checksum is 5050. Actual loaded bytecode uses OpenSpawn; the preceding
compiler rejects this source. It is a task-latency row, not a full application
throughput result. Private-channel round trips do not substitute for it.

Five cohorts retain 200000 excluded JVM warmups and 1000 timed samples each.
Native Go receives 100 excluded warmups. Installation, dynamic compilation,
launch, warmup and untimed harness work remain separate. The first 20000-warmup
probe used a typed callable source and had JIT activity; it remains unselected.
The corrected source adopts the dynamic result into an explicit i64 binding
before numeric operations. That avoids silently claiming the inference gap is
fixed. Normal host monitoring is informational; no quiet-machine gate is used.

The indexed-write bounds-minimum trial was reverted: its paired trial/previous
interval spans 1 and both final known loops occupy 1192 machine-code bytes.
A constant-invoker candidate also remains unselected: all ten final paired JVM
phases are clean after 500000 warmups, but its trial/previous interval is
0.628601–1.318802. Focused semantics, constant-bytecode proof and a cold rebuild
pass; production source was restored. Its initial JIT-dirty run is also retained.
No compiler speed gain is established by this feature change. Startup JFR
allocation samples cannot establish warmed allocations, and virtual-thread
ThreadMXBean allocation value -1 means unavailable, not zero.

All 131 short checksum rows pass across 351 inputs, including the preceding
347 unchanged inputs; short timings are unranked. Corpus 488/507 preserves all
506 preceding sources, expected outputs and statuses. The remaining nine compile
failures, ten unverified diagnostic cases and 227-section normative review
prevent a full-v12 claim. Full v12 and universal warmed 1.02x remain unmet.
