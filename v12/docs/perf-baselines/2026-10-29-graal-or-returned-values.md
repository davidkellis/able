# Or handles returned values — 2026-10-29

The maintainer selected `or` handling for returned nil/Error values only.
Section 11.2.3 now says explicitly that raised exceptions propagate to `rescue`.
Both Go interpreters and Go AOT lowering follow that rule. The JVM already did;
its production source and compiler binary are unchanged. Control transfers,
conditional bindings, original error payloads and ensure cleanup have coverage.

Compiler: `fe18e096ee3b13a1a0a5165a349554fa7d87e5312ab12e3e6d0fa269a0750b87`.
Reference: `57e24e26e49bf9cf35bdc4f7eae7acde8aaa0305ae72965c8aaa2a73e985a78b`.
Spec: `6c9e40e3fabd3f5e6fdc568039c8e8c7dada99f7551792645c6765f6451dbe41`.
Frozen/reproduced and working-tree binaries match. Both full strict interpreter
suites pass (180.871s/180.700s package time), as do checker/vet and all 1,093
Unicode cases. The unchanged compiler retains its full JVM short result
(624.553s wall); the new shared JVM case passes two fresh executions.

An old AST fixture's handled-result oracle now expects its original `boom`
exception to propagate. A Future cause fixture now handles the returned value
directly, preserving its original oracle. Original manifests/source/AST and the
first failed full suites are retained. Both serial and goroutine cases pass.
No parser or AST node mapping changed.

The no-fallback AOT regression fails with the preceding implementation's old
handler counts and passes after correction. The broader relevant AOT subset
passes (4.307s). The complete new shared fixture exposes an older AOT rescue
join build error (`NilValue` assigned to `*Problem`), reproduced before and
after this change. It remains a separate limitation. The first isolated test
emitted a library by mistake; the corrected executable and failed setup log
are retained.

Composite JVM compatibility is **389/424**. All 423 preceding exec sources and
oracles are unchanged, with exact compiler identity and one new pass. The prior
composite includes two explicitly recorded compile-timeout retries. Eleven
compile failures, ten unverified diagnostics, three output mismatches and eleven
unverified setup cases remain; the 227-heading normative review is incomplete.

All **143 benchmark inputs** and the JVM binary are unchanged, so the preceding
63 compilation/checksum smokes remain valid: 188 warmup and 940 timed checksums.
Native Go benchmark controls are independent of the changed Able Go runtimes.
No timing result is transferred. The same compiler's qualified 63-row attempt
failed idle admission without starting measurement. Field diagnostics remain
unranked, and historical 56/60 remains bound to its older compiler.

The root wrapper retains its dated performance-ledger failure. Full v12 and
the warmed 1.02 limit remain unmet. See the [handoff](../../design/graalvm-or-returned-values.md).
