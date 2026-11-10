# Virtual-task filesystem progress and concurrent performance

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

| Workload | JVM / Go runtime | Paired descriptive 95% interval | Phase / target |
|---|---:|---:|---|
| dynamic_local_bindings | 0.078800 | 0.077459–0.080148 | phase_clean / met |
| dynamic_index_updates | 0.482624 | 0.474708–0.490628 | phase_clean / met |
| dynamic_omitted_arguments | 0.626929 | 0.613954–0.640138 | phase_clean / met |
| dynamic_named_partials | 0.625492 | 0.609612–0.641605 | phase_clean / met |
| dynamic_named_arguments | 0.631641 | 0.621307–0.642033 | phase_clean / met |
| dynamic_interface_return_view | 0.580110 | 0.574321–0.586003 | phase_clean / met |
| dynamic_interface_return_calls | 0.080144 | 0.076845–0.083476 | phase_clean / met |
| dynamic_generic_interface_view | 0.572486 | 0.564946–0.580082 | phase_clean / met |
| dynamic_generic_interface_calls | 0.078510 | 0.077755–0.079272 | phase_clean / met |
| dynamic_late_interface_view | 0.078878 | 0.076213–0.081554 | phase_clean / met |
| dynamic_late_interface_calls | 0.079024 | 0.078192–0.079860 | phase_clean / met |
| fiber_worker_batches | 3.363323 | 3.219375–3.512257 | unqualified / not met |

Each selected row uses five alternating JVM/Go cohorts on CPU 0. JVM processes
receive 20,000 excluded checksummed warmups, native Go processes receive 100,
and each process contributes 100 measured calls. Initial source compilation,
installation and JIT warmup remain separate from measured execution. Eleven
controls use their unchanged million-iteration inputs. The new worker row uses
64 tasks with 25,000 arithmetic iterations each. Both implementations wait for
all ready messages, close the shared release channel and join every result.
The independent checksum is n*25000*24999//2+25000*n*(n-1)//2.
Six input counts are separately checked in both runtimes under JVM verification.

GraalVM 25.0.4 and Go 1.26.5 are pinned. The JVM uses batch compilation, one active
processor and the retained heap flags. Native Go uses ordinary goroutines and
GOMAXPROCS(1). It uses a WaitGroup and distinct result slots without artificial
boxing, forced no-inline functions or a deliberately slow channel per task.
The JVM benchmark follows the program's virtual-entrypoint metadata. A runtime
ratio above 1.02 misses the goal; no aggregate score can hide that result.

Each timing plan requires 60 quiet seconds of admission, monitors build/test
interference across the host, and reviews recursive compilation tasks and
invalidation events against every measured interval, including a two-millisecond
clock margin. All harnesses perform 1024 excluded checked Math.max calls before
installation. Phase-clean measurements establish only their named workload and
selected compiler, not universal performance. The remaining 96 checksum rows
have no transferred timing qualification.

The preceding compiler times out on the retained single-carrier FIFO source.
The selected compiler completes that identical source with the required output.
New focused tests cover open/read/byte/text/line/prefix progress, caller identity,
worker context isolation, original error kinds and cancellation followed by
explicit cleanup synchronization. A test parks 4096 virtual tasks on one carrier
and checks bounded additional platform-thread growth. All 32 open-flag modes
and directory/error operations run from both platform and virtual callers.
Runtime ABI metadata contains both new helper classes; every emitted Futures
class is unchanged from the preceding compiler.

The one-millisecond scheduler budget and atomic active-task-counter trials are
retained and unselected. Longer diagnostic runs did not demonstrate an
improvement; their means are not qualified speed claims. JFR samples cluster
at polling locations and do not, by themselves, measure each sampled operation's
cost. Future work must examine generated arithmetic and polling together.
The original scheduler, workloads, reference algorithms and checksum oracles
are preserved.

Filesystem operations remain synchronous to Able code. Only internal kernel
calls move to cached daemon workers. An interrupted caller waits for an
in-flight acquisition to finish and restores its interrupt status before normal
cleanup, avoiding an abandoned acquired descriptor. Cancellation is not a join.
Arbitrary blocking host JNI and non-filesystem services still require review;
extern bodies cannot all be moved to unrelated workers under the caller-context
contract. Many truly blocked filesystem syscalls can require many native IO
workers. Virtual threads alone do not guarantee native execution speed.

The compiler sources, embedded Java and package file discovery remain frozen
through the full JVM suite, including child compiler builds. Both closed
rebuilds are identical. Raw sources, binaries, overlays, retained programs,
checksums, timing/JIT records and failed/unselected trials live under
`/var/tmp/able-graal-virtual-io1`. The adjacent source manifest binds this
publication. The preceding late-default checkpoint remains sealed. Full v12
conformance and the universal warmed 1.02 target remain unmet.
