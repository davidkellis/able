# Warmed file metadata — 2026-10-28

Full v12 and universal warmed execution within 2% of native Go remain unmet.

| Gate | Result |
| --- | --- |
| Ported / compiler-only conformance | 348/394 / 340/394; inputs and passes preserved |
| Full JVM short / vet | pass / pass |
| Go/reference implementation inputs | 1,326 sources and stdlib unchanged; prior strict checks retained |
| Quiet workload means | 32/52 pass, 20 miss, none failed |
| Excluded warmup / timed checksums | 112,000 / 101,000 valid |
| Metadata mean | 0.979959x Go; all five cohorts below 1.02 |

The same-window comparison measures previous/path-only/native stat at
1.155347 / 1.087757 / 0.982910x Go. The primary window keeps all 52 previous
source/control/harness inputs, flags and sampling budgets. Metadata is the only
pass/miss transition. Every preceding miss remains visible in raw reports.

The optimization retains one immutable lexical path conversion and performs
fresh native stat calls returning core values. Ordinary Able constructs nominal
metadata records. No program or named container selects a compiler fast path.
Tests check file changes/deletion, symlinks, cwd, lexical paths, concurrent
publication, invalid inputs and independent metadata/time parity.

The 18 ported compile failures, seven output mismatches, 21 unverified
expected-diagnostic/setup cases and normative spec review remain open.
Implementation, limitations and follow-up:
[metadata handoff](../../design/graalvm-filesystem-metadata.md).
Raw inputs, profiles, reports, source/dependency snapshots and byte-identical
compiler/reference/native reproductions:
[source manifest](2026-10-28-graal-filesystem-metadata-source-manifest.json).
