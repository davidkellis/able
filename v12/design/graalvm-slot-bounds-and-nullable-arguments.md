# Kernel slot bounds and nullable argument completion

Date: 2026-11-06
Status: implemented and validated within the scope below

## Contracts and implementation

Kernel Array slot indices are signed i32 values. Negative reads and writes
must fail, rather than returning a fabricated element or silently ignoring a
write. The JVM now raises an ordinary Able Error with the reference diagnostic
`array index must be non-negative`. Rejected writes preserve storage. This is
separate from user-facing get/set/indexing and their returned nil/IndexError
contracts; successful set completion and assigned-value expression results do
not change. Positive out-of-range reads of nullable kernel storage still yield
nil. Nonnullable out-of-range storage/default behavior needs separate review.

Final-parameter omission follows semantic nil alternatives, including bare nil,
!nil, aliases and explicit/named/nested unions. A shared guarded union walk now
supplies the JVM's omission and array-gap decisions. Open values remain distinct:
unknown parameter types do not establish optionality, while open array gaps
retain their existing nil representation. Ordinary Result parameters without nil
remain required. Canonical AST argument lists are never mutated.

Method matching resolves an already-bound receiver parameter before checking
arity and inferring remaining generics. This fixes an additional case found by
the regression tests: Array ?String's generic final element parameter is already
nullable, so write_slot(index) writes nil and push() appends nil. The same rule
applies to user-defined generic methods through the shared matcher. It is not a
container-specific optional-argument rule.

The spec clarifies the signed kernel boundary and spelling-independent omission.
Propagation, general void-union coercion, inferred/top-level propagation,
nil/void implementing Error, and Future value/handle rules are unchanged.

## Evidence and comparison limits

Fresh workspace: /var/tmp/able-graal-slot-bounds-__ehwykq. The preceding scoped
checkpoint remains sealed and read-only. Source snapshots preserve the initial
candidate and its failed test. The test mistakenly requested a partial write on
an Array with a nullable final element; that call instead supplies nil. The
corrected partial control uses a required integer element, and a separate test
covers the nullable default.

Before the fix, both Go runtimes and the JVM return a partial function for an
omitted final !nil alias. The JVM's corrected result follows transparent union
semantics. The Go omission implementations and checker still need alignment;
source-checking modes must not be advertised as completing this rule. In
particular, the reference runtime checks nullable AST syntax rather than the
resolved signature. Preserve that discrepancy instead of changing its oracle.

Both Go runtimes reject a negative slot index as a native runtime diagnostic;
the JVM previously completed successfully. Go currently bypasses rescue for
this native diagnostic, whereas the corrected JVM surfaces an Able exception.
The spec's ordinary exception contract requires a separate Go error-boundary
correction. The initial Go omission probe accidentally shared a directory with
another main; retain its invalid duplicate-main record and use the isolated
probe for the comparison.

Focused JVM coverage includes native scalar/float/wide/nominal/nullable storage,
retained/bound/partial/safe calls, argument effects, virtual tasks and Future
failure, dynamic producer-owned arrays, equivalent nullable spellings, generic
owners and nonnullable Result partials. Existing nullable gaps, kernel callable
selection, omission/replacement, capture and spawn cases are regression inputs.

The selected compiler2/source5 has 5829 frozen inputs. Targeted validation passes
228 JVM roots, 624 leaf cases and 682 total pass events; the longest root takes
53.66 seconds. Shared cases 13_43 and 13_44 pass both strict Go fixture/parity
harnesses in each mode. Scoped vet and an identical cold rebuild pass. The
repository wrapper retains its three pre-existing fingerprint failures.
The preceding full JVM/Go/frontend/corpus records remain historical; this is
not a new complete-suite or complete-corpus result.

Six fresh warmed rows qualify, with means 0.090321–0.815673x native Go and clean
JIT windows. Independent checks verify 60 raw streams and 2,653,000 checksummed
values, original/frozen inputs, means and paired confidence intervals. The
remaining 24 rows from the preceding 29-row selection need requalification.
See the dated performance record for individual results.

An explicit-generic control, f<!nil>(), still yields a partial function. The
corrected receiver-bound completion does not close that free-function gap.
The new hot omitted-tail workload initially reproduces the known compact
comparison parser failure; its exact source is retained, and the separately
spaced input qualifies. Neither failing control is counted as a pass.

No OOM is observed. Every job uses the verified 3 GiB/zero-swap runner with an
8 GiB host reserve; the maximum observed task memory is 1.137 GiB.
Cleanup verifies 106 compressed files and reclaims
1.230 GiB logical /
1.251 GiB allocated data. Only this run's
rebuildable Go caches are deleted. Prior frozen workspaces, canonical stdlib
and archived sources remain untouched.
No full-v12 or universal native-Go parity claim follows from this increment.

## Next work

Align Go omission and native-error boundaries with the clarified contracts.
Check explicit generic argument completion and unresolved generic signatures,
remaining signed kernel parameter validation and nonnullable gap/read behavior.
Complete opaque polymorphic schemes, captured generic callables, foreign
executable/constructor graphs, normative acceptance and broader concurrent/IO
applications. Keep all existing void/Error and source-diagnostic design
questions explicit.


Public validation: `v12/docs/graal-slot-bounds-nullable-arguments-2026-11-06.json`.
Performance: `v12/docs/perf-baselines/2026-11-06-graal-slot-bounds-nullable-arguments.md`.
The workspace is sealed after publication and independent final verification.
