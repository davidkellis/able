# GraalVM generic Apply — 2026-11-04

Compiler `a1f3eb86133d834ce298ed2dc8458847f9b288e2a36d182d9ef4b422b8da51c6` matches the frozen cold rebuild.
Raw evidence: `/var/tmp/able-graal-open-spawn-jsmere6d`.
JDK 25.0.4-graal / Go 1.26.5; normal host activity is permitted.

| Current workload | Able / Go mean | Cohorts ≤1.02 | Interval upper | Result |
|---|---:|---:|---:|---|
| Generic Apply identity | 0.149764 | 5/5 | 0.168286 | Qualified |
| Result propagation | 0.916061 | 3/5 | 1.181183 | Unqualified |
| Indexed assignments | 1.385307 | 0/5 | 1.610964 | Unqualified |
| Checked field/local stores | 0.512260 | 5/5 | 0.559213 | Qualified |
| Open field writes | 0.332686 | 5/5 | 0.400134 | Qualified |
| Open returned field mismatches | 0.323445 | 5/5 | 0.422310 | Qualified |
| Open Future polling | 0.182749 | 5/5 | 0.256232 | Qualified |
| Wrapped await | 0.985575 | 3/5 | 1.165971 | Unqualified |

5/8 windows qualify. All five paired cohorts must meet 1.02, the descriptive
95% paired interval upper must meet 1.02, and the complete phase must be JIT-clean.
All samples and misses remain. Initial warmup is excluded and checksummed.

The new generic Apply workload runs one million iterations through a concrete
identity and a captured Apply interface. Accumulation explicitly wraps in both
Able and Go. This isolates generic dispatch; it does not qualify arbitrary
checked arithmetic. Go uses an ordinary generic function because Go methods
cannot add their own type parameters. The Go compiler diagnostic confirms
identity inlining and interface devirtualization; no noinline or avoidable
boxing was added. Independent native controls cover counts 0,1,2,7,37 and 1000000.
The previous Able compiler cannot compile this callable syntax, so it has no
score on this row. The new row averages 0.149764x native Go.

Each window has five alternating cohorts pinned to CPU 2. JVM flags are
`-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`. Excluded JVM warmups/samples:
generic Apply 20000/1000; indexed, checked stores and propagation 200000/10000;
await 50000/10000; fields/polling 200000/100; mismatch 20000/100. Native Go has
100 excluded warmups per cohort. Counts, native references and oracles for the
preceding seven windows are unchanged. All 341 previous benchmark inputs match;
three inputs add generic Apply. The short cold/new-input check is retained and
unranked, as are all 129 checksum rows (258 warmup/1290 sample payloads).

The eight selected compiler/native pairs contain 5454000 warmup and 413000 sample
payloads. Paired preceding-compiler propagation/indexed runs bring the totals to
7454000 and 513000; all match.
Active Graal-compiled workload methods are present before every selected phase.
39/40 current phases and 9/10 preceding phases are JIT-clean.
PrintStream.writeln compiles/invalidates in current indexed cohort 0 and preceding
indexed cohort 3. That entire window stays unqualified; its raw 1.385307x
mean is not a qualified steady-state result. Propagation averages
0.916061x but misses cohort/interval gates.
Wrapped await averages 0.985575x but also misses two cohort limits
and the interval gate. Both paired current/preceding descriptive intervals cross 1; no speed change
is established. No earlier compiler score transfers to this compiler.

Separate indexed diagnostics use the preceding compiler and ordinary 10000 input.
The first JFR window has only two execution samples. A longer 100000-sample
recording retains 120000 matching checksums; 247 sample-phase execution events
include 103 first guest frames in specialized step and 98 in Program.known.
There are 133 allocation samples, including FieldValue.assign through semantic
set/Array.set_result, and three GC pauses. Sampling weights are estimates,
not exact allocation counts. Throwable totals plateau at 78 in that recording.
A separate inlining trace retains 21000 matching checksums. Graal's later phase
inlines FieldValue.assign and setter helpers but leaves displayed Program.known
calls with an unspecified refusal reason. Initial parser refusals alone do not
show final inlining. These instrumented runs are diagnostic, with no native
qualification or selected optimization derived from them.

Full v12, representative concurrent/IO/host application qualification and the
universal warmed 1.02x target remain unestablished.

[Validation](../graal-generic-apply-2026-11-04.json) and
[implementation/next steps](../../design/graalvm-generic-apply.md).
