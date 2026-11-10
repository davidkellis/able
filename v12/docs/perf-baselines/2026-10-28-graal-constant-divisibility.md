# Constant divisibility and Euclidean overflow — 2026-10-28

The fresh unchanged window passes 50/56 workload means, with 6
performance misses and 0 benchmark failures. Full v12 implementation and
universal warmed execution within 1.02x native Go remain unmet.

Compiler: `/var/tmp/ablegraal-v12-divisibility-final-closed`  
SHA-256: `436de1305d94f8b25d03d5fe8584af6023b39803f6b0e264a8803c3bfa84d383`  
Checked Go reference: `/var/tmp/able-graal-divisibility-go-ref-closed`  
SHA-256: `19472177f4967b004665a70bf6a45481cc7ba570c60d62112ca42c7fe12f693d`

## Change and diagnostic evidence

Final Graal machine code for the remaining UFCS/pattern and outcome-union
pilots had already eliminated dynamic calls and temporary union objects. Its
full remainder calculations differed from Go's modular-inverse divisibility
checks. Lower primitive remainder equality/inequality against literal zero
using the exact inverse/quotient-interval identity for positive odd constants
greater than one. Preserve widths, literal errors, evaluation order, effects
and operand stacks. Other operands retain ordinary lowering. No nominal-type,
module or benchmark-specific branch is introduced.

The separate paired five-cohort trial improves both pilots in every cohort,
to 0.170841x and 0.201686x Go. Final JIT diagnostics contain vector integer
operations and reductions. The new primary means are 0.175863x and
0.199389x Go. These concrete sources allow identity work elimination and
vectorization; this does not establish general nominal/union throughput.
The float pilot remains a separate miss. Checked casts and accumulator
fallback/overflow paths remain in its decoded machine code; those observations
do not assign the whole gap to one check.

The shared fixture also exposed Go interpreter overflow defects. Reject the
wrapped i64 quotient at minimum / -1 and fall back to wide arithmetic when
that quotient can fit i128. Check discarded quotients in remainder fast paths.
Keep fused i32 multiplication checks before modulo and preserve multiplication
errors before division-by-zero errors. Detect commuted -1 * i64 minimum
multiplication overflow. These repairs align section 6.3.2 across both Go modes
and GraalVM; native performance controls remain unchanged.

Design and proof: `../../design/graalvm-constant-divisibility.md`.

## Validation and limitations

JVM short 241.731s, focused compiler 0.726s, focused reference 0.058s,
full strict Go tree-walker 108.258s, full bytecode 106.936s, and vet pass.
The new shared fixture agrees across both checked Go modes and JVM. Exhaustive
small integer domains, randomized full-width values, constructed multiples,
neighboring values, literal diagnostics, source effects, stack prefixes,
quotient overflow, valid wider results and fused error ordering have coverage.
The preceding 1,093-case Unicode result is inherited, not rerun in this
arithmetic checkpoint. Canonical library, parser, AST and spec are unchanged.

Conformance is 357/399 with the current frozen canonical library and 346/399
with the older frozen OS library. All 398 preceding fixture inputs and all
356/345 preceding passes are preserved; no compiler panic occurs. Fifteen
compile failures, six output mismatches and 21 unverified current-library rows
remain. Some are deliberately invalid static programs or target-specific
externs, so this compatibility matrix is not normative completeness evidence.
All 227 numbered spec headings still need a full normative review. Public
String iterator-size and indexed-write result decisions remain pending.

Preserve the initial failed frozen-reference shared run, the broad Go run
compiled before the arithmetic repairs, and the initial fused-i32 focused
failure. One subsequent full bytecode run timed out in the existing channel
receive test; ten focused repetitions and a fresh full rerun pass. Keep the
failed run. The first validation driver planned an unused mode environment
variable and was stopped before its Go suites; corrected runs use the actual
-exec-mode=bytecode flag. Source-backed diagnostic setup failures are retained.
The root test wrapper still fails its historical performance-ledger assertion;
this is not a successful repository-wide gate.

## Complete warmed window

All 56 previous Able sources, native Go controls, adapters, module inputs,
oracles, JVM flags, versions, CPU affinity, warmup/sample budgets and cohorts
are unchanged. Each implementation uses 200 excluded warmups, 100 timed
samples and five alternating process cohorts, except the existing longer await
window. JVM flags remain -Xbatch, one active processor, 128 MiB initial / 512
MiB maximum heap. Timings include GC, excluding launch, installation/source
compilation and separately recorded warmups. No profiling, unrelated build or
verification process runs alongside the acceptance clock.

All 120,000 excluded warmup and 105,000 timed checksums match. Every record,
phase count, mean, ratio and 1.02 classification is independently recomputed.
Classification changes outside the paired optimization evidence are timing
variation, not attributed compiler improvements. Canonical-source Unicode and
BitSet throughput still need additional workloads; the original comparison
inputs retain their own frozen library roots.

| Remaining workload | JVM / native Go mean |
| --- | ---: |
| frontier / float_arithmetic | 1.385876 |
| frontier / spawn_handoff | 1.183712 |
| frontier / recursive_quicksort | 1.303308 |
| frontier / await_protocol | 1.031706 |
| mixed-scalars / dynamic_scalar_context | 1.337347 |
| source-backed / dynamic_scalar_context | 1.343670 |

Raw records and input/record audits accompany this report under the same dated
prefix. The source manifest binds the preceding immutable checkpoint, current
source/dependency snapshots, successful and failed diagnostics, final artifacts
and matching compiler/reference overlay rebuilds. Earlier artifacts and frozen
library roots remain intact. No performance miss or fixture oracle is removed.

Continue remaining speed misses with concrete JIT profiles, dynamic/nominal
ABI and contextual/eval/host gaps, canonical-source performance coverage and
normative review. Full v12 and universal warmed 1.02 remain open.
