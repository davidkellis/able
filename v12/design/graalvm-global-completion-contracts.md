# Global completion contracts

## Reproduced mismatch

Section 6.12.0 already specifies actual void completion for print, future_yield
and future_flush. The shared checker instead declared nil returns, rejecting
valid void helpers with postfix !. An isolated unchanged-compiler control emits
exactly three false propagated-nil diagnostics. The unchecked JVM version
already executes the twelve-line oracle correctly.

Go reference scheduler natives and fixture/pipeline print callbacks returned
nil. Both interpreter modes therefore treated successful completion as failure
under ! and or. Production Go CLI print already returned void. Corrected
read-only baseline overlays reproduce seven genuine checker mismatches, the
four mode/executor integration failures, and separate raw serial failures.
The raw AST task ends with the prior value 17; resumable bytecode inserts nil.

## Change and boundaries

Use void for the three checked global contracts and successful native returns.
Restore void at the completed serial-yield expression boundary in both raw
resumption implementations. Leave blocked-await resumption, error/cancellation
paths, nil-valued Futures, transparent unions, and returned-versus-raised errors
unchanged. Local print/flush shadows retain their own return types.

The shared regression checks actual completion, skipped or handlers and
continued execution after !. It runs under treewalker/bytecode with serial and
goroutine executors and strict Graal compilation on one carrier. A separate
raw executor regression explicitly invokes AST and resumable bytecode paths.
The fixture catalog retains all prior entries and adds exactly one fixture.
No AST/parser/spec/canonical-stdlib changes or nominal lowering special cases
are needed. This fixes strict Graal checking; its generated completion bodies
were already correct. Application class controls establish that boundary.

## Evidence discipline

The first broader probe also contained four inherited lexical async-context
diagnostics; those are not attributed to this fix. Keep the ordinary-helper
checker gap explicit. An initial negative typed-pattern assertion assumed a
mandatory diagnostic where section 5.2 allows advisory annotations. Source2
corrects only that testcase to a mandatory function argument. The first raw
serial test selected two modes but used the AST evaluator in both; the corrected
baseline/selected test explicitly lowers and runs bytecode. Preserve all drafts
and failures without overstating their coverage.

Every input is pinned before its consuming job. The unchanged supplemental
example and stdlib are present before builds. Own JDK wrappers use own tmp
paths. Original bounded-runner serial locking, a 3 GiB ceiling, zero swap and
an 8 GiB host reserve protect against the preceding OOM. AST warn results and
strict exec results are distinct scopes. JVM compatibility outcomes are not a
normative spec coverage percentage. Historical timing qualifications retain
their compiler/workload scope; matching application classes is not a timing run.

## Next performance proof

A source-only audit pinned ProcessIO.read/write's byte[]/short[] conversions
(gone since u8 crosses as byte, commit 663585b7) and the separate Able-to-Go generated yield/flush/cancel helpers and compiler
fixture print callbacks. These observations establish source boundaries, not
measured costs or a native-AOT execution result. Measure the real pipe path's
append/copy and host marshalling costs before proposing an optimization. Section
16 requires host Array copy-in/copy-out; retain snapshots, aliasing, actual method
selection, growth, partial failure and scheduler progress. Prior profiles already
show kernel push inlined. No performance prototype is introduced here.

## Validated state and next steps

The shared checker now gives print, future_yield and future_flush the void
completion types required by v12 section 6.12.0. Valid strict Graal code continues
after postfix ! and skips or handlers. The JVM and production Go CLI print
already returned actual void; Go scheduler natives and fixture/pipeline print
callbacks now agree. Raw serial AST/bytecode yield resumption also produces void
instead of leaking the preceding expression value or inserting nil.

All 334 checker roots, 269 selected Go roots and 149 selected JVM roots pass;
no skips and no root exceeds one minute. Both modes pass all 183 shared AST
fixtures under the unchanged warn harness, before and after the fix. All 542
strict shared exec fixtures pass in both modes and both harnesses (2168 passes).
Fresh JVM compatibility is 523/542, preserving every preceding source, oracle
and outcome. Nine raw compile errors and ten default diagnostic cases remain;
ten exact strict diagnostic checks pass. Actual-checkout focused roots and the
new shared fixture pass. Scoped vet and identical compiler rebuilds pass.
The required wrapper still stops on three inherited fingerprint/admission
preflight failures; these are recorded separately from passing scoped suites.

All 1343 pipe/channel application classes match W12 after only literal compiler
path normalization, with five checksum smokes per app. These are unranked
controls. Historical warmed ratios against handwritten standalone native Go
remain workload/compiler scoped: Future 1m 0.936918x qualified, Future 100k
1.011850x unqualified, clean pipe 3.330562x above target. Full normative v12 and
application-wide <=1.02x acceptance remain incomplete. Ordinary JVM tasks remain
virtual threads. No new timing qualification or backend lowering is claimed.

Next: general producer graphs and the remaining normative fixture/diagnostic
audit; helper-function async-context checking; native/free specificity; and
general append/copy, host marshalling, small-row stability and concurrent/IO
performance. Other kernel completions, the separate Able-to-Go generated yield/flush/cancel
helpers and compiler fixture print callbacks need their own audits. Wider void-union coercion,
inferred/top-level propagation and user nil/void Error implementations remain
undecided. Frozen workspaces, archived stdlib and canonical external stdlib are
untouched; authoritative spec bytes remain unchanged.

Design: `v12/design/graalvm-global-completion-contracts.md`.
Validation: `v12/docs/graal-global-completion-contracts-2026-11-08.json`.
Controls: `v12/docs/perf-baselines/2026-11-08-graal-global-completion-controls.md`.
Workspace: `/var/tmp/able-graal-global-completions-d3g5jdxd`; selected source2
(6028 inputs, 6026 mapped actual inputs), compiler2
`9cf32d71a564ae0400110de62bb2b46b99f8dc1c757568d7b4da17165f82de92`.
All heavy jobs use the original serial 3 GiB/zero-swap limits and 8 GiB host
reserve. Peak observed memory is 1.283 GiB; no OOM is observed.
Only owned rebuildable caches/tmp were removed: 1367547904
allocated bytes; immediate filesystem-free change 93777920
bytes. All 49433 preceding sealed evidence files verify unchanged.

The structured validation record preserves corrected baseline controls, all
remaining questions, resource reports and owned-cache cleanup. Verify the seal
and actual input hashes, then copy source2/compiler2 inputs into a fresh mutable
workspace. Redirect every cache/tmp path and JDK wrapper before any new job.
