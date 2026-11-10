# Future value contexts — 2026-10-31

Full v12 conformance and universal warmed performance remain unmet.

Indexed postfix propagation preserves Future handles through receiver, bound
method, return and typed outcome contexts. A task producing an outcome is still
observed before propagation. Boolean contexts now read memoized Future values,
including nested tasks, short-circuit operands, guards, failures and cancellation.
Dynamic result consumers use typed owner-loader observers for truth and ordinary
scalar widening. The Go runtimes mirror Boolean reads; spawned bytecode closures
capture the interpreter rather than a pooled VM.

Full JVM short passes (640.848s, 2065 pass events). Both full strict Go suites
pass (262.110s treewalker, 249.958s bytecode; 3225 events each). The common fixture
has 90 lines and 38 expected output lines. Scoped vet and byte-identical compiler
and reference rebuilds pass. Compatibility is 428/461, retaining every prior
460 source, oracle and status. All 86 checksum smokes pass; 205 inputs preserve
all preceding 203. Three exact programs agree on all three runtimes. Ten extra
JVM edge checks pass; retained Go and dynamic-publication differences remain.
Seven accepted mutations fail without build failures.

The dynamic Future Boolean/scalar workload is 0.499009x native Go, with a
paired descriptive 95% interval of 0.481625–0.516618. Native Future reads use
an atomic completion fast path. All five cohorts and the upper interval meet
1.02. JVM receives 10000 warmups per cohort, Go 100; all 50500 warmup and 1000
measured checks pass. Quiet admission and full monitoring pass, with no JVM
compilation/invalidation in the timed phase. The first run retains its slower
closed-channel Go observer and has no selected-reference qualification. The
preceding compiler fails the new checksum and has no speed score. No warmed
qualification transfers to the preceding 85 workloads.

All 227 normative heading reviews remain unverified. Dynamic definitions still
lose preceding nominal declarations in the retained reproducer; Go also rejects
valid Future !T propagation in its checker and differs in dynamic result-shape
validation order. Other mutable nominal conversions and proof/publication work
remain open. The root runner retains three historical spec-fingerprint failures.
Full v12 and universal warmed 1.02x native Go remain unmet.

## Selected measurement

| Implementation | Mean warmed time |
| --- | ---: |
| Native Go, atomic memoized completion | 0.816341774 ms |
| Able JVM | 0.407362046 ms |
| JVM / Go | 0.499009188 |

Five alternating cohorts use 100 measured samples per implementation and cohort
on CPU 0. The workload performs one million reductions while runtime-defined
identity functions return the same two Future handles. The false condition
selects the scalar path; i32 results widen to i64. The independent checksum is
`n*(n-1)/2 + 7*n`, or `500006500000` for the measured count. Counts 0, 1, 15 and
103 are separately exercised on both implementations.

The native reference uses goroutines, typed result storage, an atomic completion
flag and a completion channel only when unresolved. It has no artificial
interface or noinline barriers. Both implementations retain task publication,
memoization and the same reduction. Cold launch, dynamic compilation and warmup
are excluded from the measured method; the raw records retain those phases.

The paired cohort ratios are
0.501808365, 0.499484572, 0.519892483, 0.493200430, 0.481221099.
The descriptive paired 95% t interval is [0.481624628, 0.516618152]. The whole timed
phase has no JIT compilation, invalidation or compilation span within a 2 ms
clock margin, and no monitored outside build/test activity. All measured and
excluded warmup checks pass. This qualification covers this workload and compiler
only. The preceding 85 checksum smokes are unranked on this compiler.

`timing1` is phase-clean against an earlier reference that read a closed channel
on every observation. Its selected-reference qualification is explicitly false.
The selected run is `timing2`, using the atomic fast path. Keep both raw runs.

## Reproduction and retained artifacts

Workspace: `/var/tmp/able-graal-future-context1`.
Selected compiler SHA-256: `a2e48d6f74a9aba3deb30ea189a05f74160fb4b617706ef619021c1c908b69eb`.
Selected Go reference CLI SHA-256: `aef2dd4731dbd1724e2beb8a26ad5d2e24a3c6bde8c76abe0e784853efa029fc`.

Use `env.sh`, `freeze1.py` through `freeze4.py`, `source_guard4.py`, the retained
full-suite JSON logs, `exact1.py`, `counters2.py`, and `run_primary2.py` for the
recorded scopes. `timing2/plan.json` pins the harness, input sources and class
files. The primary report retains warmups by implementation, raw phase clocks,
all samples, compiler digest, installation time and runtime-generated artifacts.
`root-runner1.log` records the missing new opcode category; `root-runner2.log`
passes that check and retains the three historical spec-fingerprint failures.
The historical operation profiles were not recollected or rewritten.

Published manifest:
[2026-10-31-graal-future-value-contexts-source-manifest.json](2026-10-31-graal-future-value-contexts-source-manifest.json).
The sibling evidence directory contains the selected source archive, complete
logical artifact index, raw evidence archive and publication audit. Runtime
caches are excluded; required generated classes/JARs and their CRC checks are
retained. The preceding canonical Future payload manifest is the immutable base.

Design: [Future value contexts](../../design/graalvm-future-value-contexts.md).
