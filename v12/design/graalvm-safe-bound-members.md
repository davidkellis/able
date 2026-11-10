# Safe bound members and void callable values

Section 6.3.4 applies safe navigation to member access as well as immediate
calls. A present receiver must produce the ordinary bound method value;
capturing it must not invoke the method. A nil receiver produces nil. Receiver
evaluation happens once, and later invocation retains the captured receiver
and observes mutations to that object. Existing callable fields keep their
ordinary member-access path and priority.

Extend the cached safe expression plan to member access. Its hygienic receiver
binding feeds the ordinary partial/bound-member planner after the nil guard.
Inference, scanning, capture and emission use the same derived expression.
Nullable results stay flattened; Results keep the additional nil alternative.
The existing operand-prefix and branch-local join rules also apply to captured
members. No nominal spelling or container name selects a lowering rule.

Safe generic factory calls now share ordinary receiver-context inference.
Nullable factories retain the optional source carrier while resolving methods
against the present payload. Struct literal inference uses the payload of an
expected optional/result type as its nominal context. This supplies generic
arguments without changing the shared nominal representation or accepting an
incompatible concrete receiver specialization.

Bound void methods exposed two representations for the same callable result:
raw JVM void and the Able void value. Canonicalize first-class callable results
to Unit. Physical static methods may still return JVM void; their lambda and
partial adapters supply Unit. Function bodies returning Unit preserve the
existing discard, explicit-return, raise and ensure behavior. Hash traversal,
generator callback inference/emission and generic callable matching use that
same semantic void result. Callback bridges consume the returned Unit, and
non-void hash callbacks remain rejected.

The first candidate omitted several callback bridges and regressed existing
hash, generator and dependent workloads. Keep its failed full suite, matrix
and three failed smokes. The corrected compiler is
`6a070d632c442e0e0891d710b10fad3239d3fe0c16e18fa8282c2461165c1773`;
failed-candidate measurements do not transfer to it. Matching frozen-overlay,
workspace and closed-source builds reproduce that compiler. The unchanged Go
reference is
`57e24e26e49bf9cf35bdc4f7eae7acde8aaa0305ae72965c8aaa2a73e985a78b`.
The closed build contains 6,369 paths, including the preceding two deletions.
All seventeen selected Go files are formatted and shorter than 1,000 lines.

Twelve programs run both statically and from runtime-defined packages on the
JVM. They exercise deferred/zero-arity invocation, receiver evaluation and
capture, mutation, void, partials, UFCS and lexical scope, generic and interface
methods, Results, live wide operands, callable fields, redundant navigation
and contextual overloads. Two factory programs cover present/nil generic
receivers in both source modes. Additional tests cover empty/named/partial
void callables, fields, arrays, Future cancellation, cleanup and diagnostics.
The shared runtime-defined exec fixture has twenty-six expected output lines
and passes both strict Go modes.

Independent Go CLI probes pass all twenty-eight runtime-defined cases. Static
checking passes twelve of twenty-eight: eight cases, executed in both modes,
still fail around nullable callable shapes. These are checker gaps under the
existing spec, not missing language decisions. Keep their exact sources and
diagnostics separate from the passing shared fixture. Earlier checker gaps
and general dynamic nominal/value/arity interchange remain open.

The new benchmark captures bound interface methods, including a void method,
from present/nil runtime-defined receivers. Native Go performs the same
interface binding, default closures and mutations. The million-step checksum
is independently derived as 437508750000. The preceding sixty-three workload
inputs, oracles, flags and timing windows remain unchanged; three new inputs
bring the input inventory to 146. Short checksum runs are correctness checks.
The corrected compiler's longer new-workload diagnostic runs concurrently
with validation and is unranked.

The full corrected JVM short suite passes (544.903s package, 545.934s wall).
Both full strict Go suites pass (230.039s/229.961s package), as does the checker.
Those Go/checker results precede the final JVM bridge correction: comparing
the frozen overlays proves that all nine subsequent changes are confined to
the JVM backend, and rebuilding the reference reproduces its original hash.
The shared fixtures are unchanged between those runs. Fresh corrected vet and
all 1,093 Unicode cases pass.

The fresh full compatibility audit passes 391/426 with two executions per
runnable fixture. All 425 preceding sources, oracles and statuses are unchanged.
Eleven compile errors, ten unverified diagnostics, three output mismatches and
eleven unverified setup cases remain. All 227 numbered spec headings still
have unverified review status. All sixty-four fresh checksum smokes pass,
checking 191 excluded warmup and 955 timed checksums across old/current JVM
compilers and native Go. These short samples do not establish warmed speed.
The root wrapper still fails its dated performance-ledger selection check;
the direct JVM/Go results above do not turn that failure into a pass.

The qualified sixty-four-workload controller passes semantic admission, then
fails idle admission: unrelated Go build/test and jobs processes remain active
within the 120-second admission window. No timing starts. The required quiet
interval remains sixty seconds and whole-window observation remains unchanged.
Preserve those observations; no unrelated process is suspended or terminated.
The historical 56/60 score belongs to an older compiler and is not transferred.

Compatibility and performance admission results are recorded in
[the dated evidence file](../docs/perf-baselines/2026-10-29-graal-safe-bound-members.md)
and its companion source manifest. Full v12 conformance and the universal
warmed 1.02 limit remain open.

Next, correct nullable callable shapes in the whole-program checker while
retaining these before-change diagnostics. Complete runtime selection where
wrapped callable fields collide with methods, then general dynamic value and
nominal interchange. Preserve the remaining compatibility failures and review
the spec's normative requirements beyond the fixture inventory. A new timing
attempt must verify the compiler, all 146 inputs and canonical-library
manifests, and pass the unchanged idle/activity monitor. Do not overwrite
failed admission records or alter unrelated processes to obtain a window.

Process lesson: changing a shared callable carrier requires checking every
callback consumer and physical invocation descriptor before freezing the
candidate. Focused bound-member tests alone did not expose the first draft's
hash/generator regressions. Full compatibility and all preceding checksum
smokes are required before admitting timing for a new binary.
