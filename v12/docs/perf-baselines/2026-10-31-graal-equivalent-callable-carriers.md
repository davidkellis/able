# Graal equivalent callable carriers — 2026-10-31

Equivalent complete function signatures can now bridge distinct inferred and
declared anonymous union carriers without rebuilding closures or changing
captured state. Complete parameter equality also prevents erased optional/result
signatures from bypassing required conversions. Full v12 conformance and the
warmed 1.02x native Go target across all workloads remain unmet.

The unchanged dynamic unit-storage workload requalifies on this compiler at
1.006429x native Go, with a descriptive paired 95% interval of
0.996328–1.016907. The other workloads do not inherit that qualification.

Across all ten cohorts, 300,000 excluded warmup and 3,000 timed checksums match.
Mean times are 502,933ns native Go, 507,804ns preceding compiler and 506,166ns
selected compiler. Every selected/Go cohort ratio is at most 1.018704; neither
run observes build/test interference or timed JVM compilation/invalidation.

The unchanged unit-storage primary assessment includes two fixed sets of five
alternating native/preceding/current cohorts, 10,000 excluded warmups and 100 samples per process. All ten cohorts are retained. The initial five met the mean target but had an
interval extending to 1.023766; a fixed five-cohort precision extension followed.
The combined interval is descriptive after this inspection, not a formal
sequential confidence guarantee. The raw
attempts, admission/work monitors, per-cohort records and JVM timed-phase reviews
are retained. Only a clean review qualifies this row; no historical score is
transferred. The callable bridge cases themselves have no separate native-speed
qualification. All 82 short checksum smokes pass with all 197 preceding inputs
unchanged, 164 warmup and 820 sample checksums; these short timings are unranked.

Full JVM short passes (656.130s, 1952 pass events). Both fresh strict
Go interpreter suites pass (282.211s/271.016s, 3212 events each).
Scoped vet and identical closed rebuilds pass. All 26 exact JVM probes pass;
both Go modes pass 25, retaining one static mixed-float checker failure. Thirteen
negative signatures reject; four targeted mutations fail semantically. The
shared fixture checks 70 lines. Compatibility is 424/457 with all prior 456
sources/oracles/statuses unchanged after an exact replay of one 20-second regex
compilation timeout. The replay passes in 6.24s under the same limit, and both
raw reports are retained. Remaining legacy failures, all 227 unverified
normative reviews and three historical root-runner spec-fingerprint failures
remain open.

Selected compiler SHA-256: `94656467434b4ef7edb65bdc869c855e8aa07dceff50e70894e40aa95b62503c`.
Unchanged spec SHA-256:
`ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.
The [source manifest](2026-10-31-graal-equivalent-callable-carriers-source-manifest.json)
links the preceding immutable layer and records selected files, exact frozen
source overlays, compiler identities, input hashes, validation, selection and
archive hashes. The evidence directory contains selected source and raw artifact
archives plus a publication audit. Extract the ordinary tar archives into an
empty destination; artifact paths omit their original leading slash and
identical contents/modes use standard tar hard links. Runtime caches are excluded.

Implementation and remaining work:
[Equivalent callable carriers](../../design/graalvm-equivalent-callable-carriers.md).
