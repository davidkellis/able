# Virtual tasks and blocking filesystem calls

The GraalVM backend implements general `spawn` tasks with Java virtual threads.
These are lightweight, JVM-scheduled tasks multiplexed over carrier platform
threads. Able tasks do not each require a dedicated operating-system thread.
The current baseline is GraalVM JDK 25; emitted runtime bytecode targets Java 21.
This design supports the Go-inspired progress and synchronization rules in v12
§12. It does not establish complete concurrency or language conformance.

`Futures.start` creates an unstarted virtual thread, registers the task, then
starts it. Task context follows the executing virtual thread. `FutureTask`
publishes terminal values/errors and memoizes repeated observations. Channels
and mutexes use locks and conditions that park virtual waiters. CPU loops poll
after bounded backedge work so a task that never performs IO cannot monopolize
a single carrier. Entrypoints that need asynchronous progress run as virtual
tasks too. Nested Future waits park their caller while the awaited task stays
scheduled.

Two existing child-first paths run proven closed bounded tasks eagerly. Their
proofs exclude independent effects and escaping handles; an already terminal
handle is an allowed child-first schedule. They are not the general executor.
The optional deterministic fixture executor is also separate from production
scheduling. Neither mechanism should be used to manufacture a serial stdout
order for fixtures that otherwise depend on scheduling.

A virtual thread alone does not make every native operation suspendable. The
retained failure opens a POSIX FIFO for reading through `NativeOS.openFile0`.
With scheduler parallelism and maximum pool size both one, that JNI call pins
the only carrier. A second Able task cannot open the FIFO for writing, so the
program cannot progress. The identical source times out on the sealed preceding
compiler and completes on the new compiler.

`BlockingIO` isolates opaque filesystem operations on cached daemon platform
workers. A virtual caller submits an operation and parks on its completion.
A platform caller executes it directly. `FileSystem` covers open, stat, directory
and content reads, mutation/copy operations and temporary entries. `FileHandle`
covers reads, writes, position/size changes, truncation, flush and close. Original
native open flags, access checks, shared offsets, append behavior, path displays
and error envelopes remain in place. FileHandle's original synchronization is
held by the caller while the actual channel operation executes on the worker;
close remains separately callable to release blocked IO. JDK 25 allows the
waiting virtual caller to unmount while holding its Java monitor.

The extern body itself stays on the caller's virtual thread, as §16.4 requires.
Only these internal kernel operations move to a worker. The worker does not
inherit the caller's inheritable thread locals or context class loader. Its
loader belongs to the shared runtime. Ordinary Java exceptions and errors,
including native filesystem failure kinds, return as the original objects.
The runtime compiler includes the helper and its operation interface in its
helper cache and runtime ABI metadata automatically.

Cancellation does not abandon an in-flight filesystem acquisition. A native
open may ignore interruption and later return a descriptor. The waiting helper
records interruption, continues waiting, then restores the caller's interrupt
status before returning or throwing. The original caller can close the acquired
handle through its normal cleanup. Cancellation remains a request, not a join;
observing a cancelled Future cannot replace a separate cleanup barrier.
Filesystem workers may remain blocked until the underlying operation completes.
A large number of genuinely blocked filesystem syscalls can therefore require
many native workers; they are not implemented as nonblocking network IO.

Focused checks force one carrier and one maximum worker carrier. They cover
FIFO open, FileHandle read, byte/text/line/prefix reads, original extern caller
identity, preserved native failure kinds, cancellation followed by descriptor
cleanup, and worker context isolation. Another check parks 4096 virtual Future
tasks on one carrier and bounds additional platform-thread growth. The existing
one-carrier busy-worker/busy-entrypoint and nested-wait tests remain required.
All 32 open-flag combinations and directory/error behavior are exercised from
both ordinary platform and virtual task callers.

A new matched benchmark starts workers, waits for readiness messages, releases
them through a shared channel close, performs integer arithmetic and joins every
result. The Go reference uses ordinary goroutines, channels, a WaitGroup and
distinct result slots. Both use one execution processor and the same independent
checksum. IO correctness and a virtual-thread count are not evidence for native
execution speed. This worker workload remains a required visible performance
row even when it misses the target.

Unselected scheduler experiments used a one-millisecond time budget and replaced
a task-registry emptiness lookup with an atomic active-task count. Focused checks
passed but longer warmed diagnostics showed no reliable improvement. Their
sources and profiles are retained; production `Futures.java` is byte-for-byte
unchanged from the preceding checkpoint. JFR execution samples can be biased
toward polling/safepoint locations; sampled map or poll frames alone do not prove
the cost of those operations. Investigate generated loop shape, arithmetic
checks and polling together before selecting another change.

Remaining work includes arbitrary host JNI/native blocking and other filesystem
paths outside FileSystem/FileHandle, complete scheduler/cancellation/Future
value-view conformance, and fast concurrent applications. Do not blanket-offload
extern bodies: it would change the caller thread/context contract. Keep source
and package discovery frozen through the full JVM suite, preserve previous
benchmark inputs/oracles, and qualify warmed performance separately on the
selected compiler. Full v12 and the universal <=1.02 native Go runtime goal
remain open.

General Able tasks run on Java virtual threads, multiplexed over carrier
threads. Native filesystem operations now park their calling virtual task while
an IO worker performs the syscall. This repairs a reproduced single-carrier FIFO
deadlock. Extern bodies retain their original caller thread/context, native
error kinds survive, and cancellation preserves descriptor cleanup. Production
scheduler classes are unchanged; scheduling experiments showed no reliable gain.

The full JVM short suite passes (905.193s,
2267 pass events). Both fresh strict Go interpreter
suites pass (243.841s treewalker,
231.092s bytecode; 3259 pass events each).
All 108 checksum workloads and twelve boundary-count controls pass. All 268
preceding benchmark inputs remain unchanged; the new row adds two. Focused
checks park 4096 virtual tasks on one carrier, test six blocking filesystem
operations and verify all 32 open-flag combinations from both caller kinds.
Scoped vet and a byte-identical frozen rebuild pass. Every passing leaf test
finishes in less than one minute.

Conservative source compatibility remains 456/478, preserving every preceding
source, expectation and reviewed status. Nine compile failures, three output
mismatches and ten unverified diagnostics remain. Five repeats each retain two
scheduler-dependent mismatches; no serial-order workaround is selected. All
227 normative heading reviews remain unverified. The root runner retains three
historical spec-fingerprint failures. The specification and external runtime
inputs are unchanged.

Of twelve fresh selected timing windows, 11 are phase-clean and 11
meet both the per-cohort and upper descriptive interval limit of 1.02.
The coordinated 64-worker arithmetic workload measures
3.363323x native Go (unqualified); its performance gap remains
visible. The other 96 checksum workloads receive no speed qualification.
Full v12 conformance and universal warmed execution within 1.02x native Go
remain unmet. Continue concurrent CPU/IO performance, arbitrary native-host
blocking and the existing language/dynamic implementation gaps.

Evidence: [dated record](../docs/perf-baselines/2026-11-02-graal-virtual-thread-io.md).
