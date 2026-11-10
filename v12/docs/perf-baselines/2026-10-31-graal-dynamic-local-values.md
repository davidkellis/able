# Stored dynamic values — 2026-10-31

Unannotated dynamic-call results now preserve their actual values through local
bindings, rebinding and captures. Primitive operators use checked native lowering;
scalar arguments and statically selected nominal operator arguments receive
checked projections. Stored Futures retain their handles and producer-owned
value decoders until a consumer requests the implicit value view.

Full JVM short passes (523.443s, 2095 pass events).
Both full strict Go suites pass (220.649s treewalker,
211.777s bytecode; 3233 pass events each).
The shared fixture checks 47 output lines. Compatibility is 432/465, preserving
all preceding 464 sources, expectations and statuses. Nine compile errors, three
output mismatches and 21 diagnostic/setup-unverified fixtures remain. All 91 checksum smokes
pass with 220 inputs, preserving the preceding 214. Smoke timings are unranked.
Four exact programs agree across three runtimes; eight mutation controls build
and fail their intended probes. Five Future/scalar edges and the malformed-return
ABI oracle pass. Scoped vet and pinned cached byte-identical rebuilds pass.

dynamic_local_values: 0.685188x native Go, descriptive paired 95% interval 0.660501–0.710981; meets 1.02 in every cohort and the upper interval.
dynamic_local_arithmetic: 0.636618x native Go, descriptive paired 95% interval 0.629480–0.643764; meets 1.02 in every cohort and the upper interval.
Each result applies only to this compiler and workload. Qualification requires
quiet admission, whole-host monitoring and a nested JIT phase audit. Each window
checks 100500 excluded warmup calls and 1000 measured calls in five paired cohorts.
No qualification transfers to the preceding 89 workloads.

Dynamic method/index/callable dispatch, runtime-dependent overloads,
generic exports, retired nominal generations and relative namespaces remain
open. All 227 normative heading reviews remain unverified. The root runner still
has three historical spec-fingerprint failures. Full v12 implementation and the
universal warmed runtime <=1.02x equivalent native Go goal remain unmet.

| Workload | Native Go ns / million | GraalVM ns / million | JVM / Go |
| --- | ---: | ---: | ---: |
| dynamic_local_values | 575683.294 | 394451.538 | 0.685188 |
| dynamic_local_arithmetic | 443402.488 | 282277.866 | 0.636618 |

Both references use ordinary inlinable native Go functions, native scalar storage
and the same loops. The capture row includes the same variable and closure; the
numeric row includes the same += accumulator. There is no added Go boxing,
reflection or artificial dispatch. Definitions and replacement happen before
warmup. Independent checksums are m*(m+6), m=(n+1)//2, and n*(n-1)/2+7*n.
Both implementations pass eight boundary-count checks for each workload.

Five independent paired process cohorts alternate execution order on CPU 0.
Each cohort excludes 20000 JVM and 100 Go warmups and measures 100 calls per
implementation. Every warmup and sample verifies its checksum. Startup,
installation and dynamic compilation are recorded separately. Descriptive
intervals reflect only these five cohorts, not arbitrary programs or machines.

Raw evidence is /var/tmp/able-graal-dynamic-local-values1/timing1 and timing-num1:
primary.json, plan.json, primary-monitor.json, per-cohort JVM XML and review.json.
The nested phase audit covers compilation/invalidation events and task spans
with a 2ms margin. A 60-second quiet admission and whole-host monitor are required;
20ms excluded pauses separate setup/teardown. An unqualified window earns no
performance result. The original pilots and 91 checksum smokes remain unranked.
Earlier workloads retain their original compiler scopes and were not requalified.

The capture workload fails compilation on the preceding compiler and receives
no prior speed score. The numeric prior check is retained as correctness evidence
only. The source manifest and archive retain the final compiler, overlays, exact
programs, all full/focused logs, negative controls, ABI oracle, alternate cache
builds, failed attempts and generated dynamic units. Cold executable hashes differ;
905 generated class payloads agree on four exact probes. Pinned cached rebuilds
are byte-identical. See [the design](../../design/graalvm-dynamic-local-values.md).
