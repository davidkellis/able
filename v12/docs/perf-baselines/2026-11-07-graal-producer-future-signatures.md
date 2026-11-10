# Producer-private Future signatures — native Go replay

Compiler: `09b75a1bc5a389496136c17e133beca1107ff66682e53787f4b4fc54f8d3a59e`.
Source: `/var/tmp/able-graal-producer-future-pu645gj4/source4.json`.
Baseline: standalone handwritten native Go compiled by ordinary `go build`.

| Workload | Iterations | Native Go mean ns | Graal mean ns | Graal / Go | Descriptive 95% interval | Clean timed JIT windows | <=1.02x qualified |
| --- | ---: | ---: | ---: | ---: | --- | --- | --- |
| Unchanged aliased private helper control | 1000000 | 634898 | 452095 | 0.712075 | 0.619623–0.807784 | 5/5 | Yes |
| New unannotated Future handoff and counter calculation | 100000 | 59348 | 97720 | 1.646567 | 1.590282–1.703038 | 4/5 | No |

The new program starts an independent task receiving a count through an
unbuffered channel. An imported default passes its pending Future through its
original private helper before the caller sends the count, joins the result and
executes the wrapping counter/helper loop. Native Go uses direct goroutines,
channels and concrete helpers with the same handoff and arithmetic. The Able
program has an unannotated loop bound; no typed replacement is used for this row.

Each completed row retains five alternating cohorts, 40000 excluded JVM warmups,
100 Go warmups and 1000 measured samples per implementation per cohort. Every
row validates 200500 recorded warmup and 10000 measured checksums. The independent
oracle is wrapping n*n*(n+1)/2: 500000500000000000 at one million iterations and
500005000000000 at one hundred thousand. Every cohort and raw stream is retained.

The first million-iteration Future attempt exceeded the existing 60s child
limit after 12134 JVM warmup records. It has no measured JVM samples and remains
unqualified. The complete smaller-input replay uses identical Able and native
Go source bytes. Its fourth cohort contains scheduler/virtual-thread compilation
activity; it also exceeds the elapsed target. Neither the timeout nor that
cohort is dropped. The scalar control does not qualify the Future program or
estimate an improvement over historical timings.

Both runtimes use CPU 0 and one logical processor. Actual benchmark Java uses
the SDK binary with -Xbatch -Xms128m -Xmx512m inside the verified 3 GiB/zero-swap
scope. Compile/test wrappers have separate smaller limits. Normal background
host activity is permitted. Installation, launch and initial warmup retain
separate records outside the sample clocks.

The three unchanged application controls have matching checksum smokes and
1331 unchanged class instances after normalizing only the literal compiler
path; nine instances of three intentionally changed shared runtime classes are
listed separately. These are unranked controls. Earlier buffered 0.945192x,
rendezvous 1.308910x and pipe 3.343170x results keep their original compiler
scopes and are not refreshed. Full v12/application-wide acceptance is incomplete.

[Implementation and validation](../../design/graalvm-producer-future-signatures.md).
