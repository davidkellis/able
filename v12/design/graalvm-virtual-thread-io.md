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

## Buffered channel wakeups (2026-11-20)

One trial gave buffered senders and receivers separate conditions under
the state lock. Each enqueue signaled one receiver and each dequeue
signaled one sender. Close signaled both queues to allow buffered values
to drain. An interrupted waiter signaled a peer when its direction could
still make progress. Await probes used the published count and commits
took the state lock.

The expanded waiter oracle holds the lock across two enqueues or dequeues
so a burst has to wake both eligible waiters. It also exercises cancellation
with a surviving sender, close with a full buffer and a blocked sender,
nil payloads, and an await commit that frees a slot.

Direct buffered handoff was tested first. In five local whole-process pairs
it moved the six-million-line `channel_rollup` median from 3.77 s to 3.50 s,
while the four-million-job `future_pipeline` median rose from 2.68 s to
2.93 s and every pair favored the baseline. Receiver-only handoff, bounded
lock spinning, and a monitor trial also gave mixed application results.

The separate-condition trial used GraalVM CE 25.0.5.0.3, Go 1.27.4, and four
pinned physical cores. The comparison base was Able `01153a86` with stdlib
`c59a0ba`. Both workloads matched native Go output. On the busy local host,
five screening pairs moved the 3.75-million-line `channel_rollup` median
from 2.72 s to 2.00 s and the two-million-job `future_pipeline` median
from 1.49 s to 1.40 s. Relative IQRs were 17–32% for the JVM builds.

A separate in-process `channel_rollup` screening pilot discarded four
warmups per process and verified five timed outputs per side in each of
three cohorts. Baseline cohort medians were 1.48–1.58 s, and the
separate-condition trial measured 1.31–1.61 s. A 64-worker control submitted
one request at a time through capacity-one channels and waited for its
reply. Across five in-process cohorts of 20,000 requests, the median of
cohort medians moved from 113 ms to 79 ms, with four cohorts favoring the
change. The checksum matched native Go in every invocation.

The full-size comparison tested the split-condition runtime in ordinary
compiler-built JARs. Only `Chan.class` and the runtime fingerprint differed
from the corresponding baseline JARs. Seven shuffled pairs used 12 million
lines for `channel_rollup` and four million jobs for `future_pipeline`.
All outputs matched Go. The whole-process medians include JVM startup and
warmup.

| Workload | Go | Baseline JVM | Split conditions | JVM relative IQR |
| --- | ---: | ---: | ---: | ---: |
| `channel_rollup` | 1.08 s | 3.86 s | 3.99 s | 14.4% / 8.5% |
| `future_pipeline` | 0.73 s | 1.91 s | 1.98 s | 4.4% / 6.0% |

Three in-process cohorts on those builds and the 3.75-million-line input
measured baseline medians of 1.22–1.29 s and split-condition medians of
1.18–1.23 s, against 0.30–0.31 s for Go. All invocations matched. The gains
on the smaller controls did not establish a broad application gain.
`asusrog` was unreachable, so these are local comparisons.

A variant counted waiters under the lock and skipped signaling when the
corresponding count was zero. Over five full-size pairs, its medians moved
`channel_rollup` from 4.06 s to 4.01 s and `future_pipeline` from 1.94 s to
1.96 s. Both runtime trials remain experimental. The retained change adds
regression coverage for burst delivery and blocked-waiter cancellation.

A six-million-line Flight Recorder run of the split-condition trial
matched the Go output. State-lock frames appeared in 88 of 235 execution
samples. JVM `Outcome` objects accounted for about 263 MB of 804 MB of
sampled allocation weight. The source map attributes about 145 MB to the
producer's `words.get(index)!!`, 113 MB to `source.receive()`, and 5 MB
to `scores.receive()`. Test direct consumption of those optional results
through the shared lowering where the wrapper would otherwise be allocated.
Keep the native Go oracle and the buffered wakeup controls.

Evidence: [dated record](../docs/perf-baselines/2026-11-02-graal-virtual-thread-io.md).

## Immediate optional results (2026-11-21)

The producer's `Array.get` and the two `Channel.receive` matches can consume
the kernel result before it becomes an `Outcome`. Both compiler trials make
that choice after method resolution and argument coercion. `!` and `!!` use
the shared outcome dispatcher. A match can use the same presence and payload
operations when its arms only inspect nil, bind the payload type, or discard
the subject. A match that can bind the whole optional still uses the ordinary
carrier. A separate JVM local for the projected match subject keeps loop
backedge verifier types consistent.

The first trial gave each kernel delegate an entry returning a boxed payload
or an absence sentinel. A six-million-line Flight Recorder comparison against
Able `db708469` and stdlib `c59a0ba` matched the native Go output. The baseline
attributed about 212 MB of sampled `Outcome` allocation weight to the three
sites, including 143 MB to `source.receive()` and 66 MB to `Array.get`.
The trial recorded zero `Outcome` samples. State-lock frames appeared in
76 of 203 baseline samples and 77 of 186 trial samples. The allocation and
CPU counts come from sampled profiles.

Seven shuffled whole-process rounds used the full suite inputs for
`channel_rollup` (12 million lines), `future_pipeline` (4 million jobs), and
`word_frequency` (16 million lines). They ran on four pinned local cores
with GraalVM CE 25.0.5.0.3 and Go 1.27.4. The trial matched native Go output
in every run.

| Workload | Go | Baseline JVM | Payload delegate | JVM relative IQR |
| --- | ---: | ---: | ---: | ---: |
| `channel_rollup` | 1.067 s | 3.831 s | 4.018 s | 15.1% / 10.8% |
| `future_pipeline` | 0.744 s | 1.875 s | 1.874 s | 20.1% / 16.0% |
| `word_frequency` | 0.958 s | 3.080 s | 3.138 s | 10.6% / 8.8% |

The six-million-line in-process `channel_rollup` pilot used four warmups
and five measured repetitions in each of three shuffled cohorts. The
median of cohort medians was 0.481 s for Go, 1.955 s for the baseline JVM,
and 1.997 s for the payload delegate. The delegate was faster in one of
three cohorts. This trial did not establish an execution-time gain.

The second trial called the array getter directly after resolving the
kernel method and read channel results from the existing `Chan.Received`
carrier. The channel entry still used the usual kernel error conversion.
The same full-size comparison gave these medians, with all outputs
matching native Go.

| Workload | Go | Baseline JVM | Direct carriers | JVM relative IQR |
| --- | ---: | ---: | ---: | ---: |
| `channel_rollup` | 1.053 s | 4.127 s | 4.019 s | 14.3% / 17.9% |
| `future_pipeline` | 0.741 s | 1.916 s | 1.972 s | 6.2% / 9.4% |
| `word_frequency` | 0.937 s | 3.233 s | 3.031 s | 20.9% / 6.7% |

The direct carrier trial also recorded zero `Outcome` allocation samples,
against 177 MB of sampled `Outcome` allocation weight in its paired baseline
profile. State-lock frames accounted for 73 of 176 baseline CPU samples and
81 of 188 direct-carrier samples. In the warmed pilot the median of cohort
medians was 0.484 s for Go, 1.907 s for the baseline JVM and 2.068 s for the
direct carriers. The direct carrier was slower in all three cohorts.

The retained regression test covers array index evaluation order, selected
user methods, missing-value propagation and rescue, guarded channel matches,
matches that bind the full optional, closed-channel loop backedges and nested
optionals. Both trials preserved those behaviors and matched the Go workloads.
The baseline compiler remains in use because neither trial established a
warmed execution-time gain.

### Warmed state-lock profile

Two Flight Recorder runs started after four in-process warmups and recorded
five more invocations of the baseline JARs. Each invocation matched native
Go output. The inputs were six million lines for `channel_rollup` and four
million jobs for `future_pipeline`. Both recordings used the same four-core
affinity and JVM heap settings as the timing runs.

| Workload | Execution samples | Channel state-lock stack | `Chan.acquire` stack | JVM scheduler leaf | Line ingestion stack |
| --- | ---: | ---: | ---: | ---: | ---: |
| `channel_rollup` | 2,023 | 971 | 429 | 492 | 157 |
| `future_pipeline` | 2,971 | 1,436 | 647 | 937 | 0 |

These counts can overlap. `AbstractQueuedSynchronizer.release` was the most
common sampled leaf in both recordings, with 337 and 537 samples respectively.
Most recorded parks over the 1 ms threshold were idle scheduler carriers.
Those events do not measure the duration of unmounted virtual-thread waits.
The repeated state-lock cost makes acquisition and release the next focus
for the warmed comparison, with FIFO and await behavior checked separately.

### Buffered lock admission on asusrog

This comparison used Able `c59c3203`, stdlib `c59a0ba`, Go 1.27.4, and
GraalVM CE 25.0.5.0.3. Both runtimes ran on the same four physical cores
(logical CPUs 2, 4, 6, and 8). The trial used fair `ReentrantLock` admission
for buffered channels. The two builds differed only in `Chan.class` and
the runtime fingerprint in each application JAR. Both passed the full-size
output check against native Go before timing. The fair build also passed six
focused Graal cases covering waiter transitions, concurrent handle publication,
kernel errors, optional results, nil payloads, and rendezvous behavior.

The warmed comparison discarded four invocations and checked five measured
invocations per process. Three shuffled cohorts of the six-million-line
`channel_rollup` workload had baseline JVM medians of 1.330–1.446 s and Go
medians of 0.492–0.496 s. Fair admission took at least twice as long in all
three one-million-line whole-process screening pairs. A separate warmed
one-million-line control measured 0.885 s with fair admission and 0.210 s
with the baseline lock. Every output matched the Go program.

The four-million-job `future_pipeline` cohorts measured 1.323–1.365 s on the
baseline JVM and 0.596–0.602 s in Go. In three one-million-job screening
pairs fair admission took 2.6–3.1 times as long. Its warmed control measured
0.914 s against the baseline's 0.228 s. The screening results limited the
fair build's warmed check to the smaller inputs. All outputs matched Go.

| Warmed baseline recording | Execution samples | Channel state-lock stack | `Chan.acquire` stack | AQS `release` leaf |
| --- | ---: | ---: | ---: | ---: |
| `channel_rollup` | 935 | 423 | 237 | 123 |
| `future_pipeline` | 1,322 | 729 | 402 | 243 |

Keep the current lock. The recordings place 45% and 55% of execution samples
in channel state-lock stacks. The next comparison should separate queue
mutation and waiter notification with the capacity-one handoff control.

### Queue and handoff costs on asusrog

The capacity-one control performs two sends and two receives per round.
`queue` runs them in one task with no need to park. `ping` sends a request to
one worker and waits for its reply before the next request. Both sum the
replies and verify the triangular checksum against native Go. The sources are
in [channel_handoff](../graal/benchmarks/channel_handoff/). Build `handoff.able`
with `able build` and `reference.go` with `go build`, placing the outputs under
`/var/tmp/able-work`. Both executables accept a mode and a nonnegative i32
round count.

Two independent trials reduced work under the channel lock. One activated
readiness count publication on the first buffered `await` probe. The other
moved the receive carrier allocation past the unlock in blocking buffered
receives, using a private sentinel to preserve queued nil values. The JARs
differed from the baseline only in `Chan.class` and the runtime fingerprint.

The comparison used Able `4b0da5e4`, stdlib `c59a0ba`, Go 1.27.4, and
GraalVM CE 25.0.5.0.3 on asusrog. It used logical CPUs 2, 4, 6, and 8 as in
the fair lock trial. Each of three shuffled cohorts discarded four warmups
and checked five timed outputs per process. Medians below are seconds and
are computed across the three cohort medians.

| Workload | Native Go | Baseline JVM | Deferred readiness publication | Receive allocation after unlock |
| --- | ---: | ---: | ---: | ---: |
| `queue`, 6 million rounds | 0.290 | 0.125 | 0.130 | 0.130 |
| `ping`, 300,000 rounds | 0.295 | 0.222 | 0.224 | 0.221 |
| `channel_rollup`, 6 million lines | 0.503 | 1.392 | 1.427 | 1.308 |
| `future_pipeline`, 4 million jobs | 0.609 | 1.388 | 1.187 | 1.387 |

Deferred publication improved `future_pipeline` in all three initial
cohorts. Moving receive allocation after unlock improved `channel_rollup`
in two of three; it was close to baseline in `future_pipeline`. The trials
passed the full-size output checks and 14 focused Graal tests each,
including buffered waiter transitions and competing await commits.

Flight Recorder sampled five more invocations per side after four warmups.
JVM scheduler methods were at the leaf of 211 of 282 baseline `ping`
stacks and zero of 127 baseline `queue` stacks. The respective channel
state-lock counts were 66 and 88. `AbstractQueuedSynchronizer.release` was
at the leaf once in `ping`, compared with 123 and 243 samples in the earlier
`channel_rollup` and `future_pipeline` profiles. A single pair of tasks
exercises scheduler handoff. The application profiles motivate a control
with multiple senders and receivers waiting on one channel.

The [four-worker control](../graal/benchmarks/channel_handoff/contended/)
runs one producer and one collector through two shared channels. Both
executables take a job count and a channel capacity. These runs used
500,000 jobs and the same warmup and timing protocol.

| Channel capacity | Native Go | Baseline JVM | JVM samples | Scheduler leaf | Channel state-lock stack | AQS `release` leaf |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 0.349 s | 1.120 s | 1,053 | 835 | 305 | 2 |
| 8,192 | 0.042 s | 0.094 s | 88 | 23 | 33 | 9 |

The capacity-one worker pool reproduced a 3.21× gap to Go even though
the JVM was faster in the single-worker handoff. The sample mix shifts
toward scheduler work when the buffer fits one item. The larger buffer
also leaves a performance gap, with lock release appearing more often
as a share of its execution samples.

The confirmation pass paired the baseline with deferred readiness publication
alone and with both changes enabled. It used the same warmed protocol and
three newly shuffled cohorts per workload. Every invocation matched the
corresponding standalone Go output.

| Workload | Baseline JVM | Deferred readiness publication | Both changes |
| --- | ---: | ---: | ---: |
| `queue` | 0.128 s | 0.136 s | 0.136 s |
| `ping` | 0.232 s | 0.235 s | 0.236 s |
| `channel_rollup` | 1.497 s | 1.369 s | 1.398 s |
| `future_pipeline` | 1.369 s | 1.174 s | 1.112 s |

Both changes landed. Together they improved `future_pipeline` in every
confirmation cohort and `channel_rollup` in two of three. Their median
improvements were 19% and 7%, respectively. The uncontended `queue` median
rose 6% during confirmation. The first buffered await probe now snapshots
the current count under the state lock. Subsequent operations publish the
count after queue changes, and probes read it before acquiring the lock at
commit. The new waiter check covers first observation of an already-full
buffer, publication as it drains and refills, and closed-channel behavior.

### Buffered waiter notification (2026-11-21)

The trial gives ordinary buffered senders and receivers separate FIFO
waiter queues. An enqueue selects one receiver and a dequeue selects one
sender under the state lock. Each selected thread wakes and checks the
channel under the lock before changing the queue. An interrupted waiter
passes an available slot or value to another waiter in its direction.
Close takes the waiting threads out of the queues, then wakes all of them.
Rendezvous and `await` use their existing reservation procedures. The
focused test interrupts a selected sender while an external lock still
prevents it from proceeding and checks that another sender fills the slot.

Two builds differ in where they call `LockSupport.unpark`. One calls it
before releasing the state lock and the other calls it after release. The
two application JARs differ only in `Chan.class` and the runtime fingerprint.
The benchmark used the baseline `Program.class` for all three versions of
the four-worker control to control for generated byte differences.

Separate instrumented runs used 200,000 jobs. The baseline counted condition
wait entries, returns, and waiters present at each broadcast. The two trials
counted wait entries, returns, and actual unpark calls for buffered waiters.
Each process produced identical entry, return, and target totals for its run.
All outputs matched native Go.

| Channel capacity | Baseline targets | Wake before unlock | Wake after unlock |
| --- | ---: | ---: | ---: |
| 1 | 1,078,678 | 630,059 | 645,043 |
| 8,192 | 721 | 2,034 | 1,952 |

These counters were collected separately from the warmed timings. With
capacity one, selecting a waiter per operation reduced notifications by
40–42%. Large-buffer runs had far fewer notifications overall.

The warmed comparison used Able `5f13c672`, stdlib `c59a0ba`, Go 1.27.4, and
GraalVM CE 25.0.5.0.3 on asusrog. It pinned both runtimes to four physical
cores (logical CPUs 2, 4, 6, and 8) and discarded four warmups before five
timed repetitions in each of three shuffled cohorts. Every invocation
matched the Go output. These are medians of the cohort medians.

| Workload | Native Go | Baseline JVM | Wake before unlock | Wake after unlock |
| --- | ---: | ---: | ---: | ---: |
| Four workers, capacity 1, 500,000 jobs | 0.347 s | 1.080 s | 0.496 s | 0.467 s |
| Four workers, capacity 8,192, 500,000 jobs | 0.041 s | 0.082 s | 0.088 s | 0.086 s |
| `channel_rollup`, 6 million lines | 0.502 s | 1.306 s | 1.510 s | 1.380 s |
| `future_pipeline`, 4 million jobs | 0.607 s | 1.127 s | 1.143 s | 1.126 s |
| `queue`, 6 million rounds | 0.295 s | 0.135 s | 0.128 s | 0.131 s |
| `ping`, 300,000 rounds | 0.297 s | 0.224 s | 0.215 s | 0.203 s |

Waking after unlock beat waking under the lock in all three one-slot
cohorts. The placement change reduced that control's median by 6%. The
full waiter change reduced it by 57% against the current JVM and left a
1.35× ratio to Go. `channel_rollup` was slower in two cohorts by 7% and
15%, and faster in one by 3%. The larger-buffer control also favored the
baseline in each cohort.

The follow-up used the same timed workloads and three newly shuffled
cohorts. It stored each direction's queue as a circular list of reusable
waiter nodes, with a null tail on an empty queue. This let the hot path
check for a waiter without touching an array deque. Selection and out-of-lock
notification kept the same behavior as the first trial.

| Workload | Baseline JVM | Array queue after unlock | Linked queue after unlock |
| --- | ---: | ---: | ---: |
| Four workers, capacity 1 | 1.142 s | 0.480 s | 0.510 s |
| Four workers, capacity 8,192 | 0.084 s | 0.115 s | 0.082 s |
| `channel_rollup` | 1.324 s | 1.422 s | 1.535 s |
| `future_pipeline` | 1.158 s | 1.126 s | 1.116 s |
| `queue` | 0.135 s | 0.128 s | 0.116 s |
| `ping` | 0.224 s | 0.210 s | 0.223 s |

The linked queue brought the larger-buffer control close to baseline.
`channel_rollup` was slower in every linked-queue cohort, with a 16%
higher median. Keep the current runtime on the application results.

Three additional instrumented invocations per variant measured wake
targets in the applications at smaller input sizes. Each invocation
matched Go and had equal wait, return, and target counts.

| Diagnostic workload | Baseline median | Array queue after unlock | Linked queue after unlock |
| --- | ---: | ---: | ---: |
| `channel_rollup`, 2 million lines | 102,008 | 95,181 | 63,163 |
| `future_pipeline`, 1 million jobs | 26,443 | 36,159 | 38,859 |

The linked queue selected fewer wake targets in `channel_rollup` while
raising the warmed time. `future_pipeline` moved in the opposite direction.
Use warmed application profiles to separate the state-lock acquisition
and queue operation costs from the costs of blocked waiters.

The after-unlock array-queue and linked-queue trials each passed 68 focused
Graal tests, 19 shared exec fixtures, and `go vet`. Both also matched Go on
the full application inputs. The repository-wide runner stopped at the
existing coverage-index check for eight fixtures.

### Large-buffer lock and queue profiles (2026-11-21)

The profiles used Able `933e9cd7`, stdlib `c59a0ba`, Go 1.27.4, and
GraalVM CE 25.0.5.0.3 on asusrog, pinned to logical CPUs 2, 4, 6, and 8.
Flight Recorder and Go CPU profiles started after four warmups and
covered five matched invocations. Channel stack categories are exclusive
and count visible frames. The other channel category can contain inlined
operations.

| Workload | JVM CPU samples | State-lock acquisition | State-lock release | Condition wait | Notification | Queue frames |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `channel_rollup`, 6 million lines | 901 | 176 | 139 | 27 | 10 | 1 |
| `future_pipeline`, 4 million jobs | 1,330 | 196 | 374 | 46 | 14 | 0 |
| Four workers, capacity 1, 500,000 jobs | 1,022 | 1 | 46 | 214 | 22 | 0 |
| Four workers, capacity 8,192, 500,000 jobs | 126 | 31 | 19 | 3 | 0 | 0 |

Acquisition and release accounted for 35% and 43% of the application
samples. The capacity-one control had 635 samples at scheduler leaves
outside the channel stacks. On the Go side, cumulative `runtime.lock2`
profiles accounted for 37% of sampled CPU time in `channel_rollup` and 53%
in `future_pipeline`, including time in spin and futex paths. The JVM
application profiles attributed approximately 867 MB and 658 MB of sampled
allocation weight to AQS exclusive nodes on channel stacks. The
`future_pipeline` receive path also had 1.24 GB of sampled `Long` allocation
weight.

Separate instrumented JARs counted calls and timed every 256th entry per
thread and phase. At capacity one, 18 million initial state-lock acquisitions
across the nine invocations led to 26.2 million condition wait calls. At
capacity 8,192, the same number of acquisitions led to about 86,500 wait
calls. The host used HPET, with a median 1.4 microseconds between consecutive
`nanoTime` calls in the clock check. The short-stage diagnostic medians all
fell in the same 2,048 ns bucket for the two applications. Use the CPU
stacks and call counts to interpret these stages.

The lock trial tries to acquire the buffered state lock once and checks
the interrupt flag on success. A busy lock uses the existing interruptible
path. A second trial reads the primitive long under the lock and boxes it
after unlock in blocking buffered receives. Both matched native Go on the
full application inputs before timing.

The warmed comparison used the same affinity, four excluded warmups, and
five measured repetitions in each of three shuffled cohorts. Every output
matched the standalone Go reference. The seconds shown are medians of
cohort medians.

| Workload | Native Go | Baseline JVM | One `tryLock` attempt | Receive size check and boxing after unlock |
| --- | ---: | ---: | ---: | ---: |
| `channel_rollup` | 0.517 | 1.426 | 1.450 | 1.266 |
| `future_pipeline` | 0.608 | 1.169 | 1.115 | 1.135 |
| Four workers, capacity 1 | 0.350 | 1.098 | 1.097 | 1.111 |
| Four workers, capacity 8,192 | 0.042 | 0.082 | 0.087 | 0.083 |
| `queue` | 0.305 | 0.135 | 0.137 | 0.134 |
| `ping` | 0.298 | 0.229 | 0.228 | 0.229 |

The `tryLock` trial was slower in all three `channel_rollup` cohorts.
The receive trial improved that workload in all three and
`future_pipeline` in two. That trial also uses one buffer-size read on a
successful receive to decide both emptiness and whether to wake senders.
A separate build exercised that receive structure with the usual payload
boxing through `ChannelBuffer.remove()`.

The follow-up used three fresh shuffled cohorts and the same warmup and
timing protocol. The four-worker JARs in both comparisons shared the
baseline `Program.class` to isolate runtime changes. Every invocation
matched the Go reference.

| Workload | Baseline JVM | Receive size check and boxing after unlock | Receive size check alone |
| --- | ---: | ---: | ---: |
| `channel_rollup` | 1.353 s | 1.302 s | 1.234 s |
| `future_pipeline` | 1.174 s | 1.184 s | 1.115 s |
| Four workers, capacity 1 | 1.110 s | 1.078 s | 1.132 s |
| Four workers, capacity 8,192 | 0.090 s | 0.082 s | 0.078 s |
| `queue` | 0.136 s | 0.134 s | 0.134 s |
| `ping` | 0.232 s | 0.225 s | 0.228 s |

Keep the single size check in blocking receives. It improved both
application medians and won two of three cohorts in each. The
capacity-one median was 2% higher. A successful receive uses the locked
size to recognize a full-to-nonfull transition, keeps a queued nil in
its receive wrapper, and allocates that wrapper after unlock.

All three trials passed 68 focused Graal tests, 19 shared exec fixtures,
and `go vet`. The final checkout passed the focused channel checks again.
The added waiter test checks an already-interrupted send or receive with
the lock free and held, including the interrupt flag and the buffered
value. The repository-wide runner stopped at the existing exec coverage
index check for eight fixtures.
