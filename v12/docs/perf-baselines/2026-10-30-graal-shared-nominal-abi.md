# Shared nominal ABI and declaration identities — 2026-10-30

Full v12 conformance and the warmed <=1.02 native-Go target remain incomplete.
The selected compiler is `33d1c0f4d4b8979e01a16d6474ac57b06c2374e8c3fa9d2c50ebddf8288706fc`; the Go reference is
`9871c2d991aca55d3afbbf44dd8a50956ef45f7ef0c9dfaf14ade892fd8d5f71`. The compiler rebuilds identically from the closed
6,432-input overlay. The Go reference also reproduces from the preceding
snapshot in this checkpoint; its production inputs remain unchanged. Source,
raw records and replay inputs are catalogued in `2026-10-30-graal-shared-nominal-abi-source-manifest.json`.

## Implementation

Foreign identities use declaration provenance and bound logical types rather
than generated JVM prefixes. Logical `Self` slot identities connect entry and
imported interfaces with different physical spellings. The loader can reuse a
parent nominal representation after matching its logical identity, complete
class image and dependency closure. Arguments, returned records and nominal
leaves in optional/Error results retain the same storage. Other representations
still need conversion; a different private Error role remains a boundary error.

Separately published implementations can construct dictionaries around a shared
carrier. Positive and negative assumptions in typed and erased adaptation use
invalidatable call sites; unchanged local paths avoid namespace scans. Captured
views retain their original methods. Namespace slots own current factories and
source-owned caches release replaced owners. A collection test publishes 48
owners and requires one current owner after collection. Broader lifetime and
atomic-publication review remains open. No nominal name receives a fast path.

## Validation

- Complete JVM short suite: 570.873s.
- Complete strict Go interpreter suites: tree 258.070s, bytecode
  256.043s; scoped vet passes.
- Compatibility: 403/438. All 435 preceding sources, oracles and statuses remain
  unchanged. Three new shared fixtures cover declaration identity, mutable
  nominal arguments/results, typed/erased publication and ambiguity.
- Nonpasses remain 11 compile errors, three output mismatches, ten unverified
  diagnostics and eleven unverified setups. The 227-heading normative review
  remains incomplete; fixture coverage is not full-spec evidence.
- Original exact probes pass 18/18. Boundary probes improve from 17/21 to 19/21:
  nominal outcomes and separately published implementations now work. First-use
  generic slots and blanket-proof materialization remain JVM failures that both
  Go references handle. A typed positive-adaptation probe changes from the wrong
  output to the reference ambiguity result.
- All 72 checksum smokes pass with 174 inputs: all 169 preceding benchmark
  inputs remain byte-identical, and the new adapter/control adds five inputs.
  There are 144 matching smoke warmups and 720 matching timed checksums. These
  short smokes do not qualify performance. The new oracle is independently
  checked by direct summation for counts 0 through 199.

Both initial full Go runs used the default extern cache and failed plugin
package-version checks. Isolated-cache reruns pass. An initially selected
non-short JVM lane was stopped because it also invokes long Go-compiler parity
audits; the complete short lane passes, including retention checks. Earlier
candidate results remain separate. The root wrapper still stops at
`PerformanceEvidenceLedgerTests.test_current_ledger_matches_checked_selection`.
Its failed output is retained; the repository-wide gate is not green. Unicode
was not rerun and preceding results retain their own source scope.

## Performance disposition

Two final two-workload attempts fail quiet admission because unrelated Go
integration tests remain active. Neither starts timing. No new qualified window
is claimed, and no earlier compiler score is transferred to this candidate.

A separate concurrent diagnostic records 1,000 excluded warmups and 100 timed
samples in each of three independent processes per implementation. Every warmup
and timed checksum matches. The raw arithmetic means, including all samples,
produce the following **unranked** results:

| Workload | JVM mean, ns | Native Go mean, ns | JVM / Go |
| --- | ---: | ---: | ---: |
| foreign_interface_views | 953548.513 | 1542616.543 | 0.618137098 |
| foreign_nominal_arguments | 817070.970 | 1679772.707 | 0.486417577 |

The monitor retains observed unrelated work. These ratios are diagnostics and
are not counted as passes at 1.02. Each invocation adapts once, then makes one
million typed calls; the new control passes and returns a mutable nominal value.
Repeated adaptation and megamorphic throughput remain unqualified. Virtual-thread
allocation counters are unavailable, so no zero-allocation claim follows.

The predecessor's 0.634667x foreign-call result belongs to compiler `a0700427`.
The earlier complete 71-workload window scored 58/71 with 13 misses before its
import-bookkeeping correction. Those records remain under their original source
hashes in the preceding foreign-interface checkpoint. The other seventy rows
have no qualified measurement on this compiler.

Continue distinct-representation conversion, runtime declaration identity,
checked first-use generic specialization and blanket-proof materialization.
Keep namespace lifetime, atomic publication, the 35 compatibility nonpasses,
concurrency/host gaps and the full normative audit open. Obtain a complete
qualified performance frontier while retaining every miss and its source scope.

Architecture and continuation details:
[shared nominal ABI handoff](../../design/graalvm-shared-nominal-abi.md).
