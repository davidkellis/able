# Guarded native integer bounds — paired native Go replay

Compiler: `07ba062680286e645d1d6dee8e59d0aef7500b79c48be0ea5c9ac5e3026818a9`.
Source: `/var/tmp/able-graal-open-bound-profile-3k5ypl8d/source1.json`.
Baseline: equivalent standalone handwritten native Go built by ordinary `go build`.

| Iterations | Native Go mean ns | Preceding compiler ns | Selected compiler ns | Selected / Go | Descriptive paired 95% interval | Clean JIT windows | <=1.02x qualified |
| ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| 100000 | 62627 | 66390 | 63369 | 1.011850 | 0.862599–1.161150 | 5/5 | No |
| 1000000 | 585221 | 694137 | 548304 | 0.936918 | 0.893615–0.980607 | 5/5 | Yes |

The million-iteration row qualifies on this exact compiler, source and input.
Its five ratios are 0.932047, 0.923195, 0.998608, 0.917163 and 0.914542.
The smaller row does not qualify: two cohorts are 1.135026x and 1.145596x.
A mean within 1.02x does not hide those misses. Both implementations have
clean timed JIT windows in all five cohorts at both sizes.

Paired mean elapsed time is 4.5502% lower at 100000 iterations and
21.0093% lower at one million. These effects are variable: the
trial/predecessor paired descriptive intervals include 1.0 at both sizes.
Three of five small and four of five large cohorts are faster than the
predecessor; every cohort is retained. The native-Go qualification above
does not depend on claiming a significant universal predecessor speedup.

Both sizes use byte-identical unannotated Able and Go source programs.
One independent task receives the count through an unbuffered channel,
its pending Future is retained by the original producer helper, then the
caller joins once and runs the counter/default/private-helper arithmetic.
Go uses concrete helpers, a goroutine and channels. The independent wrapping
checksum oracle is n*n*(n+1)/2.

At 100000, each JVM has 80000 excluded warmups and Go has 100; all 800500
warmup and 15000 measured checksums pass. At one million, each JVM has 40000
excluded warmups and Go has 100; all 400500 warmup and 15000 measured
checksums pass. Each implementation has 1000 measured samples per cohort.
The same timestamped collector, carrier holds, phase-label pre-warms and
2ms JIT review margin are preserved. Only benchmark JVM processes receive
120s to finish the larger initial warmup; unit roots stay at 59s and fixture
children at 50s. Launch, installation and warmup remain separate.

All runs pin canonical stdlib sources before the first job, permit normal
host activity and use CPU 0 with one logical processor. Java uses the SDK
binary with -Xbatch -Xms128m -Xmx512m within the same serial 3 GiB/zero-swap
scope. No quiet-host gate or discarded cohort is used.

The three application controls pass checksums. Of 1343 class instances,
1340 match the predecessor after only literal compiler-path normalization;
the existing bound guard gains its identity method once per application.
These controls are unranked and do not refresh older buffered 0.945192x,
rendezvous 1.308910x or pipe 3.343170x timing scopes. Full normative v12
and application-wide native-Go acceptance remain incomplete.

[Implementation and validation](../../design/graalvm-open-integer-bound-profiles.md).
