# Imported spawn measurements

Date: 2026-11-05. Compiler SHA-256: `47f0107ff356314b4601d1041b901d169e9f57c16ab3157b6b54c22c76b54791`.
Source: `/var/tmp/able-graal-imported-spawn-dc7uvrea/source8.json`; raw evidence: `/var/tmp/able-graal-imported-spawn-dc7uvrea`.
Full v12 conformance and the universal warmed 1.02x goal remain unfinished.

The three new rows cover 128 tiny imported calls and two 100,000-iteration
private scalar workers, one with explicit generic arguments and one with open
semantic arguments. Native Go uses goroutines/channels and an ordinary generic
worker. Independent wrapping-i64 triangular sums check every record: n(n+1)/2
for tiny calls, n(n-1)/2 for the workers. The earlier eight controls retain their
source/native oracles and receive fresh measurements on this compiler.

| Workload | JVM / native Go mean | JIT clean | Disposition |
| --- | ---: | --- | --- |
| scoped_predicate | 0.205104x | yes | qualified |
| eager_operator_returns | 0.080867x | yes | qualified |
| call_operand_returns | 0.079582x | yes | qualified |
| open_callable_spawn | 0.059317x | yes | qualified |
| foreign_predicate | 0.203778x | yes | qualified |
| foreign_mixed_format | 0.169031x | yes | qualified |
| dynamic_generic_exports | 0.210232x | yes | qualified |
| dynamic_generic_open | 0.221896x | yes | qualified |
| imported_spawn_call | 0.000691x | yes | qualified |
| imported_spawn_generic | 0.147294x | yes | qualified |
| imported_spawn_open | 0.148892x | yes | qualified |

Each row retains five process cohorts and 1,000 samples per implementation and
cohort. Go has 100 excluded warmups. JVM has 200,000 for the three imported-spawn
rows and open_callable_spawn; the other controls have 20,000. Installation,
source compilation and launch are outside warmed call timing. Clock-correlated
JIT review checks all compilation spans and relevant events within a 2 ms margin,
including active Graal guest methods. A 200 ms carrier hold precedes the last
10,000 warmups, and periodic 20 ms holds occur outside timed calls. These are
per-call latency measurements; end-to-end throughput is not inferred from them.
Every checksum and cohort, paired ratios
and descriptive paired 95% t intervals are retained. Normal background activity
is allowed without filtering cohorts.

Earlier generic/open workers missed 1.02. JFR and emitted bytecode identified
loop/poll overhead. A registry-check reorder regressed and was rejected; the
selected general scheduler remains unchanged. Proved private scalar chunking
retains every operation/store and charges each completed iteration, while
removing the per-iteration budget branch. General tasks retain virtual threads;
only the existing closed bounded pure-call proof admits its existing fast lane.
No source/benchmark/container name selects a lowering or scheduler policy.

The corrected final compiler also preserves known local Future payloads and
explicit aggregate/callable spawn result contexts. Earlier compiler windows
in qualification1/2/3 remain unselected, including passing means that cannot
transfer after a compiler change. Unranked preflights are correctness records.

All heavy jobs share a verified 3 GiB hard/2 GiB high cgroup, zero swap and an
8 GiB host reserve. Validation uses 384 MiB heap/two active processors; benchmark
flags select 512 MiB/one active processor on CPU 2. Peak observed scope is
1.519 GiB; no observed scope OOM events. No process-wide memory guarantee
is made for arbitrary unbounded user programs.

Full JVM: 1359 roots/3342 terminal passes, 2 skips. Each strict Go mode:
3276 passes/3 skips across all 1688 roots and 16 fresh exec batches.
Frontends: 835 passes/1 skip. All preceding IDs/statuses remain;
every terminal case is below one minute. Scoped vet and a byte-identical cold
build pass. Corpus: 496/515, preserving the previous 514
source/oracle/status entries. The new 12-line shared spawn fixture passes.
All 5675 live/frozen inputs match; 31 changed/new inputs; eight old seals match.

The new shared fixture fails native Go AOT compilation with undefined label
__able_tmp_286. The auxiliary native Go AOT fixture exits 1; the required root wrapper
exits 1 with three historical spec-fingerprint failures. Their complete diagnostics are retained separately in
`separate-evidence6.json`. Earlier native AOT array aliasing, completion/label
and serial-Future gaps remain tracked. Historical wrapper fingerprints remain
separate from the passing selected JVM/Go inventories.

Reclaimed 6.085 GiB of owned caches/scratch. `cleanup6.json` binds every
individually verified raw archive and compressed report. Selected reviews are
qualification4/*/review1.json and qualification5/*/review1.json. Earlier 132
checksum rows and other applications are unqualified on this compiler.
See [design](../../design/graalvm-imported-spawn-capture.md) and
[validation](../graal-imported-spawn-2026-11-05.json).
