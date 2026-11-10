# Runtime generic export measurements

Date: 2026-11-05. Compiler SHA-256: `0caf35f7d781b4685f05cdacea96e484c5512aa8707f2eb4a6f022530bf898a4`.
Source: `/var/tmp/able-graal-handler-returns-xlgwba20/source4.json`; raw evidence: `/var/tmp/able-graal-handler-returns-xlgwba20`.
Full v12 conformance and the universal warmed 1.02x target remain unfinished.

The new payloads call a foreign runtime-defined generic identity with either a
known bool or an open value carrying producer-owned type metadata. Native Go
uses its ordinary generic identity, the same predicate and signed-i64 wrapping
sum. Every sample uses 100,000 iterations, checked against the independent
odd-index sum `floor(max(n,0)/2)^2`. The other six rows retain their preceding
source/native oracles and get fresh measurements on this compiler.

| Workload | JVM / native Go mean | JIT clean | Disposition |
| --- | ---: | --- | --- |
| scoped_predicate | 0.202052x | yes | qualified |
| eager_operator_returns | 0.079375x | yes | qualified |
| call_operand_returns | 0.081728x | yes | qualified |
| open_callable_spawn | 0.057817x | yes | qualified |
| foreign_predicate | 0.214864x | yes | qualified |
| foreign_mixed_format | 0.165001x | yes | qualified |
| dynamic_generic_exports | 0.203060x | yes | qualified |
| dynamic_generic_open | 0.220733x | yes | qualified |

Each primary window retains five process cohorts and 1,000 samples per
implementation/cohort. Go has 100 excluded warmups. JVM has 20,000, except
open_callable_spawn with 200,000. Installation, source compilation and launch
are outside the warmed call measurement. Clock-correlated JIT review examines
all compilation spans and relevant events within a 2 ms margin and verifies
active Graal guest workload methods. Descriptive paired-cohort 95% t intervals,
every cohort and checksum are retained; a mean alone cannot qualify a row.
Normal host activity is permitted without filtering cohorts. The two small
generic pilots are unranked correctness/preflight records.

The recorded wrapper bounds heap/metaspace/code cache. Benchmark command flags
select 512 MiB heap and one active processor on CPU 2; validation uses 384 MiB
heap and two active processors. All jobs share the verified 3 GiB cgroup,
2 GiB high watermark, zero swap and 8 GiB host reserve. The largest observed
session scope is 1.542 GiB; no observed scope OOM events. General Able tasks
retain virtual threads. A fair cold compiler permit parks waiters; warmed calls
bypass it. No benchmark-specific lowering or production scheduler override.

Full JVM: 3301 terminal passes/2 skips. Each strict Go mode:
3268 passes/3 skips. Frontends: 835 passes/1 skip.
Inventory coverage, previous case statuses, scoped vet and identical cold build
are checked. Individual terminal tests remain below one minute. Corpus counts:
`{"compile_error": 9, "diagnostic_unverified": 10, "pass": 495}` over 514 fixtures,
with two executions of each compiled fixture. This is not a complete normative
review. Native AOT and wrapper outcomes are recorded separately in the report.

Primary JSON, raw JSONL and JIT XML remain available in verified compressed
archives where applicable; `cleanup4.json` binds their original and compressed
hashes. Reviews are under `qualification4/*/review1.json`. Earlier compiler
windows and historical 132 checksum rows do not transfer to this compiler.
Other applications, concurrent/IO paths and unsupported contexts are unqualified.
See [design](../../design/graalvm-dynamic-generic-exports.md) and
[validation](../graal-dynamic-generic-exports-2026-11-05.json).
