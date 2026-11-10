# Wrapped callable fields before method fallback

Sections 7.4.3 and 9.4 give an actual callable field priority over a colliding
method or UFCS function. Runtime-defined code must select from the stored
value. The JVM previously selected the method from the field's optional/Result
type, even when that field held a function. This correction needs no new
language decision. The separate question about non-callable-field fallback
remains open; existing fallback behavior is preserved.

The new planner evaluates the receiver once and builds an ordinary returned
value handler around the field read. A present function is selected directly;
nil/Error selects the existing bound method or UFCS callable. Ordinary callable
invocation and partial application then evaluate arguments and invoke the
selected value. Selecting before arguments preserves the original function
when an argument mutates the field. A selected fallback retains the receiver's
identity, so later receiver-field mutations remain observable. An Error returned
by the selected function is its result and does not select the fallback.

This uses shared nominal fields, callable shapes and outcome lowering. It adds
no named-container or benchmark-specific translation. Static nullable callable
checks remain intact. The selected implementation covers wrapped ordinary
function values and fallback methods with a common callable signature. Broader
function families, Apply values, unions and differing arities/signatures still
need general runtime callable dispatch. A generic nominal owner whose field has
a concrete function type is covered; this does not establish generic function
family parity.

The ordinary `or` path also had a JVM verification bug: dynamic call staging
temporaries initialized only in a handler were included in the common frame.
Handler and success joins now use the common local prefix captured before the
branches. An independent bound-method handler test reproduces the failure on
the preceding frozen source. Live f64 values, void callables, returned/raised
Errors and nested wrappers are covered.

Reference comparison exposed two bytecode bugs. Method fallback was selected
again after arguments, allowing an argument to replace it with a newly installed
field. Lexical UFCS used plain member access, allowing a nil field to hide the
fallback. The bytecode evaluator now captures the bound fallback before
arguments and uses call-context lookup for lexical UFCS. Safe lexical calls
guard the receiver before lookup or arguments. Captured canonical methods still
use existing validated fast paths. The first fix bypassed these optimizations;
the full string trace test caught that regression and the corrected version
passes without weakening its assertions.

The regression group has eighteen independently specified dynamic scenarios:
zero arity, optional and Result functions, argument mutation, receiver evaluation
count, partial snapshots, global and lexical UFCS, void, live floating values,
safe receivers, overload fallback, argument errors, returned and raised Errors,
nested wrappers, safe lexical fallback and generic nominal owners. All thirty-six
exact-source Go CLI executions pass. The shared fixture has sixty-one expected
output lines. Its first combined draft reused the Error implementation name
Stop in several packages; distinct names fix the fixture setup without changing
the scenarios or output oracle. Both failed drafts remain in the evidence.

One legacy JVM test expected the wrong result, `99` for both a populated and
empty field. Its exact program text is unchanged. Both preceding and corrected
Go CLIs return `7` then `99` in both modes. The migrated JVM test now requires
that output; its original source and explicit migration record remain archived.
No preceding shared fixture source or output oracle changes.

Fresh full JVM short passes (403.053s package), as do both full strict Go
interpreter packages, checker/vet and all 1,093 Unicode cases. The fresh full
repeated compatibility audit is 393/428. All 427 preceding source hashes,
oracles and statuses remain unchanged. Eleven compile errors, ten unverified
diagnostics, three output mismatches and eleven unverified setup cases remain.
All 227 numbered spec headings still lack complete normative verification.
The root wrapper retains its dated performance-ledger mismatch.

Compiler:
`b2d69ef70e0603f971f96a674ab706fb4b866b06456464d5a2a55c533e694376`.
Reference:
`81639704842b08cfee578c7f7fe36affe4237c79a72aef832df830b19023d8ba`.
The corrected frozen overlay maps 6,373 paths, retaining two preceding deletions.
Four closed/workspace builds reproduce the compiler/reference hashes. Twelve
selected Go files are formatted and shorter than 1,000 lines. Parser/AST,
canonical stdlib and v12 specification sources are unchanged.

The direct Array literal lookup investigation remains separate. The annotated
Array probe succeeds only because the checker silently returns Unknown for the
missing member; no method selection is recorded. Explicit kernel imports make
the literal probe work. Do not count annotation as successful method resolution
or introduce global method visibility without reconciling ordinary scope rules.
Preserve both parsed type observations and CLI diagnostics for the next tranche.

Validation and timing are recorded in
[the dated record](../docs/perf-baselines/2026-10-29-graal-wrapped-field-priority.md)
and companion source manifest. A new matched native Go workload selects a
present closure or fallback on every eighth missing field. All sixty-five
checksum smokes pass, checking 194 warmup and 970 timed results. The preceding
146 benchmark inputs remain unchanged and three new inputs are appended.
These short samples establish correctness, not warmed performance.

The full sixty-five-workload plan fails continuous quiet admission because an
unrelated Go test job remains active; no full-window measurement starts. The
controller retains the unchanged monitor rules and now streams the first
interference observation, interrupting only its own active benchmark group if
a measured window is invalidated. Earlier performance scores do not transfer.
The separate new-workload diagnostic checks all 10,000 warmup and 1,000 timed
results across five cohorts. Its raw mean is 0.039065 times native Go; it is
explicitly unranked after failed admission and does not establish the target.

Continue general runtime callable/value/nominal interchange, the Array lookup
checker gap, remaining compatibility failures and the 227-heading normative
review. Full v12 conformance and universal warmed execution within 2% of native
Go remain unmet.

Process lesson: test colliding fields with a present callable, a missing value,
and an argument that changes that value. Comparing only successful field calls
misses delayed re-resolution. Broad reference tests must also retain canonical
dispatch optimizations when a semantic fix captures a method early.
