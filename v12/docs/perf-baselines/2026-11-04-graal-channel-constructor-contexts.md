# GraalVM channel constructor contexts — 2026-11-04

Compiler `78aebddfe52aa53847790768c037149e0b2c40041c2a3d8f521bfb6996f44c11` matches frozen cold and final-source rebuilds.
JDK 25.0.4-graal / Go 1.26.5. Normal host activity is permitted.
Raw evidence: `/var/tmp/able-graal-channel-contexts-9p354bpj`.

| Current workload | Able / Go mean | Cohorts ≤1.02 | Interval upper | Result |
|---|---:|---:|---:|---|
| Private channel round-trip | 0.037348 | 5/5 | 0.059274 | Qualified |
| Indexed assignments | 1.491977 | 0/5 | 1.718682 | Unqualified |
| Result propagation | 0.905881 | 3/5 | 1.134192 | Unqualified |
| Wrapped await | 0.870840 | 5/5 | 0.989733 | Qualified |
| Generic Apply identity | 0.161858 | 5/5 | 0.165872 | Qualified |
| Checked field/local stores | 0.519431 | 5/5 | 0.598334 | Qualified |
| Open field writes | 0.325985 | 5/5 | 0.373263 | Unqualified |
| Open returned field mismatches | 0.359029 | 5/5 | 0.401799 | Qualified |
| Open Future polling | 0.299836 | 5/5 | 0.538306 | Qualified |

6/9 current windows qualify. Unqualified: index_assignments, dynamic_result_propagation, dynamic_field_writes.
All five paired cohorts and the descriptive 95% paired interval upper must meet
1.02, with no compilation/invalidation events or spans in the timed JVM phase.
Library/harness activity counts, with 2ms margins. No earlier score transfers;
means alone do not pass. No compiler optimization gain is established.

Indexed assignments miss every cohort and also have one dirty JVM phase.
Propagation misses two cohorts and the interval upper. Field writes meet all
ratio gates but the second cohort has a TimestampedBench OSR uncommon trap and
invalidation during the measured phase. That complete window stays unqualified.

The new private channel row constructs a fresh buffered capacity-one channel per
call, sends and receives count values, checks closed reads and wraps the sum.
The equivalent native Go reference uses ordinary make/send/receive, independent
Go arithmetic and normal compiler optimization. No forced boxing, noinline,
artificial escape or Able-specific primitive replacement is added to Go.
This private shape permits JIT escape analysis; it does not qualify shared-task
handoff, scheduler throughput, cancellation, fairness or goroutine parity.
Seven independently compiled native controls and seven post-warmup varying JVM
counts pass, after 10001 alternating checked calls.

The provisional 20000-warmup window measured 0.035234x, but library JIT activity
keeps it unqualified. Its compiler/source/rebuild and complete window remain.
The final window uses 50000 excluded JVM warmups, 1000 samples and five cohorts;
its mean is 0.037348x. All five phases are clean.
Changing warmup does not discard the original result.

The prior eight recipes and 344 inputs are unchanged. Indexed/propagation/checked
stores use 200000/10000 JVM warmups/samples; await 50000/10000; generic Apply
20000/1000; fields/polling 200000/100; mismatch 20000/100. Native Go has 100
excluded warmups per cohort. CPU2, alternating cohorts, flags `-Xbatch
-XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`. Indexed, propagation and await
also compare the preceding selected compiler.

Selected/native pairs retain 5704500 warmup and
423000 sample payloads. Including preceding comparisons:
7954500 warmup and 573000
samples, all correct. Active Graal guest/workload methods precede every phase.
43/45 selected and 13/15 preceding
phases are JIT-clean. Every phase, event, span and raw payload is retained.
The separate 130 short checksum rows pass; their timings remain unranked.

Full v12 and universal warmed execution within 1.02x Go remain unmet.
[Validation](../graal-channel-constructor-contexts-2026-11-04.json) and
[implementation](../../design/graalvm-channel-constructor-contexts.md).
