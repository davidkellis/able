# Wrapped Apply fields and declaration-time interface shapes

Sections 7.4.3, 7.4.4, 9.4 and 14.1.3 give actual callable fields priority
over method/UFCS fallback. This includes objects implementing Apply. The
preceding wrapped-field correction handled ordinary functions; Apply fields
still failed on the JVM and selected fallback in both Go interpreters. No new
language decision is required. The separate non-callable-field policy remains
open; this change preserves the existing fallback behavior.

The JVM now captures the selected Apply protocol target as an ordinary callable.
A typed match selects the stored object or the existing bound fallback, then
ordinary invocation or partial application evaluates arguments. This retains
the receiver and callee selected before arguments. The typed match is essential
for objects that implement both Apply and Error: being an Error does not make
an otherwise callable object lose field priority. Returned Errors remain call
results; they do not trigger method fallback. The adapter selects Apply's
implementation rather than an unrelated method also named apply.

This uses shared nominal layouts, protocol selection, typed patterns and
callable adaptation. It adds no named-container or benchmark-specific branch.
Concrete and interface payloads, nested outcomes and generic nominal owners
are covered. Broader generic function families, general callable unions,
differing signatures/arity and dynamic nominal/value interchange remain open.

Ordinary match expression and statement joins also retained dynamic staging
temporaries initialized only inside one arm. Common local-frame prefixes now
exclude those temporaries at arm misses and result joins. Independent bound
Apply tests cover a live f64 prefix and statement continuation. Replacing only
the match implementation with its preceding source reproduces the statement
failure; the expression failure also appears in the original baseline.

A field typed as a generic interface exposed a declaration-order bug. Struct
collection instantiated the interface before its signatures were published,
caching an empty shape that later rejected a valid implementation. Generic
interface declarations now publish signatures and base expressions immediately;
the existing later validation still runs. A separate Transform interface field
test demonstrates the general correction. Its isolated preceding implementation
fails while all other corrected source stays selected.

Both Go evaluators now recognize Apply objects when selecting an actual field.
The selected protocol method is bound before arguments. Tree-walker direct
lookup, ordinary member lookup, bytecode preparation, lexical access and
generic-union/cache paths preserve that priority. Ordinary function fields keep
their direct path, and captured canonical methods keep their existing validated
fast paths. No scheduler or Go performance policy changes.

Sixteen independently specified cases cover optional/Result objects, argument
replacement, receiver evaluation count, live receiver mutation, partial capture,
safe navigation, f64/void carriers, lexical fallback, a competing apply method,
callable Errors, nested wrappers, interface views, generic owners and returned,
raised and argument Errors. All thirty-two exact-source Go CLI probes pass;
the preceding reference passes only the two argument-Error probes. The initial
ten-case JVM group and independent match test fail on the preceding source.

The shared fixture imports canonical Apply and runs all sixteen cases in one
dynamic compilation, with forty-eight independently specified output lines.
Its drafts remain evidence: separate local Apply declarations expose reference
protocol-name lookup limits; dynamic imports require the entry to load the
canonical module first in the Go reference. Those are separate open namespace/
bridge issues, not new language requirements. Sixteen canonical compilations
exceeded the fixture's twenty-second window, so the final fixture compiles one
combined package. A draft identifier renamer also changed two string literals;
the corrected source preserves literals and the original output oracle. No
preceding shared source or oracle is changed.

The first full JVM run caught a pre-existing asynchronous test race. Two pending
tasks received from one channel, but the test assumed a particular task would
receive its only value. The preceding compiler also hangs in one of twelve
isolated repetitions, after printing the three receiver effects and Pending
check. Sections 12.1/12.5 do not promise receiver registration in spawn order.
Two tests now give their pending tasks distinct channels. Expected output,
bound receiver mutation, memoization and cancellation assertions are unchanged.
The original test source, full-suite timeout and paired repetitions remain.
Production scheduling is unchanged.
The corrected bound-receiver program passes all twenty-four paired repetitions
with unchanged output. The missing canonical-import preload error also
reproduces on both preceding Go modes, independently of the Apply correction.

Compiler:
`2eaac9104878e8ddc58bdf69d6997c74bc4ae04c508b1b3fcb575382ebfcdbc6`.
Reference:
`266466f22f3af8e70f45416528a74cc6b4b6a3391ed5ceaf9613472f01dafdce`.
The final frozen overlay maps 6,377 paths and retains the preceding two
deletions. Fourteen selected Go files remain formatted and shorter than 1,000
lines. Frozen-overlay, closed and workspace builds reproduce both hashes.
Parser/AST, canonical stdlib and the v12 specification are unchanged.

Fresh full JVM short passes (406.176s package), both full strict Go interpreter
suites pass, and checker/vet plus all 1,093 Unicode cases pass. Compatibility is
394/429, with two executions per runnable fixture. All 428 preceding sources,
oracles and statuses remain. Eleven compile errors, ten unverified diagnostics,
three output mismatches and eleven unverified setup cases remain; the 227-heading
normative inventory is still unverified. The root wrapper retains its dated
performance-ledger mismatch. Superseded runs retain fixture draft failures and
the original Future timeout; only owned unfinished validation jobs were stopped
before the final frozen run.

All sixty-six checksum smokes pass, retaining the preceding 149 input hashes
and appending three. They check 197 excluded warmup and 985 timed results.
The new matched native Go workload stores a concrete Apply object or nil every
eighth iteration, with the independently derived checksum 500004750000.
Short checks establish correctness rather than the warmed performance limit.
Validation and measurement belong in
[the dated record](../docs/perf-baselines/2026-10-29-graal-wrapped-apply-fields.md)
and its companion source manifest.

The full sixty-six-workload plan fails continuous quiet admission because
unrelated Go build/test and migration-test jobs remain active. No full-window
measurement starts and no unrelated job is changed. A separate new-workload
diagnostic checks all 10,000 warmup and 1,000 timed results across five cohorts.
Its raw mean is 0.120053 times native Go, explicitly unranked after admission
failed. The preceding compiler fails the same workload at its missing-field
case. No accepted performance score transfers from earlier compilers.

Continue generic callable families, general runtime value/union/arity dispatch,
dynamic nominal interchange and namespace/protocol scope, the preserved Array
checker lookup gap, remaining compatibility failures and the 227-heading
normative review. Full v12 and universal warmed execution within 2% of native Go
remain unmet.

Process lessons: select callable objects using protocol identity and their actual
values, including Error implementations. Publish generic declaration shapes
before fields instantiate them. Keep branch-private staging locals outside
common frames. Concurrency tests must arrange the recipient of a value instead
of relying on task start order; retain the original race as evidence.
