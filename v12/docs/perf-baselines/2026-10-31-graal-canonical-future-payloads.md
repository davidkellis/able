# GraalVM canonical Future payload checkpoint — 2026-10-31

Full v12 conformance and universal warmed time <=1.02x native Go are **not
established**. The qualified result below applies to one workload on one compiler.

Compiler: `00cfc6e3f7d62b26b4077ffa11aa87a1a8012c22630d098101080ab85a36f36b`.
Spec: `ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.
[Design](../../design/graalvm-canonical-future-payloads.md).
[Source/evidence manifest](2026-10-31-graal-canonical-future-payloads-source-manifest.json).

## Correctness and closure

| Check | Result |
| --- | --- |
| Full JVM short | 651.123 seconds; 2061 pass events |
| Fresh strict treewalker | 224.845 seconds; 3218 pass events |
| Fresh strict bytecode | 216.502 seconds; 3218 pass events |
| Final shared fixture | 78 lines; all three runtimes pass |
| Compatibility | 427/460; all preceding 459 sources/oracles/statuses unchanged |
| Remaining corpus rows | 9 compile errors, 3 output mismatches, 10 unverified diagnostics, 11 unverified setups |
| Normative heading review | All 227 remain unverified |
| Checksum smokes | 85 pass; 170 warmup and 850 measured checks; unranked timings |
| Pinned benchmark inputs | 203; all preceding 201 unchanged |
| Exact JVM probes | 35/35 pass; Go 29/35 in each mode, retained separately |
| Invariant Future signatures | Four reject |
| Accepted mutation controls | Ten fail, without build failures |
| Source closure | 7163 inputs; 757 compiler-package inputs accounted |
| External runtime/stdlib inputs | 543 unchanged |
| Closed rebuild and scoped vet | Pass |
| Root runner | Same three historical spec-fingerprint failures |

The final fixture adds explicit void task tails and goroutine executor metadata.
The initial full JVM suite and corpus preceded that fixture text revision;
current-fixture checks repeat on the byte-identical compiler. The corpus admission
replaces only this newly introduced row from its fresh 20-second replay. It does
not normalize or alter any preceding row. Original serial/nil-stub failures and
all rejected attempts remain retained.

## Native comparison

`dynamic_future_payload_abi` installs a producer and observer at runtime. Static
code obtains a typed Future with reordered anonymous union payload, retains an
alias, then repeatedly calls the dynamic observer. Each observer reads the
memoized task result. The native Go counterpart uses one goroutine, a result
struct and a closed completion channel; no interface boxing or noinline barrier
is imposed on Go. The independent checksum is `n*(n-1)/2 + 7*n`, or
`500006500000` for the fixed million-iteration input.

| Implementation | Mean time per measured call |
| --- | ---: |
| Native Go | 13949698.272 ns |
| GraalVM Able | 1787601.940 ns |
| JVM / Go | 0.128146279951 |
| Descriptive paired 95% t interval | 0.126726467790–0.129572186144 |

Five alternating process cohorts, CPU 0, 100 samples per implementation/cohort.
JVM warmup is 10000 calls per cohort. Native Go receives 100 cache/scheduler
warmups; its code is already compiled. The actual commands and per-implementation
counts are retained. All 50500 excluded warmup and 1000 measured checks match.

Quiet admission observes 60 seconds without build/test work. Monitoring covers
the entire measurement. JVM XML logs, sample clocks and compilation spans show
no compilation or invalidation overlapping the measured phase, including a
2 ms boundary margin. All five cohort ratios and the upper interval meet 1.02.
Native allocation observations and unavailable virtual-thread observations remain
raw data; no zero-allocation claim is inferred from unavailable counters.

The first run uses 1000 warmups per implementation/cohort. ConcurrentHashMap and
DecimalDigits JDK compilation spans overlap each JVM measured phase, so that
whole run is unqualified. Its samples are retained rather than pooled with the
selected run. The prior compiler fails the workload contract and receives no
performance score. None of the preceding 84 workloads inherits this qualification.

## Reproduction and open work

Workspace: `/var/tmp/able-graal-future-payload-abi1`.
Closed overlay: `overlay3.json`; source chain: `source-closure3.json`.
Full checks: `checks1.json` and `checks3.json`; final fixture: `fixture-corpus3.json`.
Admission: `canonical-admitted3.json`; smokes: `smokes85-final1.json`.
Exact runs: `exact-jvm1.json`; controls: `counters1.json`, `graph-counter2.json`.
Qualified measurement: `timing2/plan.json`, `timing2/primary.json`,
`timing2/review.json`, `timing2/primary-monitor.json`; rejected run: `timing1/`.
The source archive and artifact inventory are linked by the manifest above.

Indexed postfix propagation as a Future member receiver still rejects, while
both Go modes pass. False Boolean Futures disagree across static/dynamic JVM
conditions and Go handle truthiness. These exact reproducers remain in
`open-probes1.json`. Other nominal conversions, private proofs, dynamic contexts,
full normative review and complete current-compiler speed coverage remain open.
