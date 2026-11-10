# Generic member spawns — 2026-11-05

Explicit generic imported callable fields now support ordinary and safe spawns.
Contextual terminal-literal blocks preserve caller effects and wide numeric
carriers. Required payloads constrain new open tasks; result failures remain
inside their Future. General tasks retain virtual threads. A primitive checked
result wrapper preserves the existing pure-body proof only when its enclosed
callable already has that proof. No interpreter fallback or nominal fast path
was added. Both Go reference runtimes also preserve wide spawn arguments.

Full JVM: 1378 roots/3446 terminal passes, 2 skips. Each strict Go mode: 3344 passes/3 skips across all 1691 roots and 16 fresh exec batches. Frontends: 835 passes/1 skip. All previous IDs/statuses remain; every terminal case is below one minute. Both scoped vet checks and a byte-identical cold build pass.

Corpus compatibility is 499/518: nine retained compile cases and ten unverified
diagnostics remain. Every previous 517 source/oracle/status is unchanged, and
all passing non-diagnostic fixtures execute twice. This does not establish full v12 conformance.

| Workload | Able / native Go | Paired descriptive 95% interval | Qualified |
|---|---:|---:|:---:|
| uncontextualized_results | 0.207736× | 0.203552–0.211969 | yes |
| eager_operator_returns | 0.078025× | 0.076468–0.079570 | yes |
| call_operand_returns | 0.077332× | 0.074970–0.079902 | yes |
| open_callable_spawn | 0.061293× | 0.058082–0.064600 | yes |
| foreign_provider | 0.202065× | 0.196092–0.208222 | yes |
| foreign_mixed | 0.165394× | 0.159759–0.171255 | yes |
| dynamic_generic_exports | 0.213849× | 0.205327–0.222252 | yes |
| dynamic_generic_open | 0.221661× | 0.214036–0.229370 | yes |
| imported_spawn_call | 0.000659× | 0.000568–0.000751 | yes |
| imported_spawn_generic | 0.152745× | 0.136406–0.169439 | yes |
| imported_spawn_open | 0.200668× | 0.164856–0.235346 | yes |
| dynamic_concrete_overloads | 0.208291× | 0.194829–0.222063 | yes |
| dynamic_concrete_open | 0.214292× | 0.209275–0.219424 | yes |
| dynamic_concrete_spawn | 0.000782× | 0.000308–0.001270 | yes |
| retained_generic_call | 0.207716× | 0.190838–0.226211 | yes |
| retained_overloaded_call | 0.213184× | 0.205673–0.220912 | yes |
| retained_spawn_call | 0.000661× | 0.000567–0.000761 | yes |
| generic_member_spawn | 0.005270× | 0.004714–0.005867 | yes |
| generic_member_typed | 0.000830× | 0.000444–0.001252 | yes |
| generic_member_worker | 0.148941× | 0.108329–0.189730 | yes |

All twenty rows use compiler `978f2f25ca8fd7db356a616a277f5d29e1e585c00e2f9c0fe4b73968ebd2dcc3`.
Each of five paired cohorts retains 1,000 samples per implementation. Native Go
receives 100 excluded warmups; JVM receives 20,000, 200,000 or 400,000 per row.
All warmup/sample checksums, every cohort ratio, the ratio of means, the upper
descriptive interval and JIT phase review pass. Active Graal workload methods
precede every timed phase; general generic-worker rows also require the worker.
Normal host activity is permitted; no cohort is discarded. Launch and initial
compilation are outside these warmed samples and remain recorded separately.

The initial typed-Future window missed at 1.414543× because its checked wrapper
lost the existing pure-task proof. The selected compiler restores that proof
only for primitive projections of already proved bodies. All three initial
five-cohort windows remain in qualification1, including the initially noisy
worker run; all selected windows are in qualification2. Seventeen older controls
were measured afresh. Byte-identical compiler4/compiler5 and the cold rebuild
bind the selected timings to the final JVM compiler. Earlier qualifications do
not transfer to another binary.

Native Go uses function fields, instantiated generics, goroutines and channels.
The tiny pure-spawn ratios reflect valid elimination of task machinery. They do
not qualify general asynchronous work. Application, concurrent and IO coverage
remains incomplete. The separate generic worker has an active compiled worker
before every timing window. Other applications remain unqualified.

All heavy jobs run serially under verified 3 GiB limits, zero swap and an 8 GiB
host reserve. No OOM was observed. Unavailable counters from very short scopes
are listed separately. Session-owned cleanup reclaimed 6.318 GiB, and
all eleven preceding exact seals match. Root-wrapper fingerprint failures and
previous native Go AOT failures remain separate. Full v12 and the overall warmed
1.02× goal remain unfinished.

[Design](../../design/graalvm-generic-member-spawn.md) ·
[Machine-readable evidence](../graal-generic-member-spawn-2026-11-05.json)
