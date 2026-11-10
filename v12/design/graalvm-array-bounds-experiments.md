# Kernel Array bounds experiments — withdrawn

The actual checkout remains the audited native-bound profile implementation.
Neither prototype is applied. They preserve the kernel get/set API and exact
Raised/IndexError payloads in focused controls, but do not demonstrate a reliable
application improvement. Full normative v12 and native-Go acceptance remain open.

Source1 extracts error construction into a private helper and uses one unsigned
index comparison. Source2 retains the original signed comparisons and splits a
small checked entry from payload construction. Returned IndexError paths, host
ABI, array storage/copying and method resolution retain their original rules.
These are experiments at the language Array/kernel boundary, not named-container
lowering rules. Sources and binaries remain separate, pinned and intact.

Each variant passes three focused roots: native get/set payloads across array
layouts, including negative/end/2^32/signed-long-extreme indices, and existing
host IO unsigned-byte, EOF, zero-read and closed-handle controls. Longest roots
are 2.29s and 2.39s. No broad suite or corpus run is claimed for
the unshipped code; the actual implementation remains byte-identical to its
audited 6016-input parent scope.

## Complete pipe comparisons

Both variants use unchanged Able/native Go source bytes, 65536 bytes and the
independent checksum 8189175. Each has five alternating cohorts and 1000 measured
samples per implementation. Go has 100 excluded warmups. The first JVM lane has
40000 warmups per compiler; the second has 80000. All 1201000 warmup and 30000
measured checksums pass. No cohort or normal host activity is removed.

At 40000 warmups, the first variant is 3.343717x native Go. Late JVM compilation
appears in two trial and one baseline timed windows. Its 6.22% lower paired mean
is not a reliable speedup: the paired interval includes 1.0 and the trial is
slower in three cohorts. This lane remains unqualified.

At 80000, the second variant is 3.206498x, versus 3.330562x for the actual current
compiler. Both have five clean timed JIT windows. The trial/current mean is
0.962750, with paired descriptive interval 0.898165–1.027589; one cohort regresses.
The 3.73% point estimate does not establish improvement and remains far above
the native-Go limit. Both prototypes are withdrawn rather than adding complexity
for uncertain benefit. Do not compare effects across their different protocols.

All 561 baseline application class instances exactly match the preceding audited
application control, without normalization. The second lane therefore refreshes
the actual compiler's pipe miss at 3.330562x. The preceding million-iteration
Future/counter qualification at 0.936918x and small-row miss retain their own
compiler/workload scopes; no outcome transfers to either prototype.

## Attribution and next work

A separate counting WritableByteChannel probe observes ten complete 65536-byte
writes with one call per payload and requested-byte amplification 1.0. It is
unranked and its wrapper can affect scheduling. Repeated partial-write slicing
does not explain these observed runs; other handles may still write partially.
Local pinned JDK sources also show that temporary direct buffers are already
cached per carrier, so no speculative extra pool is introduced.

Next: identify the remaining element-loop/host marshalling cost, prove the actual
callables and required ownership/alias behavior, then measure a general change.
Do not replace source methods by name or weaken host snapshots, partial writes,
failure order, cancellation or scheduler progress. Continue normative producer
graphs, Future diagnostics and reference alignment. Wider void-union coercion,
inferred/top-level propagation and nil/void Error questions remain explicit.

All seven jobs use the original serial 3 GiB/zero-swap runner and 8 GiB reserve;
peak is 1.164 GiB and no OOM is observed. Cleanup removes 369352704
allocated bytes of owned rebuildable caches/temp files; immediate filesystem-free
change is 0 bytes. All 12717 sealed parent files verify unchanged.
Frozen/archived and canonical stdlib implementations remain untouched.

Evidence: /var/tmp/able-graal-array-bounds-cold-go6qx_6j.
Machine record: ../docs/graal-array-bounds-experiments-2026-11-07.json.
