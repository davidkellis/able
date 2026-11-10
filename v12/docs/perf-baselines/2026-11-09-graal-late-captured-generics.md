# Late captured generic override versus native Go

Date: 2026-11-09. Compiler `b308cad23f4032824d4629d8a11a1935559a36f75e40f606e2974a01062b2a3c`.

| Workload | Native Go ns/call | Graal ns/call | Graal / Go | Qualified |
|---|---:|---:|---:|---|
| 1000 captured override steps | 1828.441 | 506.439 | 0.276978 | yes, this artifact/workload |

Equivalent standalone Go source: `../../graal/benchmarks/late_captured_generics/reference.go`.
Able source/adapter: `../../graal/bench_late_captured_generics.py`.

Five paired cohort ratios: 0.287533, 0.274021, 0.288927, 0.278612, 0.257193.
Descriptive paired 95% interval: [0.26134808030397794, 0.29316645892709137].
All five cohorts, the upper interval and recursive JIT-phase review meet 1.02.
Native Go uses normal optimization; it can devirtualize and inline. It is not an
Able-to-Go program. Per-call state reset and the whole guest accumulation loop
are timed; source loading, initial dynamic definition/specialization and JIT warmup
are excluded and retained separately. Counts/checksums reset on every call.

The independent wrapping oracle is 7*n+(n-1)*n*(n+1)*(n+2)/24+7+(n-1)*n*(n+1)/6
for n>=0, converted modulo 2^64. Counts<=0 yield 7. A warm check also covers 18
input changes, including 200000 (overflow wrapping), on the exact timed JAR.

Raw rows, XML logs, native sources, artifact inventory and phase review are under
`/var/tmp/able-graal-captured-slots-3wj2tpwn/qualification`; `review.json` and `graal-compiler-proof.json` pin those inputs.
All 1600500 warmup and 40000 timed payload rows are checked. Each JVM receives
320000 excluded warmups and Go receives 100. Normal host activity is permitted;
all cohorts remain included. The original serial resource wrapper applies.

This qualifies one new path. Full v12 and the application-wide performance target
remain open. Previous cleanup 0.120096x and pipe 1.683318x retain their preceding
compiler scopes. See `../../design/graalvm-late-captured-generic-source.md` and `../graal-late-captured-generics-2026-11-09.json`.
