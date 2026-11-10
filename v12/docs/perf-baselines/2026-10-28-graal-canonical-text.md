# Canonical Unicode text and interface iteration — 2026-10-28

Full v12 conformance and the requirement that every representative warmed
workload be at most 1.02x native Go remain unmet. The unchanged 56-workload
window passes 49/56 means, with 7 misses and 0 failed benchmarks.

Compiler: `/var/tmp/ablegraal-v12-canonical-text-closed`  
SHA-256: `38cbc9c43301864b439f5bf2ef7f6c50aad8ac3a35eecd40df9be8aabcf789e7`  
Checked Go reference: `/var/tmp/able-graal-canonical-text-go-ref-closed`  
SHA-256: `cf8d168b5cf9b1baf4566ad2ab8d7c7eb6c118bd207af323cdc29b63d3072453`

## Semantic results

Canonical source grapheme counts, iteration, remaining size and empty split
pass all 1,093 official Unicode 16 cases in both checked Go modes and JVM output.
The independent oracle checks actual strings, byte lengths, repeated size,
exhaustion and close. A shared fixture also covers byte snapshots and
byte/scalar cursor state. The external smoke test passes all three runtimes.
Regeneration reproduces the frozen Unicode classifiers from hash-pinned inputs.

SizedIterator is an ordinary declared Iterator subtype. Both the checker and
Graal loop lowering follow substituted transitive bases and the declaring
IteratorEnd scope. Go dictionaries retain inherited defaults in their owner's
scope with concrete base arguments. Abstract Self no longer recurses into
itself during bytecode nominal proof. Source String-like method calls retain
ordinary dispatch and effects instead of being replaced by loop spelling.

Public String methods still return ordinary Iterator pending the explicit API
choice. Tests use checked SizedIterator casts. Function/container invariance
is preserved. This does not finish the direct `.size()` API required by the
conflicting spec signatures. The v12 spec remains byte-identical to the preceding
checkpoint; indexed-write semantics also await a language decision.

JVM short 293.243s, focused compiler 3.244s, full strict Go 137.590s / 137.118s, full
checker and vet pass. The first broad Go runs used a relocated library path,
which disabled existing path-gated fast paths and interfered with root-collision
setup; retain those failed logs. Successful broad runs use the canonical
checkout path, audited byte-for-byte against the frozen input. The relocated
source oracle passes independently, exercising the shared implementation.
The root wrapper retains its pre-existing performance-ledger assertion failure.

Ported conformance is 352/396: 17 compile
errors, 6 output mismatches and 21 unverified rows.
Compiler-only conformance is 343/396 against the preceding OS
library. All 395 preceding source inputs and all 351/343 preceding passes are
preserved, without compiler panics. The added fixture requires the new library
and therefore fails compilation in the old-library comparison. All 227 numbered
spec headings still require normative review.

## Performance and input boundaries

The primary window keeps all 56 preceding workloads, native Go controls,
source/library inputs, JVM flags and CPU settings. Each standard workload uses
200 excluded warmups, 100 timed samples and five cohorts; the established await
adapter retains its existing 1,000/5,000 budget. All 120,000 excluded warmup and
105,000 timed checksums are valid. Every mean, ratio and 1.02 threshold decision
is independently recomputed. No other builds/tests/profiling run during the
measurement window. Retain all 1 classification
changes and every cohort, including regressions and near-threshold misses.

| Workload missing 1.02x | JVM / native Go |
|---|---:|
| frontier / float_arithmetic | 1.363925 |
| frontier / spawn_handoff | 1.179943 |
| frontier / ufcs_pattern | 1.428928 |
| frontier / outcome_unions | 1.438185 |
| frontier / recursive_quicksort | 1.278947 |
| mixed-scalars / dynamic_scalar_context | 1.321452 |
| source-backed / dynamic_scalar_context | 1.301350 |

This comparison intentionally retains old frozen library roots; it does not
measure a new canonical-source Unicode workload. Correct shared segmentation
is not evidence of native-Go speed for that source path. Add representative
canonical Unicode throughput/allocation workloads before making that claim.

## Evidence and continuation

[Design and API boundary](../../design/graalvm-canonical-text-iterators.md),
[source manifest](2026-10-28-graal-canonical-text-source-manifest.json),
[ported conformance](2026-10-28-graal-canonical-text-canonical1.json),
[compiler-only conformance](2026-10-28-graal-canonical-text-compiler-only1.json),
[Unicode oracle](2026-10-28-graal-canonical-text-unicode-closed.json),
[performance window](2026-10-28-graal-canonical-text-performance-summary.json),
[input audit](2026-10-28-graal-canonical-text-performance-input-audit.json),
[record audit](2026-10-28-graal-canonical-text-record-audit.json),
[library changes](2026-10-28-graal-canonical-text-library-delta.json).

The new library snapshot is `/var/tmp/able-graal-canonical-text-canonical-input`.
Its manifest is `c04a73c7d843174a48a72e13c10f14eed08e76d79f95a11afc8fc1c34cdddc6b`.
It changes only two existing library sources and adds Unicode helpers,
provenance/license, generator and smoke coverage; inherited dirty work remains.
The native resource matches the preceding independently reproduced artifact
and toolchain inputs. Source/dependency/evidence snapshots preserve all previous
artifacts and reproduce the measured compiler and new reference exactly.
Retain the rejected private-table syntax, unapproved sized-return prototype,
initial dictionary failures, abstract-Self stack trace and test-path failures.

Continue the pending String API and indexed-write decisions, every semantic and
speed miss, general dynamic/erased/contextual lowering, host/async gaps and
normative review. Full v12 and universal 1.02x are not established.
