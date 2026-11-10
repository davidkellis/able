# Typed local named functions — 2026-10-28

Compatibility is 371/411 with the current frozen canonical library and 358/411
with the older library. All 410 preceding fixture inputs and passes are
preserved. No fresh full timing window is accepted. No continuous idle admission
on the shared host; no measurement started. The last accepted preceding window
remains 50/57, with seven misses. Current 59-workload performance is unverified.
Full v12 and universal warmed execution within 1.02 times native Go remain
unmet.

Compiler: /var/tmp/ablegraal-v12-captured-named-selected2
SHA-256: 503618652317935bdd2b9192739d4325f26bc8cb8f4237f58e51dd30d06d19e8
Reference: /var/tmp/able-graal-captured-named-go-ref2
SHA-256: c71b4f5802821b11bef2992a731f4704815c6264733024373b51b347a313cead
Parent manifest: 2026-10-28-graal-unbound-method-values-source-manifest.json
Parent SHA-256: 6fbd6571529fea733d54be0bf6634a9fa48a77ce18bd090e963e834365e59083

## Changes and verification

Local named declarations use typed closures, shared peer cells and the existing
polymorphic callable families. Typed mutable captures, projections, return and
parameter inference, escaping values, self/mutual recursion and iteration
lifetimes have focused/shared coverage. The Go checker retains local generic
signatures and obligations and resolves nested callable annotations. Canonical
AST/parser, normative v12 text, runtime Go evaluation and stdlib are unchanged.
[Implementation and remaining work](../../design/graalvm-local-named-functions.md).

Full JVM suite, both final full strict Go interpreter suites, checker and vet
pass. Final targeted JVM checks cover the only subsequent new-fixture return
correction. Four shared/unchanged fixture sources pass both checked Go CLIs and
-Xverify:all JVM. All 1,093 Unicode cases pass. Root wrapper retains its historical
ledger assertion (expected current, observed invalidated); it is not a passing
aggregate check. Full matrices retain every preceding input and pass, without
compiler panics. No legacy fixture source or oracle changes in this tranche.

The unchanged 06_01 pipe fixture uses #inc in parameterless main. Section 7.6.1
requires a first parameter: the JVM rejection follows that rule, while both checked
Go runtimes accept the source. Preserve the explicit probe as a normative/reference
difference; adding pipe-specific receiver syntax requires a language decision.

Before/after probes retain four identical source programs and both compiler and
reference binaries. Old checked Go rejects the generic alias; the old JVM cannot
resolve the renamed local function values. Corrected builds pass both checked Go
modes and verified JVM execution for ordinary/generic, self and mutual cases.

The initial candidate fb6484fd snapshot lacks general nested callable annotation
resolution. The 50361865 candidate includes it; an early test setup incorrectly used a Result
return for main, rejected by the normative JVM entry rule. The final fixture puts fallible
index unwrapping in a helper. Its initial implicit !void success succeeds through
the checked CLIs but fails the in-process print callback returning nil. Explicit
empty do {} success fixes the new fixture, with output unchanged. Preserve both
candidate source snapshots, exact rebuilds, all failed focused/full logs and the
fixture-return-correction record. These setup corrections do not alter production
code after the final compiler build.

## Performance and remaining coverage

No fresh full timing window is accepted. No continuous idle admission on the
shared host; no measurement started. The last accepted preceding window remains
50/57, with seven misses. Current 59-workload performance is unverified.

All 130 preceding comparison source/harness files match their parent hashes.
The unchanged corpus has 59 workloads. Shared closure machinery is exercised by
existing generic/polymorphic closure comparisons. No benchmark is added or changed.
Raw timing, native controls and complete warmup records are retained whenever a
window starts. An unavailable quiet admission provides no timing score.

227 headings; 47 without a mapped fixture and 48 without a passing fixture. This
is an inventory, not completed normative review.

Compatibility and measured speed are separate from full v12 completion. Remaining
work includes overload values, broader closure contexts, dynamic/nominal ABI,
erased evidence, reference differences, host/async and public String iterator size.
The preceding accepted 50/57 score belongs to its own frozen compiler; it is never
promoted to 50/59 for this compiler.

The adjacent source manifest binds source/dependencies, immutable compiler and
reference rebuilds, initial candidates, native resource inputs, parent artifacts,
canonical library homes and every retained raw validation/performance record.
Its independent final binding audit must match before handoff.
