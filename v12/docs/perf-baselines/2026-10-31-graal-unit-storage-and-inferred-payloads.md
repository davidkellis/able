# Graal unit storage and inferred payload checkpoint — 2026-10-31

Unannotated unit-initialized mutable bindings now retain later alternatives.
Compiler-inferred mixed unions store numeric primitives in native fields;
declared union layouts keep their existing ABI. Full v12 conformance and the
warmed 1.02x native Go target across all workloads remain unmet.

| Runtime-defined workload | Mean selected / Go | Descriptive paired 95% interval | Status |
| --- | ---: | ---: | --- |
| `dynamic_unit_storage` | 0.997473 | 0.988643–1.006387 | Qualified for this compiler and workload |
| Existing `union_payload` control | Unranked | Unranked | Background build interference after admission |

The qualified row uses five alternating native/baseline/selected cohorts,
10,000 excluded warmups and 100 samples per process, pinned to CPU 0. All
150,000 warmup and 1,500 timed checksums match. Mean times are 506,604ns native
Go, 1,210,024ns correct boxed baseline and 505,323ns selected. No build/test
interference or JVM compilation/invalidation in timed phases was observed.
The native reference uses tagged primitive storage and the same closure/read
loop. The compiler before the correctness fix fails the independent checksum
and receives no speed credit. Launch, installation and warmup records remain
separate from the selected steady result.

The sampled specialized method shrinks from 1,968 to 496 machine bytes. JFR
contains 1,056 attributed `Long` allocation samples on the correct boxed
baseline and none on the selected version. These are diagnostic observations,
not an allocation-rate measurement. Public recordings exclude initial
environment/system/security properties and process inventory; private originals
are outside the published artifact set.

Final full JVM short passes (511.290s, 1,923 pass events). Both fresh strict Go
suites pass on the unit-correctness baseline (364.412s/347.578s; 3,210 events
each); 4,179 exact reference/parser/fixture inputs remain unchanged afterward.
Scoped vet and identical closed rebuilds pass. The common fixture checks 106
lines. All 48 JVM probes pass, with Go debug-format differences distinguished
from three retained checker/optional-unit disagreements. Four targeted mutations
fail semantically. All four old/new declared-union/nested-field transport pairs
pass; the rejected all-union representation trial fails mixed-version pairs.

All 82 checksum smokes pass with 197 pinned inputs, including all 195 preceding
inputs unchanged; short timings are unranked. Compatibility is 423/456, with
all preceding 455 fixture sources, oracles and statuses unchanged. Its remaining
failures and all 227 unverified normative heading reviews stay open. The root
runner retains three historical spec-fingerprint failures. Earlier speed rows
and misses retain their original compiler identities.

The selected compiler SHA-256 is
`746a871575f4ac51681faf098a632d4b9f195c643d152bfb4785f8a3a644df39`.
The correct boxed baseline SHA-256 is
`424668b2adbf1241ef27a14ec86ba8c29f1e7922e3e1e458eecd1539da7482da`.
The unchanged v12 spec SHA-256 is
`ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.

The [source manifest](2026-10-31-graal-unit-storage-and-inferred-payloads-source-manifest.json)
links the immutable preceding layer and records exact selected files, compiler
images, input hashes, validation, selection and archive hashes. Its evidence
directory contains selected source and raw artifact archives, plus a publication
audit. Artifacts retain compiler trials, frozen overlays, logs, raw benchmark
records, phase review, sanitized profiling, cross-version probes and rejected
drafts. Extract the standard tar archives into an empty destination; artifact
paths omit the original leading slash. Identical contents/modes use ordinary tar
hard links. Runtime caches and private unsanitized recordings are excluded.

Implementation, limitations and next work:
[`graalvm-unit-storage-and-inferred-payloads.md`](../../design/graalvm-unit-storage-and-inferred-payloads.md).
