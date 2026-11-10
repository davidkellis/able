# Runtime source-backed dynamic packages

The JVM could compile a source-backed `dynimport` but never publish its target
into the dynamic registry. The Go loader had included available dynamic modules
in the static graph, where their JVM names were package-qualified. This also
let malformed dynamic-only source reject the static application before use.
v12 §§6.10, 13.4 and 13.7 require runtime lookup through canonical module roots,
recoverable failures, public exports, atomic symbol replacement and late calls.

## Runtime loading

Graal asks the shared loader to defer dynamic imports. Its new opt-in
`ResolveDynamicAtUse` flag leaves the existing Go loader behavior unchanged.
Static imports remain dependencies. Dynamic-only source can be absent or
repaired after the application was compiled.

CLI-generated artifacts carry a source-context record naming the original
entry. On an unresolved call, the defining Program class supplies that context.
`DynSource` reads the class's actual archive, avoiding parent-first resource
lookup across dynamic class loaders. It invokes the same compiler with
`-dynamic-package`, using `moduleenv.EntrySearchPaths` and `driver.Loader`.
Runtime environment roots, manifests, canonical stdlib selection, collisions
and kernel discovery therefore use the shared resolver. There is no second
Java implementation of source discovery or parsing.

A temporary wrapper is only a loader entry. The requested package becomes the
compiler entry, retaining its complete file assembly, public function ABI,
dependency order and source origins. The wrapper never enters the generated
program. Existing source initializers execute once before targets publish.
Static imports persist for subsequent `pkg.def` calls. Generated definitions
and `dyn.eval` inherit the original entry context through explicit Class
arguments; legacy Java helper signatures remain available.

Concurrent first calls share one in-flight package load. Missing or broken
loads can be retried after source repair. An explicit runtime namespace takes
precedence over disk source; source publication uses the same package lock as
definition publication and checks for that namespace again. Existing mutable
state and unrelated functions retain their original defining class when one
function is replaced. A recursive load on its own initializer thread reports
an error rather than joining its own pending completion.

`dyn.package` can trigger source loading before a function call. Its failure
stays in an Able result. A typed loader `PackageNotFoundError` preserves the
old diagnostic and distinguishes an absent requested namespace from a missing
dependency of an existing package. Only the former gets compiler exit status 3
for this private runtime protocol. This avoids parsing diagnostics as data.

## Warmed calls

An unresolved MutableCallSite initially combines a zero-argument resolver with
the exact typed invoker. Loading and publication replace it with the normal
typed target or consumer-specific formatter/discarder. Valid calls perform no
source scan, namespace-map lookup, reflective invocation, boxed argument array
or result caching. Site keys retain the caller class for cold source context.
The existing semantic ABI guards still reject ambiguous long carriers;
nominal/general dynamic values remain incomplete.

All source compilation, publication and initial linking in the new benchmark
happen in the recorded install phase, before excluded warmups and samples.
Ordinary warmed execution, including GC, is still measured. A repeated missing
lookup remains a cold resolver operation and may compile again; no stale
negative cache hides later source creation.

## Verification and retained failures

Accepted compiler `/var/tmp/ablegraal-v12-source-packages-fixed` has SHA
`b91109761f1798ac9afd7e340d152788cf9589df1a997ea37bd6474e8de0b083`;
its independent rebuild matches. JVM short passes in 114.923 s. Both full
strict Go interpreter packages pass in 117.864 s / 116.840 s. Focused tests,
the full driver package and vet pass.

Canonical conformance is 306/375: 43 compile errors, 10 diagnostic-unverified,
11 setup-unverified and 5 output mismatches. All 374 preceding fixture inputs
and every preceding pass are preserved; there is no compiler panic. The module
search-path override fixture and new shared fixture
`13_16_source_backed_dynimport` pass. The new fixture exercises multiple source
files, static helper imports, state, package lookup and redefinition on JVM
and both strict Go modes. No normative spec/AST/parser/stdlib source changes.

The initial new shared fixture called a later function from a top-level
initializer; both Go references reported an undefined name. Its corrected form
calls the second-file helper after initialization. Keep both failed reference
logs. A stronger JVM-only initialization case remains separate from shared
parity. The original candidate's corpus also happened to match a known future
ordering fixture that had previously mismatched; that scheduling observation
is retained, not claimed as a semantic correction. The fixed corpus retains
that prior mismatch.

Candidate `e8fb57a0` failed the existing missing-package diagnostic check. The
runtime exposed its source compiler's error instead of the established
`dyn.package` missing-namespace message. The typed missing-namespace status
fix preserves the old expectation; the test was not weakened. Retain the
failing JVM/corpus logs and exact rejected sources/binaries.

Additional tests cover source created after compilation, roots added at runtime,
original entry context across generated code/eval, public/private exports,
retained static imports, explicit namespace priority, and absent-vs-broken
dependency status. The Java oracle repairs a missing and then malformed source
at the same call site. Eight virtual callers check 8,000 varying String calls;
the compiler wrapper observes exactly two failed attempts, one successful
concurrent source load and one explicit redefinition. Further reads verify
state is not reinitialized by lookup or unrelated replacement.

The root wrapper verifies 375 seeded fixtures, then retains its existing
performance-ledger mismatch. It is not green; the standalone suites above pass.

## Measurements

Retain fresh measurements of all unchanged 44 frontier rows and the preceding
mixed-scalar row. A separately counted source-backed variant uses the same
mixed-scalar program, integer oracle and native Go control; only acquisition of
the helper changes. Its package comes from an explicit runtime source root,
rather than `pkg.def`. Reports retain every install/warmup/sample record,
control, parent/dynamic JAR, source view and failure. No checks, builds or broad
source copying run concurrently with the primary timed windows. The unchanged
frontier passes 25/44, with 19 misses and no failed compilation/checksum. The
preceding mixed-scalar pilot takes 1.456945x Go (2.362563 ms / 1.621586 ms).
The new source-backed variant takes 1.430407x (2.317116 ms / 1.619899 ms).
Both miss. Combined: 25/46, twenty-one misses. All 100,000 excluded warmup
and 95,000 timed checksum records match. A one-warmup smoke is retained as
checksum validation only, not steady-state evidence.

Await's primary ratio is 1.020034x, outside the strict limit. Its five cohort
ratios range from 0.967701 to 1.096596. A separate paired repeat with the same
long window takes 1.006526x Go for the current compiler and 0.995205x for the
preceding compiler; all 15,000 warmup and 75,000 timed checksums match. Both
pass that repeat, but it does not replace the primary miss or improve the
25/46 score. No await speedup or universal result is established.

```sh
ABLE_HOME=/path/to/controlled/able-home \
  python3 v12/graal/bench_source_packages.py \
  --compiler current=/var/tmp/ablegraal --warmups 200 --samples 100 --cohorts 5 \
  --output /var/tmp/graal-source-packages.json
```

## Remaining work

Full v12 and universal warmed 1.02 are unmet. Extend numeric/nominal/general
dynamic ABI and namespace values, generic/overloaded exports, definition/evaluation scope,
initializer reentrancy and cross-package concurrent initialization, loader
ownership/reclamation and artifact deployment without original source context.
Old artifacts and direct in-memory compiler helpers without source-context
metadata keep explicit definitions but do not acquire this autoload capability.
Complete host/kernel handles, diagnostics/setup verification, the remaining
43 compile gaps and the 227-heading normative review.

The largest measured preceding miss, primitive String source construction,
decodes UTF-8 and later re-encodes an immutable byte snapshot. A future general
primitive bridge/use proof could remove that round trip while retaining strict
encoding checks, copy timing and alias isolation. Do not special-case a workload
or replace its native control. Other floating, result, dispatch, handoff and
text-array misses remain in the performance corpus.

Source/evidence checkpoint:
`../docs/perf-baselines/2026-10-27-graal-source-packages-source-manifest.json`.
