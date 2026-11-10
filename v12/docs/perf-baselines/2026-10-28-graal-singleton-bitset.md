# Singleton type qualifiers and guarded BitSet access — 2026-10-28

Full v12 conformance and universal warmed 1.02x native Go performance remain
unmet. The fresh unchanged 56-workload window passes 49/56 means,
with 7 misses and 0 failed benchmarks. No optimization speedup is
attributed to these semantic fixes or to timing classification changes.

Compiler: `/var/tmp/ablegraal-v12-singleton-bitset-closed`  
SHA-256: `338bed61f2da2f4b4a6b9c422fb326838e9ca882a331c2f2a33a4835f92cd10b`  
Unchanged checked Go reference: `/var/tmp/able-graal-canonical-text-go-ref-closed`  
SHA-256: `cf8d168b5cf9b1baf4566ad2ab8d7c7eb6c118bd207af323cdc29b63d3072453`

## Semantic changes and validation

Re-exported singleton values no longer hide matching type-qualified functions.
Preserve the type namespace only for a visible matching declaration without a
lexical shadow or conflicting captured dictionary. Ordinary singleton values
and copied instances keep their value semantics. The regression uses unrelated
Factory/Product types, a renamed facade and a generic return distinct from its
owner; a local receiver shadow remains a negative case. This repairs the
unchanged RangeFactory fixture without a type-name special case.

Canonical BitSet word reads use `read_slot` after existing capacity, negative
index and loop bounds guards. Its bool-returning contains method cannot
propagate nil from get(...)!, as section 11.2.2 requires a compatible return
type. Preserve that compiler rule. The unchanged BitSet/Heap fixture and a new
word-boundary/negative-index fixture agree across both checked Go modes and JVM.
Only one canonical library source changes relative to the preceding snapshot.

JVM short 248.721s, focused 7.302s, both full strict Go runtime suites
124.040s/123.712s and vet pass. A fresh shared-source oracle passes all 1,093 Unicode
16 cases in both checked Go modes and JVM output. Reference production,
parser, AST and spec sources are unchanged. The root wrapper retains its
existing performance-ledger assertion failure; its raw log is retained.

Ported fixture validation is 356/398: 15 compile
errors, 6 output mismatches and 21 unverified rows.
Compiler-only validation is 345/398 against the immutable preceding OS
library. All 396 preceding fixture inputs and all 352/343 preceding passes
remain, without compiler panics. Two existing ported failures now pass, plus
two new fixtures. Some residual rows are invalid static examples or target
specific, so this compatibility matrix does not substitute for normative
review. All 227 numbered spec headings remain unverified as a full contract.
Public String iterator-size and indexed-write decisions are still pending;
existing signatures and indexed-write semantics are preserved.

## Rejected optimization work

Keep both float-cast trials, broad/narrow typed-null initialization trials,
unused-scratch pruning and the scratch-write dominance prototype. None produced
a reliable warmed improvement across the selected comparisons. The original
checked magnitude-bit cast and slot initialization remain in the compiler.
Retain every cohort, including regressions, and all intermediate errors.

The last rejected prototype has a frozen source overlay that reproduces
`7800d22a37f2f6eb821a4873b4360b5637675c3421508cd7f166f281785be1ce`.
Its focused semantics, JVM verification, switch alignment, increment-only
reads, conditional joins, loop entry and exception-path checks pass. The patch
is retained under `v12/design/experiments/`; it is not part of the compiler.
Verbose bytecode alone did not establish an allocation/inlining bottleneck.
Use JIT evidence to select further optimization work.

## Complete performance window

Every previous source, native control, library root, JVM flag, CPU setting and
warmup/sample budget is unchanged. Standard rows retain 200 excluded warmups,
100 timed samples and five cohorts. Await keeps its existing 1,000/5,000 budget.
All 120,000 warmup and 105,000 timed checksums match; means, ratios and 1.02
threshold decisions are independently recomputed. No other builds, tests or
profiling run during this measurement window. Retain all
0 classification changes without attributing causality.

| Workload missing 1.02x | JVM / native Go |
|---|---:|
| frontier / float_arithmetic | 1.361956 |
| frontier / spawn_handoff | 1.221861 |
| frontier / ufcs_pattern | 1.402886 |
| frontier / outcome_unions | 1.390816 |
| frontier / recursive_quicksort | 1.279764 |
| mixed-scalars / dynamic_scalar_context | 1.328711 |
| source-backed / dynamic_scalar_context | 1.300410 |

These benchmark inputs retain their original frozen libraries. They do not
measure new canonical-source Unicode or BitSet throughput; correctness is not
performance evidence for those source paths.

## Provenance and continuation

[Design](../../design/graalvm-singleton-type-qualifiers.md),
[source manifest](2026-10-28-graal-singleton-bitset-source-manifest.json),
[ported fixtures](2026-10-28-graal-singleton-bitset-canonical1.json),
[compiler-only fixtures](2026-10-28-graal-singleton-bitset-compiler-only1.json),
[Unicode oracle](2026-10-28-graal-singleton-bitset-unicode-closed.json),
[performance](2026-10-28-graal-singleton-bitset-performance-summary.json),
[input audit](2026-10-28-graal-singleton-bitset-performance-input-audit.json),
[record audit](2026-10-28-graal-singleton-bitset-record-audit.json),
[rejected trials](2026-10-28-graal-singleton-bitset-rejected-trials.json).

New library snapshot: `/var/tmp/able-graal-singleton-bitset-canonical-input`.
Manifest SHA-256: `0a91311900c9181667ab4a17857d90ac301b04e12a2d3bc0715d13e4ba865e49`.
Only `src/collections/bit_set.able` changes. Source/dependency/evidence snapshots
preserve all preceding artifacts and reproduce the accepted compiler/reference.
The native resource and toolchain match the preceding independent reproduction.
Keep all rejected binaries, source patches, diagnostics and raw timing reports.

Continue profiling the remaining speed misses, actual lowering/ABI/host/async
gaps, normative review and the pending language decisions. Full v12 and
universal 1.02x are not established.
