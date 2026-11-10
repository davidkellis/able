# Spawn result context correction: performance disposition

This increment supplies no performance improvement or new timing qualification.
The comparator remains independently written standalone native Go.

Fresh same-source baseline/current compilation compares all three applications:
buffered channels (399 classes), rendezvous channels (399), and complete OS pipe
(625). All 1423 class images and all JAR entry contents are identical. ZIP archive
bytes differ; no archive-byte identity is claimed. Fresh five-sample checksum
controls pass on the new compiler; one excluded warmup is insufficient for
performance qualification, so these controls are unranked.

The retained preceding full-pipe measurement is 229346.832 ns Able versus
103329.450 ns native Go: 2.219569x elapsed time. It misses <=1.02. The preceding
compiler is `9103d10c928e4339a8d52fa154017f02c5eceff5aa306c66af65c0cfb5acd003`.
Five final/native-Go windows are JIT-clean after 320000 excluded warmups per JVM
process; all five cohorts and normal host work remain included. The separate
previous-compiler effect had JIT activity and remains unqualified. No earlier
selected-row score is transferred to the new compiler.

A single instrumented Able OS-pipe run checks sum 8189175, one full 65536-byte
write, and sixteen 4096-byte reads plus EOF. A separately instrumented native-Go
run checks the same sum, one full write and 14 Read calls with growing capacities.
These counters perturb scheduling and describe only their respective executions.
They are neither warmed syscall counts nor timing evidence. No Able-level partial
write retry occurred in the observed Able run. Do not infer the latency cause
from these counts alone. Preserve host copies until ownership is proved.

A separate JFR diagnostic uses 20000 warmups and 40000 profile calls, all checksum-checked.
Of 3283 guest execution samples, leading locations are Array_u8.push (1460),
unsigned host-array conversion (597), the argument-specialized checksum loop (576)
and Futures.poll (376). Native-method samples (191) remain separate. Disassembly
confirms Array_u8 already uses byte[] storage. The specialized-body prefix shifts
BCIs by eight. Samples do not establish elapsed-time shares or an inlining failure.
The recording has JIT/JVMTI activity, seven deoptimizations and 2192 young collections;
allocation weights are sampled estimates. Preserve the profile and separate
construction, host conversion and polling before selecting a change.

Current compiler: `20bf83a5841057328cfe1825cc2b9ae627a0a6c1aab47909f332e75e8f9c8aaa`.
Fresh artifacts/counters/checksums: `/var/tmp/able-graal-spawn-context-56acgjn4`.
See [validation](../graal-spawn-abrupt-contexts-2026-11-08.json) and
[design](../../design/graalvm-spawn-abrupt-contexts.md).
Full v12 and application-wide native-Go acceptance remain incomplete.
