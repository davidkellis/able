# Wrapped Apply-field priority — 2026-10-29

Wrapped Apply objects now precede colliding methods/UFCS using typed selection
and ordinary callable capture. Both Go references select and bind their Apply
target before arguments. Match frames exclude branch-private dynamic staging
temporaries. Generic interfaces publish declaration signatures before field
instantiation, retaining ordinary later validation. No parser/AST, canonical
stdlib, specification or production scheduler change.

Compiler: `2eaac9104878e8ddc58bdf69d6997c74bc4ae04c508b1b3fcb575382ebfcdbc6`.
Reference: `266466f22f3af8e70f45416528a74cc6b4b6a3391ed5ceaf9613472f01dafdce`.
The final frozen overlay maps 6,377 paths, including two preceding deletions.
Fourteen selected Go files are formatted and shorter than 1,000 lines.
Frozen-overlay, closed-source and workspace builds reproduce both hashes.

All thirty-two new Go CLI probes pass, versus two on the preceding reference.
The first ten-case JVM group fails before the correction; isolated prior match
and interface declaration implementations fail their independent regressions.
The final shared fixture runs sixteen cases with forty-eight expected output
lines in one dynamic compilation. Its final direct Go runs and repeated JVM
audit pass. Every preceding shared source and oracle remains unchanged.

Preserve the separate-local-Apply and missing-preload reference probes, the
twenty-second multi-compilation fixture timeout, and the draft renamer's string
literal mismatch. The final program imports one canonical Apply interface and
preserves the original output oracle. These setup changes do not establish
general dynamic namespace or interface-value interoperability.

The first full JVM run also exposes a pre-existing Future test race: two tasks
compete for one value while the test expects one specific recipient. The
preceding compiler hangs once in twelve standalone repetitions; the current
compiler hangs zero times in the paired twelve-run diagnostic. Two unit-test
programs now use separate channels without changing their expected output,
receiver capture, memoization or cancellation checks. The source and full-suite
failure are retained. No production scheduling behavior is changed.
All twenty-four corrected paired repetitions pass with unchanged output. The
missing canonical-import preload probe also reproduces in both preceding Go
modes. Superseded unfinished owned checks were stopped before final validation.

Fresh full JVM short passes (406.176s package), both full strict Go interpreter
suites pass, and checker/vet plus all 1,093 Unicode cases pass. The repeated
compatibility audit is 394/429. Every preceding source, oracle and status remains
unchanged. Eleven compile errors, ten unverified diagnostics, three output
mismatches and eleven unverified setup cases remain. All 227 numbered headings
still lack complete normative verification.

All sixty-six checksum smokes pass. The preceding sixty-five workloads compare
preceding/current JVM and native Go; the new workload compares current JVM and
native Go. They check 197 excluded warmup and 985 timed checksums. All 149
preceding benchmark inputs, native controls, independent oracles, flags and
windows remain unchanged; three files are appended. The new control stores a
concrete Go pointer and directly invokes its method after the nil check. It
adds no interface dispatch or function-wrapper overhead absent from the Able
program. Its million-iteration checksum is independently 500004750000.

The full warmed plan retains the preceding rows and appends the new workload:
1,000 excluded warmups, five cohorts and 100 timed samples per cohort (5,000
for await). A complete window would check 660,000 warmup and 115,000 timed
results. Quiet admission, the unchanged read-only monitor and interruption of
only the controller's own contaminated benchmark group remain required. No
earlier build's score transfers to this compiler.

The final full window fails its 120-second quiet-admission attempt because
unrelated Go build/test and migration-test jobs remain active. No full-window
measurement starts and no unrelated process is changed. The earlier pending
timing controller was superseded before admission when validation inputs were
corrected; it also takes no measurements.

A separate five-cohort new-workload diagnostic checks all 10,000 excluded
warmup and 1,000 timed results. Raw mean execution is 103891ns for Able and
865377ns for native Go, or 0.120053 times Go. It explicitly runs after failed
admission and is unranked. The preceding compiler fails the missing-field case
of the same workload during warmup. No complete-frontier score or qualified
performance improvement is inferred from these records.

The root wrapper retains its dated performance-ledger mismatch. Callable
families/unions/arity, general dynamic nominal/value interchange, protocol-name
scope, reference import setup, remaining compatibility failures and normative
coverage remain open. Full v12 and universal warmed execution within 2% of
native Go remain unproven. See
[design and next steps](../../design/graalvm-wrapped-apply-fields.md), the
companion source manifest and evidence directory. Raw records remain under
`/var/tmp/able-graal-apply-priority-*`.
