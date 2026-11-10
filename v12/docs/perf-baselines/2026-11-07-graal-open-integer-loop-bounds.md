# Private open integer loop bounds — native Go replay

Compiler: `3b81e511b609022da84874d5880b96abd264dbf45cd38e9cea022158699dc284`.
Source: `/var/tmp/able-graal-primitive-comparison-id998rp3/source4.json`.
Baseline: equivalent standalone handwritten native Go compiled by ordinary `go build`.

| Iterations | Native Go mean ns | Graal mean ns | Graal / Go | Descriptive paired 95% interval | Clean timed JIT windows | <=1.02x qualified |
| ---: | ---: | ---: | ---: | --- | --- | --- |
| 100000 | 59378 | 69880 | 1.176866 | 0.846217–1.510189 | 5/5 | No |
| 1000000 | 588363 | 995518 | 1.692013 | 0.859589–2.519894 | 5/5 | No |

At 100000 iterations the preceding Future compiler averages 108370 ns.
The selected compiler's paired mean elapsed time is 35.5173% lower; every
trial cohort is faster than its corresponding predecessor cohort. Both versions have clean
timed JIT windows. This improvement does not qualify the native-Go target.

Both sizes use byte-identical unannotated Able and Go sources. Each invocation starts
one independent task receiving a count through an unbuffered channel, retains its
pending Future through the original producer helper, joins once and runs the real
counter/default/private-helper loop. Go uses concrete helpers, a goroutine and channels.

The 100000-iteration paired row retains 80000 excluded warmups per JVM, 100 Go
warmups and 1000 measured samples per implementation/cohort. All 800500 warmup
and 15000 measured checksums pass. At one million, the selected JVM has 40000
excluded warmups, Go has 100 and both have 1000 samples in each of five cohorts;
all 200500 warmup and 10000 sample checksums pass. The independent wrapping oracle
is n*n*(n+1)/2. Every cohort and raw stream is retained; no host-quietness gate is used.

A separately retained million-iteration attempt timed out during its 60s warmup
budget and has no measured JVM samples. The accepted replay gives only benchmark
JVM processes 120s for excluded initial warmup. Unit roots remain limited to 59s
and fixture children to 50s. No sample clock, source, work count, checksum or JIT
qualification rule changes. A collector setup error and an unpinned/cancelled
replay remain separate from the accepted results.

Accepted jobs use an explicit override to the frozen canonical stdlib. Earlier
stage4 validation/provisional timings used a fresh home missing that override
and are rejected environment evidence. The compiler and program sources are unchanged.

Both runtimes use CPU 0 and one logical processor. Benchmark Java uses the SDK
binary with -Xbatch -Xms128m -Xmx512m inside the same verified 3 GiB/zero-swap
scope. Installation, launch and initial warmup retain separate records.

The three complete application controls preserve all 1340 preceding class
instances after normalizing only the literal compiler path, add the guard class
once per application, and pass unranked checksum smokes. They do not refresh the
older buffered 0.945192x, rendezvous 1.308910x or pipe 3.343170x timing scopes.
Full normative v12 and application-wide native-Go acceptance remain incomplete.

[Implementation and validation](../../design/graalvm-open-integer-loop-bounds.md).
