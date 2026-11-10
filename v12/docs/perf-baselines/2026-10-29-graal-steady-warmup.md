# Uniform longer warmup comparison

Compatibility remains 375/415 with the current frozen canonical library and
362/415 with the older library. With 1,000 excluded warmup calls for every
implementation and cohort, the unchanged 59-workload suite passes 53/59 means at
<=1.02 times native Go; 6 miss. All 590,000 warmup and 108,000 sample checksums
are valid. The preceding 200-call comparison remains preserved at 49/59 (await
already used 1,000). Full v12 and the universal native Go limit remain unmet.

Production code is unchanged from the [recursive-results checkpoint](2026-10-29-graal-recursive-results.md).
The compiler remains `/var/tmp/ablegraal-v12-local-return-candidate7-selected`,
SHA-256 `d0689b52f38741234fb274ca7a5c1bc519617a86ae0c549ad73c7b6994950e42`.
Its source snapshot, unique rebuilds, full JVM and both full strict Go interpreter
suites, checker/vet, checked CLI cases and Unicode checks are inherited only after
verifying every source binding and the selected compiler/reference bytes.
The inherited root-wrapper ledger assertion and repeated cancellation failures
remain failures. No new semantic coverage is claimed.

The original comparison uses 200 warmup calls for most workloads and 1,000 for
await. Callable samples have medians near 0.31 ms but occasional large spikes
late in the first 100 samples. A separate diagnostic keeps the compiler and entry
JAR unchanged, records JVM compilation and GC logs, and retains 1,000 samples.
After 200 warmups, its early sample groups contain spikes; later groups settle
near 0.32 ms. Fresh diagnostics with 1,000 and 2,000 warmup calls have stable
sample groups near 0.32 ms. These traces motivated a longer uniform warmup; they
do not establish that every original outlier was compilation.

This comparison retains every one of the 59 workloads, all sources, native Go
controls, checksums, JVM flags, CPU, samples and five independent process cohorts.
Only the excluded warmup count changes, to 1,000 for both native Go and Able in
every cohort; await already used that count. All sample records contribute to
the arithmetic means, including GC and scheduling. No samples or cohorts are
removed. Diagnostic JVM logging flags are absent from this acceptance window.
The preceding 49/59 result and its entire raw evidence remain immutable.

The controller requires 60 continuously idle seconds with respect to unrelated
build/test processes, then monitors those processes once per second throughout
the window. See the bound quiet audit and the per-workload input audit for the
scope of that observation.

Callable results:

- named_generic_values: 0.865271380 times Go (pass).
- unbound_method_values: 0.863325193 times Go (pass).

Remaining misses:

- frontier/float_arithmetic: 1.054868039 times Go.
- frontier/spawn_handoff: 1.190604760 times Go.
- frontier/recursive_quicksort: 1.227860940 times Go.
- mixed-scalars/dynamic_scalar_context: 1.301827941 times Go.
- source-backed/dynamic_scalar_context: 1.264954307 times Go.
- canonical-ratio/canonical_ratio: 1.028635606 times Go.

Continue the remaining program costs and v12 implementation gaps. The
227-heading normative review remains incomplete. Compatibility counts include
failed and unverified runtime fixtures; some negative fixtures also need a
separate review of permitted static rejection. The interface-overload prototype
is isolated preparation and contributes no performance or conformance pass here.
Source decisions and next implementation scope are recorded in
[the overload note](../../design/graalvm-interface-overload-signatures.md).
