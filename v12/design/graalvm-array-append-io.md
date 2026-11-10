# Array append paths and complete IO application costs

This increment profiles the existing pipe application against unchanged,
handwritten native Go. It does not replace that baseline with Able-to-Go output,
change the workload, or qualify the full language/performance goal.

## Implementation

Generated kernel Array classes keep backing allocation and copying in a private
`$grow` method. The frequent `push` method shrinks from 80 to 45 JVM bytecodes
for `u8`; all element layouts share the change. Growth, stored values, aliases,
widths and reference identity retain their existing behavior. This is the
existing language/kernel Array boundary, not a named-container optimization.

Canonical external `able-stdlib/src/io.able` now expresses chunk accumulation
using `out.push_all(data)`. That call still resolves the real defining method:
the current stdlib implementation loops over elements. It is **not** a native
bulk transfer, and the compiler does not bypass its body or method resolution.
The new host regression covers intermittent empty reads, binary chunks and a
read failure after partial data. The shared portable fixture covers seven chunk
size choices, empty EOF and a raised closed-handle failure. The external stdlib
suite independently checks binary chunk boundaries.

No scheduler, channel, host ABI, primitive array storage, AST or spec rule changes.
General tasks continue to run on independent JDK virtual threads. Host array
copy-in/copy-out remains intact. Returned Error, raised exception and void/nil
contracts remain separate. Frozen workspaces and archived stdlib are untouched.

## Validation

Scoped vet, compiler/test/CLI builds and a byte-identical repeat build pass.
All 77 selected fresh JVM roots pass (31 subtests, no skips, longest root 9.48s),
plus two actual-checkout JVM smoke roots. All 537 strict shared execution and
parity cases pass in each Go mode: the exact fixture census verifies 2,148
pass events. The canonical external IO suite passes all ten cases in each Go
mode, including the new regression, using a byte-identical isolated test view.

Direct CLI discovery of the canonical test path still treats `tests` and `src`
as competing stdlib roots; the isolated view avoids that existing tooling
issue without changing the test or library bytes. Keep the loader issue open.
Missing `javap`, a direct test-binary working directory, and a competing explicit
stdlib environment root were corrected before accepting the affected reruns.
Their failed logs and an earlier benchmark source-root setup failure remain
separate. No product assertion or timeout was weakened.

The repository wrapper retains the same three earlier spec-fingerprint failures.
The spec bytes and expected/actual fingerprints are unchanged. A fresh full JVM
corpus run was not performed: the preceding compiler's 517/536 result retains
its own scope. This selected regression lane does not prove full v12 coverage.

All 128 bounded jobs retain the original verified 3 GiB maximum, 2 GiB high
watermark, zero swap, 128 PID limit and 8 GiB host reserve. Peak observed memory
is 1.178 GiB; no OOM events were observed. Cleanup removes 579,342,336 allocated
bytes of owned rebuildable Go-cache files; the immediate filesystem-free
counter is unchanged. Source, binaries, failed logs and measurement evidence
are retained. All 8,269 predecessor sealed files verify unchanged.

Machine-readable validation:
[`graal-array-append-io-2026-11-07.json`](../docs/graal-array-append-io-2026-11-07.json).
Native Go results:
[`2026-11-07-graal-array-append-io.md`](../docs/perf-baselines/2026-11-07-graal-array-append-io.md).

## Measurement

The selected compiler is `compiler1`, SHA-256
`e854982605651487ba1fdfe5892a28a6df224a202e71c4be29705b107c6074c1`.
Its repeat build is byte-identical. Workspace:
`/var/tmp/able-graal-stream-profile-h3zpcp2h`.
`source1.json` pins 5,993 inputs and seven changed/new production paths, including
the canonical external stdlib source and regression.

The unchanged pipe application allocates/fills bytes, creates an OS pipe,
spawns a writer, drains EOF, joins the task and sums all bytes. Native Go uses
direct goroutines, `os.Pipe` and `io.ReadAll`. All 65,536-byte payloads have the
independent checksum 8,189,175.

Five alternating cohorts use 40,000 excluded JVM warmups, 100 excluded Go
warmups and 1,000 samples per implementation. The preceding compiler with its
original stdlib measures 349,761 ns; the selected increment measures 342,953 ns;
native Go measures 102,583 ns. Their native-Go ratios are 3.409533x and
3.343170x. Both sets of timed JIT windows are clean, with active guest methods
verified. The selected paired descriptive 95% interval is 3.212157–3.472292.
The small point-estimate improvement does not establish a reliable speedup;
the application still fails the 1.02x limit.

The complete buffered-channel application qualifies at **0.945192x native Go**,
with all five cohort ratios below 1.02 and upper descriptive interval 0.963165.
Its five timed JIT windows are clean. This replay uses 15,000 excluded JVM
warmups, 100 Go warmups and 1,000 samples per cohort. The rendezvous application
measures **1.308910x**, upper descriptive interval 1.463081, and remains
unqualified: it exceeds the runtime target and one timed window contains guest
worker compilation. Its JVM warmup is 40,000 calls. No channel implementation
changed here; these are current-compiler measurements, not attributed channel
speedups. All three application sources and native Go references are unchanged.

Across these replays, 676,500 warmup and 35,000 measured checksums pass. All
35 raw process streams, native Go ELFs, Graal JARs and JIT XML are retained.
The earlier 38/41-qualified comprehensive scorecard and producer-UFCS narrow
qualification belong to their respective compilers. They are not refreshed
by these three application rows.

Earlier attribution runs and JFR profiles are diagnostic, not acceptance
measurements. Shorter warmup produced substantially different ratios. Preserve
all those records; use the complete five-cohort replay for the current pipe
result. JFR stack labels can include inlined caller work and sampled allocation
weights are estimates, so neither is a precise operation-cost accounting.

Actual benchmark Java commands use the SDK binary with explicit recorded JVM
flags, including `-Xmx512m`. The compile/test wrappers use their own smaller
limits. The pipe primary report inherited a wrapper metadata field; `review2`
clarifies that it does not wrap benchmark Java. All processes remain inside
the verified 3 GiB/zero-swap scope with an 8 GiB host reserve. Normal background
host activity is allowed; every cohort and JIT event is retained.

## Remaining work

The profile still contains element-wise accumulation, array growth and host
marshalling. Any loop/copy optimization must prove the actual callable and
preserve aliases, partial writes, failure order and scheduler progress. Merely
recognizing a container/method name is insufficient. Earlier capacity and packed
host-ABI experiments remain withdrawn; this change does not select them.

Rendezvous channels and complete pipe streaming remain application performance
misses. Complete producer alias/union/nominal/inferred/generic/overloaded helper
signatures and dependency/owner graphs, unloaded sources and mixed generations.
The normative acceptance matrix, remaining corpus/reference differences and
foreign graphs remain open. General void-containing union coercion,
inferred/top-level propagation and nil/void Error implementation questions are
unchanged. This increment does not settle them.
