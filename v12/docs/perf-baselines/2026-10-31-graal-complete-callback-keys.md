# Graal complete callback keys — 2026-10-31

Generic specialization and inferred/semantic carriers now retain complete
callback signatures despite erased JVM interfaces. Full v12 and universal
warmed execution within 1.02x native Go remain unmet.

The new runtime-defined callback-record workload measures 0.171212x native Go,
with a descriptive paired 95% interval of 0.169677–0.172759. All five cohorts
and the upper interval meet 1.02 on this compiler.

All 100,000 excluded warmup and 1,000 timed checksums match. Mean times are
3,368,917ns native Go and 576,797ns JVM. Selected/Go cohort ratios range from
0.169810 to 0.172621. No build/test interference or JVM compilation/invalidation
is observed in timed phases. The native reference records zero allocated bytes
per timed step.

The new runtime-defined callback-record kernel is compared with matched native
Go using generic records, identity functions and value-based optional inputs.
The independent checksum is `n*(n-1)/2 + 8*n`, or `500007500000` at one million.
The preceding compiler fails before a valid checksum and has no speed score.
The five-cohort primary excludes 10,000 warmups and records 100 samples per
process, with quiet admission, full-window monitoring and JVM phase review.
Compilation, installation and warmup records remain visible. Existing scores
retain their compiler/workload identities; no result transfers to other rows.

Fresh full JVM short passes (600.382s, 1986 pass events). Both fresh full
strict Go suites pass (274.649s treewalker, 262.276s bytecode; 3214 events
each).
Scoped vet and identical closed rebuilds pass. The shared fixture checks 76
lines; all 28 JVM exact probes pass, while Go passes 24 with two static checker
and two typed callback-pattern failures retained. Six invariance cases reject,
both imported-generic modes pass and two mutations fail semantically. All 83
checksum smokes pass with 199 inputs, preserving all 197 preceding inputs; short
timings remain unranked. Compatibility is 425/458 with all preceding 457 fixture
sources/oracles/statuses unchanged. Remaining legacy results, all 227 normative
reviews and three historical root spec-fingerprint failures remain open.

Selected compiler SHA-256: `9aafcd398f67fe879391aa998d66b1a2887ae3109e9065ec6cdc13c99c8c2997`.
Unchanged v12 spec SHA-256:
`ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.
The [source manifest](2026-10-31-graal-complete-callback-keys-source-manifest.json)
links its immutable parent, selected source, compiler images, input hashes,
validation, selection and artifact hashes. The evidence directory holds selected
source and raw artifacts plus a publication audit. Extract ordinary tar archives
into an empty destination; artifact paths omit their original leading slash and
identical contents/modes use standard hard links. Runtime caches are excluded.

Implementation and next work:
[Complete callback keys](../../design/graalvm-complete-callback-keys.md).
