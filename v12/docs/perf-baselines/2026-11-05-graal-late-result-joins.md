# Late result joins: warmed native-Go comparisons

Date: 2026-11-05. Selected compiler `a019bafce53ff5b1ad1989cd39ac3420ce01ae7a0074f30d5244bbadb83821d4`.
Full v12 conformance and the overall warmed <=1.02x goal remain unfinished.

## Workloads and independent controls

The predicate workloads sum odd indices using signed-i64 wrapping arithmetic.
Count 100000 gives 2500000000, checked independently as floor(max(n,0)/2)^2.
`scoped_predicate` has a dynamically replaceable predicate declared in its own
package. `foreign_predicate` imports it from a different dynamic package.
Those simpler rows produce 25 at count 10 on both the preceding and new compilers;
they are controls, not demonstrations of a fixed wrong checksum.

`foreign_mixed_format` also puts the provider in another package. It retains
bool/String results through rescue, formats the actual result, and selects the
formatted true values. The preceding compiler returns 0 at count 10 because a
shape error takes the String fallback; this compiler and native Go return 25.
Native Go uses `strconv.FormatBool` and the same comparison, with no artificial
boxing or indirection. All private payload, adapter and native source hashes
remain in their primary reports and the sealed workspace.

The three preceding return/spawn controls retain their exact sources and native
references. A pure callable-spawn row does not qualify general scheduler or
concurrent application throughput. General tasks continue to use virtual threads.

## Profile and results

Oracle GraalVM 25.0.4 and Go 1.26.5, Linux amd64, CPU 2. Five alternating cohorts,
1000 samples per implementation per cohort. Go receives 100 excluded warmups;
JVM receives 20000 except callable spawn, which receives 200000. Launch, source
compilation, install and warmup remain separate from timed payload calls.
The memory wrapper is unchanged: validation heap 384 MiB/meta 256 MiB/code 128 MiB/CPU 2;
measurement commands override effective heap 512 MiB/CPU 1 with
`-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`.

| Workload | Native Go ns | JVM ns | JVM/Go | Paired descriptive 95% interval | Qualified |
|---|---:|---:|---:|---:|---|
| scoped_predicate | 44844.158 | 9230.006 | 0.205824 | 0.202338–0.209373 | yes |
| eager_operator_returns | 44628.324 | 3558.201 | 0.079730 | 0.078985–0.080477 | yes |
| call_operand_returns | 44780.364 | 3556.247 | 0.079415 | 0.078796–0.080039 | yes |
| open_callable_spawn | 36331.664 | 2033.775 | 0.055978 | 0.054428–0.057518 | yes |
| foreign_predicate | 45053.206 | 9224.489 | 0.204747 | 0.201825–0.207716 | yes |
| foreign_mixed_format | 58064.039 | 10154.493 | 0.174884 | 0.144024–0.206469 | yes |

6/6 fresh windows qualify. Every cohort ratio, ratio of means and upper
paired descriptive 95% t interval must be <=1.02. Each timed phase must have
active guest JVMCI workload methods and no compilation/invalidation event or
intersecting compilation span within its interval plus 2ms. Every raw warmup and
sample checksum is checked again by the independent reviewer. Normal background
activity is allowed; no cohort is filtered. The mixed-format window precedes the
full validation and binds the same final compiler/source. Earlier compiler3
windows are unselected after its Future-context regression. Historical
qualifications and 132 older checksum rows do not transfer.

## Validation and limits

Full JVM: 1339 roots/3265 terminal passes, two skips. Each strict Go mode: 3266 passes,
three skips; all 1687 roots and 16 fixture batches covered. Frontends: 835 passes/one skip,
scoped vet and a byte-identical cold rebuild pass. Every terminal case <60s.
Corpus: 494/513 preserves all 512 preceding sources/oracles/statuses. Nine compile
failures and ten diagnostic cases remain; some need static/runtime or host-target
review. Those counts do not measure missing language features. The 227-section
normative review and remaining application qualification are open.

All 5642 live/frozen inputs match; 16 changed/new inputs. Six preceding workspaces
retain exact sealed file/link sets and hashes. Auxiliary native AOT and wrapper
outcomes are separate; no skip, oracle, executor override or historical evidence
rebase hides them. All heavy work is serialized in verified 3 GiB scopes with
2 GiB high threshold, no swap, and 8 GiB host reserve. Highest sampled scope peak:
1.306 GiB; no observed OOM. Fast-job counters that were not sampled are marked.

Workspace: `/var/tmp/able-graal-late-results-nkmjtanr`. Compact raw process records and JIT files may be verified
archives or `.gz` files after cleanup. Reconstruct outside sealed workspaces.
Design: [graalvm-late-result-joins.md](../../design/graalvm-late-result-joins.md).
