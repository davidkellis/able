# Portable concurrency and host IO on GraalVM

Status: integrated and validated, 2026-11-07. All 1,552 JVM roots and
531 strict shared Go fixtures pass in both modes. 38/41 refreshed native
Go rows qualify; real rendezvous/pipe and clean-JIT application qualification
remain open. Full normative/application acceptance remains open.
Evidence: `/var/tmp/able-graal-concurrency-vlhl8ed6`.
[Validation](../docs/graal-portable-concurrency-2026-11-07.json) and
[measurements](../docs/perf-baselines/2026-11-07-graal-portable-concurrency.md).

## Reproduced correctness boundary

A Java `Pipe.SourceChannel` / `Pipe.SinkChannel` returned through an `IoHandle`
was rejected as `invalid IoHandle`. Both Go modes execute the equivalent pipe
program. `ProcessIO` now accepts readable and writable byte channels, including
non-seekable endpoints, while preserving direction errors, identity, close
checks, partial writes and host array copying. Only a negative read count is
EOF; a zero-byte read returns an empty array so `read_all` can continue.

The portable shared fixture `exec/12_33_portable_channel_await_io` uses typed
canonical channels, fair ready-arm/default selection, a cancellation cleanup
acknowledgment and Go/Java pipe bodies. It uses Future joins and explicit host
signals for synchronization. Cancellation status alone is not a join. It runs
with the goroutine executor in Go and with one virtual-thread carrier on JVM.
Legacy fixtures remain byte-for-byte unchanged.

## Performance investigations

New matched programs measure actual spawned producers, buffered and rendezvous
channels, joins, pipe allocation, host IO and EOF draining. Native references
are standalone handwritten Go using goroutines, channels, `os.Pipe` and
`io.ReadAll`. Checksums are independent wrapping sums. These programs retain
real blocking work and do not satisfy the pure-task elision proof.

Initial short timings are unranked. Longer alternating comparisons still show
rendezvous and pipe-stream misses; passing earlier dynamic-call kernels does
not qualify these applications. Every original failed or short run is retained.
Final qualification requires recorded warmup and clean timed JIT windows.

The implemented changes are:

- Scheduler polls use an atomic active-task count instead of summing a
  concurrent map's striped counters. A task is counted before it can run and
  retired after its actual body exits, including cancellation cleanup.
- Ordinary unbuffered channel operations use reusable per-virtual-thread wait
  nodes and direct park/unpark. Volatile commit flags publish payloads before
  waking a peer. A sender's payload is captured before publishing completion,
  so node clearing/reuse cannot erase a committed receive. Close wakes all
  queued operations; interruption removes an uncommitted node and preserves
  the thread's interrupt status. Select keeps its existing reservation engine.
- Buffered ordinary operations notify waiters on empty-to-nonempty and
  full-to-nonfull transitions. Close still wakes everyone; await registrations
  still receive every state-change signal. Multi-reader/writer controls check
  that this reduction cannot strand enabled operations.

Array growth and bulk-append prototypes were withdrawn after the controlled
comparison regressed pipe streaming from 3.553x to 5.135x native Go. Their full
source, compiler and timing records are retained. Final array lowering and the
canonical stdlib are byte-identical to the preceding checkpoint.

## Focused controls and remaining work

Controls cover non-seekable channels, zero reads versus EOF, partial writes,
direction errors, closed aliases, one-carrier blocking, 20,000 rendezvous
transfers of nil/false/object/Error identities, interrupted waiter reuse and
close. The withdrawn append prototype also passed focused static/dynamic semantic
controls; those successes did not override its measured performance regression.

Two Go-reference gaps remain explicit: a concrete `Awaitable` implementation
is rejected in an unannotated await array, and construction through the
stdlib's `AwaitRegistration` alias differs from direct kernel construction.
The JVM accepts those controls; their failures are retained separately.

Comprehensive JVM validation, strict shared fixtures, source/compiler provenance
and owned-cache cleanup pass. All selected native Go timings are refreshed;
unqualified rows remain explicit. The original
private-default/helper/live-cell and other declaration/foreign graph gaps
remain open. No broader union/void, propagation or Error policy is chosen.

Unloaded declaration acquisition also needs correct initialization ordering:
an eager load-and-retry can execute a producer before earlier consumer
statements. Restore declaration capabilities without replay or premature
initialization; preserve actual executable owners and publication lifetimes.

## Reproducing the application comparison

Run `v12/graal/bench_concurrency.py` through `run_bounded.py`, with an explicit
compiler, the Graal JDK, recorded warmups, samples, cohorts and an available CPU.
Its native reference is `benchmarks/concurrency/reference.go`, built directly
with `go build`. The current candidate is `compiler7` in the working evidence
directory; `source1.json` freezes its 5,965 semantic inputs.

The first five-cohort run used 20,000 excluded JVM warmups, 100 native warmups
and 1,000 samples per cohort. Descriptive Able/native Go ratios are 0.931607
for buffered channels, 1.389887 for rendezvous channels and 3.349749 for pipe
streaming. All streams pass their independent checksum. Each row has a timed
JIT event or compilation span, so none is qualified. Keep all cohorts; an
apparently good mean does not establish the warmed completion target. Normal
host activity is permitted and recorded, as requested by the maintainer.

The next performance work is general scheduler/handoff and array/IO cost
reduction. Do not replace native Go with Able-to-Go output, inflate the native
reference, fuse a named benchmark or remove its required blocking work.

## Validation and process record

All 1,552 current JVM roots retain every preceding test path and status.
The 275 unaffected successful shards retain exact test input identity; the failed
40-root shard and remaining roots use the rebuilt test binary. Only its test
synchronization probe changed; the compiler bytes and all performance inputs
are identical. Every earlier timed row and independent raw audit remain valid.
The adapted waiter synchronization probe passes both old and current runtimes;
all delivery/close/interruption assertions remain. Its original failed attempt
is retained outside accepted logs. The portable shared fixture runs in both strict Go modes and with one JVM
carrier. The direct host driver transfers 20,000 identity-sensitive payloads,
reuses interrupted/closed waiters, exchanges 2,048 unique buffered values among
eight readers/writers and wakes eight blocked readers on close. Maximum JVM
test duration is 18.07s. Tests remain below one minute.

All 5965 live/frozen inputs verify; six preceding paths changed
and ten were added. The empty-cache compiler is byte-identical. Canonical
stdlib, Go runtime/checker/parser and spec are unchanged. The wrapper's three
historical fingerprint failures and nineteen corpus limitations remain
separate. Owned cleanup reclaims 4.967 GiB allocated;
accepted artifacts remain live and historical archives are verified before
deletion. No OOM occurred. Frozen predecessors are untouched.

The direct handoff must read a sender payload before publishing completion:
otherwise its peer can clear/reuse the node before the receive captures it.
Cancellation requests do not join task cleanup. Fixture host preludes must
group Go imports before declarations; await cancellation controls use explicit
registration/cleanup acknowledgments. Do not infer cleanup from Future status.

## Current pipe profile

The final compiler's diagnostic JFR selects the late 10,000-sample envelope
after 10,000 warmups; all checksums verify. Array_u8.push has 178 top-frame
execution samples, the main loop 56 and a host array-return adapter 41.
Futures.poll appears in five inclusive samples. This points next to ordinary
array appends and host conversions. Inclusive stacks can contain inlined
frames; the profile does not prove an inlining failure. Native epoll waiting
samples are kept separate from execution samples and are not treated as CPU
cost. Allocation samples carry statistical weights, not exact per-site totals.
The envelope can include untimed carrier guards/output. This instrumented run
is diagnostic, never an accepted performance measurement. Raw JFR, records,
events and compiler/artifact hashes are retained in the workspace.
