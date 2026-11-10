# Retained imported callable values — 2026-11-05

Imported native, generic and overloaded functions now survive dynamic value flow,
closures, returns and arrays. Ordinary calls see live replacement after argument
effects. Spawn snapshots the declaration before arguments and prepares them in
the caller; general task bodies retain virtual threads. An unused generated
literal-transport slot no longer forces contextual u128 literals through i32.
User Value parameters retain their existing checks.

Full JVM: 1373 roots/3413 terminal passes, 2 skips. Each strict Go mode: 3306 passes/3 skips across all 1690 roots and 16 fresh exec batches. Frontends: 835 passes/1 skip. All preceding IDs/statuses remain; every terminal case is below one minute. Both scoped vet checks and a byte-identical cold build pass.

Corpus compatibility is 498/517. Nine retained compile cases and ten unverified
diagnostics remain. All previous 516 fixture sources/oracles/statuses are intact;
compiled fixtures execute twice. This is not full v12 conformance.

| Workload | Able / native Go | Paired descriptive 95% interval | Qualified |
|---|---:|---:|:---:|
| uncontextualized_results | 0.196327× | 0.177888–0.215738 | yes |
| eager_operator_returns | 0.086124× | 0.068103–0.103645 | yes |
| call_operand_returns | 0.088848× | 0.068044–0.110312 | yes |
| open_callable_spawn | 0.072693× | 0.052792–0.092673 | yes |
| foreign_provider | 0.171439× | 0.135190–0.222920 | yes |
| foreign_mixed | 0.146914× | 0.125706–0.172762 | yes |
| dynamic_generic_exports | 0.181498× | 0.162735–0.204107 | yes |
| dynamic_generic_open | 0.203430× | 0.160556–0.258642 | yes |
| imported_spawn_call | 0.000489× | 0.000313–0.000742 | yes |
| imported_spawn_generic | 0.177892× | 0.126926–0.228195 | yes |
| imported_spawn_open | 0.186782× | 0.141553–0.232838 | yes |
| dynamic_concrete_overloads | 0.207232× | 0.184061–0.231852 | yes |
| dynamic_concrete_open | 0.190435× | 0.160094–0.227379 | yes |
| dynamic_concrete_spawn | 0.000548× | 0.000491–0.000613 | yes |
| retained_generic_call | 0.213587× | 0.206312–0.221220 | yes |
| retained_overloaded_call | 0.160855× | 0.117826–0.218160 | yes |
| retained_spawn_call | 0.000901× | 0.000404–0.001515 | yes |

All seventeen rows use compiler `63504530ca79b42fec0bc81ad1fe8dc744fb971ddec481ce14e8319ddc657c79`.
Each of five paired cohorts retains 1,000 samples per implementation. Native Go
receives 100 excluded warmups; JVM warmups are 20,000, 200,000 or 400,000 per
row. All warmup/sample checksums, every cohort ratio, the ratio of means, the
upper descriptive interval and recursive JIT phase review pass. Normal host
activity is permitted; no cohort is discarded. Launch and initial compilation
are outside these warmed measurements and remain recorded in the raw evidence.
Earlier compiler qualifications do not transfer. The initial imported-spawn-open
window ran at 0.206175× but had a ConcurrentHashMap compilation inside cohort1.
All five initial cohorts remain in qualification1. A complete five-cohort
replacement uses 400,000 excluded warmups in qualification2.

The three retained-call workloads use native Go typed function values and
ordinary goroutines/channels. Tiny pure-spawn workloads permit Graal to eliminate
task machinery under the existing closed proof; this is not a result for general
asynchronous work. Broader application, concurrent and IO qualification remains.

A direct-static-function adaptation experiment was removed: §13.5 restricts
using dynimport values directly in static API positions, and both Go runtimes
reject the tested typed-local forms. Existing semantic projection files are
byte-identical to the parent. Three explicit typed-lambda bridge probes pass.
Remaining polymorphic/member/proof contexts and
full Value interchange need separate work. No broader void/union rule changed.

All heavy work is serialized under verified 3 GiB limits, zero swap and an
8 GiB host reserve. No OOM was observed; short reporting jobs with unavailable
counters are explicitly listed. Session-owned cleanup reclaimed 4.649 GiB.
All ten prior exact seals match. The wrapper fingerprint failures and previously
recorded native Go AOT failures remain separate. Full v12 and the overall warmed
1.02× goal remain unfinished.

[Design](../../design/graalvm-retained-imported-callables.md) ·
[Machine-readable evidence](../graal-retained-imported-callables-2026-11-05.json)
