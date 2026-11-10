# Producer-private UFCS versus native Go — 2026-11-07

The selected compiler qualifies this narrow workload at **0.713958712x** the
elapsed time of equivalent handwritten native Go, excluding initial warmup.
Mean times are 449,185 ns (Graal) and 629,147 ns (Go). The paired descriptive
95% interval is **0.629640304–0.799719406**; maximum cohort ratio is 0.835266082.
All five timed JIT windows are clean, with active compiled guest code.

Five cohorts use 40,000 excluded JVM warmups, 100 excluded Go warmups and
1,000 measured calls per implementation/cohort. All 200,500 warmup and 10,000
measured checksums equal 500000500000000000. The runtime-defined producer and
consumer perform the same one-million-iteration counter/helper computation as
the standalone Go source built with native go build, without Able-to-Go code.
Normal host activity is allowed and every cohort is retained.

Compiler SHA-256: b616797d0ed6f0ec8efccbeaac7bb2f1f9f9c044d61216c7b77e980dce4d453a.
Raw primary/review data: /var/tmp/able-graal-producer-ufcs-f8tvzzya/qualification-ufcs2/.
Native ELF/source identities: native-artifacts4.json and primary.json.
The earlier compiler2 experiment remains unselected after a Go bytecode
regression was found and repaired; its raw records are retained.

This is one newly qualified row, not a refreshed application-wide scorecard.
Concurrent/IO costs and full v12/native-Go application acceptance remain open.
See [design](../../design/graalvm-producer-ufcs.md) and
[validation](../graal-producer-ufcs-2026-11-07.json).
