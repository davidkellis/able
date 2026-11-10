# Primitive dynamic calls and consumer-specific linking

The previous import lane accepted signed integers and assumed every result was
an i64. This rejected ordinary dynamic String/bool/floating calls. It also made
`print(value())` fail when `value` was redefined to return a different type,
although the printing operation does not require a particular result type.
The applicable contract is v12 §§6.6, 6.10 and 13.4: late lookup, observable
redefinition, normal formatting and atomic symbol publication. This is an
incremental implementation of that contract, not the complete dynamic realm.

## Lowering and linking

Arguments now retain String, bool, f32 and f64 JVM carriers. The existing signed
integer widening lane remains. Explicit String/bool/f32/f64 result contexts
produce the matching return descriptor; ordinary typed calls link directly to
the generated MethodHandle. Arguments are emitted outside the surrounding
result context, so a bool destination does not coerce a dynamic argument.

Direct dynamic calls consumed by print/interpolation request formatting rather
than a statically asserted dynamic result type. At link time, `DynFormatting`
selects the actual primitive formatter. String returns pass through, floating
returns use the existing Able numeric formatter, and void executes the target
before returning the existing JVM unit spelling. A standalone call uses a
discard consumer, executing the target and dropping its result. Both consumers
are linked MethodHandles; warmed execution has no argument Object array,
reflective invocation or per-operation boxed value dispatch. User results are
never cached.

The symbol's site key includes both MethodType and consumer mode. This matters
because a typed String site and a formatted site can have the same JVM type:
after redefinition to an integer, the typed site must reject the changed shape
while the formatted site must print it. Redefinition retargets and publishes
all sites with the existing MutableCallSite synchronization. Return adaptation
is cold; normal exact typed calls retain the raw generated target.

Special consumer names use reserved `$able$format` / `$able$discard` JVM names.
Ordinary bootstrap callers can still use their previous arbitrary call name.
An early candidate broke an existing Java oracle by treating its ordinary name
`value` as a mode. The final compiler recognizes only the reserved names.

JVM long is shared by multiple Able numeric types. Existing exported semantic
ABI metadata still rejects narrow, unsigned and char signatures instead of
silently identifying them with i64. No implicit float widening, nominal class
identity bridge, general dynamic value carrier or interpreter fallback is
introduced here. Uncontextualized value-producing calls and `dyn.eval` still
default to the restricted i64 lane. Formatting recognizes a direct dynamic call,
not arbitrary expressions containing unknown dynamic values. `pkg.def`'s
existing result representation is unchanged pending the language decision.

## Correctness and retained failures

Accepted compiler `/var/tmp/ablegraal-v12-dynamic-scalars-fixed` has SHA
`4454477aa111a37085bf4de9628675a642e06b730060c746ad94ab8c1a6b36a7`.
An independent rebuild matches. JVM short passes in 84.029 s; focused checks
and vet pass. Strict Go tree-walker and bytecode packages pass in
113.737 s / 113.208 s with the same production sources and new shared fixture.

Coverage includes mixed primitive argument order, typed local/function return
contexts, negative zero, missing-target recovery, changed-signature rejection,
discarded effects and actual-result formatting through return-type changes.
The Java publication oracle checks 120,000 formatted and 120,000 discarded calls
across six barrier-synchronized replacement phases. Its void counter checks
40,000 effects, and a normal String caller remains separate from the formatter.
The existing unsigned export rejection and recovery are checked too.

The first candidate `b0ed5746` failed two existing JVM checks: the ordinary
bootstrap-name compatibility above and source diagnostics. The formatting
shortcut bypassed `emitExpr`'s source annotation and reported the containing
print column. Dynamic call lowering now preserves its own source position;
the existing expected diagnostic is unchanged. Retain the failing full-suite
log and candidate binary alongside the accepted build.

Shared fixture `13_15_dynimport_scalar_contexts` passes both Go interpreters
and JVM. A native Go compiler build also reproduces all eleven lines, but its
build explicitly warns that the dynamic path may use the interpreter. Count
that as hybrid semantic coverage, not a pure-native speed control. The ordinary
compiler fixture harness did not select the new fixture; its no-tests run is
retained and is not counted as validation. Preserve the initial relative-path
CLI build failure and the source-root run failure as well.

Canonical conformance is 304/374: 43 compile errors, 10 diagnostic-unverified,
11 setup-unverified and 6 output mismatches. Every preceding fixture input and
pass is preserved; there is no compiler panic. The earlier selective dynamic
import fixture now passes. The interface-dispatch fixture now compiles but
remains setup-unverified. Search-path dynamic import now compiles but fails
at runtime because source-backed package autoload is still missing. Neither
status change counts as a pass. The numbered 227-heading spec review remains
unverified.

## Performance scope

The unchanged 44-workload frontier and a separately counted mixed-scalar pilot
are measured with the accepted build. Their reports retain startup, dynamic
source compilation, excluded warmups, samples, checksums, native controls and
runtime-generated JARs. No correctness checks or builds run concurrently with
the primary timed windows. The unchanged frontier passes 26/44; 18 miss and
none fail compilation or checksums. All 96,000 excluded warmup and 93,000 timed
checksum records match. The new pilot takes 1.511008x native Go (2.450787 ms
against 1.621955 ms), with cohort ratios 1.493312, 1.544266, 1.516980, 1.492958
and 1.507574. Its 2,000 excluded warmup and 1,000 timed checksums all match.
The combined score is 26/45, with 19 misses. This tranche expands supported
dynamic calls; it does not establish a performance gain on the older corpus.

The largest existing miss is primitive String processing at 1.899486x Go.
Floating arithmetic is 1.331887x, outcome unions 1.529419x, and float literal
context 1.190784x. Keep all misses in the score. The root test wrapper verifies
374 seeded fixtures, then stops at the existing performance-evidence ledger
selection mismatch. Standalone JVM/Go verification above passes; the root
wrapper is not green and its failure is retained.

The new pilot passes changing String/bool/f32/f64 arguments to an independently
compiled runtime package, consumes its f64 result in a typed context and checks
an integer checksum. A 1024-step integer oracle is independent of both host
floating arithmetic and either implementation. Two dynamic package source
compilations happen before timing. The Go control computes the same work in
one goroutine per suite, with GOMAXPROCS=1; it does not spawn per operation.
The old 44 programs, counts and controls are unchanged. The new pilot is an
additional row, not a replacement for any preceding miss. Its initial
one-warmup smoke is checksum validation only, not steady-state evidence.

Run it separately with:

```sh
ABLE_HOME=/path/to/controlled/able-home \
  python3 v12/graal/bench_dynamic_scalars.py \
  --compiler current=/var/tmp/ablegraal --warmups 200 --samples 100 --cohorts 5 \
  --output /var/tmp/graal-dynamic-scalars.json
```

## Resume

Extend semantic ABI metadata and general dynamic values without erasing Able
numeric widths or nominal identities. Implement source-backed dynimport using
the canonical ordered module roots, preserving explicit runtime definitions
and redefinition. Complete remaining host/kernel handles, diagnostics/setup
verification, the 43 compile gaps and the normative inventory. Profile measured
misses with equivalent native controls. Full v12 and universal 1.02 are unmet.

The source-backed import audit narrows the next failure: `driver.Loader` already
includes available `DynImports` in its dependency order, and `compileLoaded`
emits those functions under package-qualified JVM names. The registry only
publishes entry-package methods through `Dyn.register`; loaded source packages
are never published. A public-name/JVM-name bridge must preserve the canonical
package graph, export visibility, one-time initialization, existing runtime
definitions, symbol replacement and defining-class identity. Use the existing
loader and explicit compiled/dynamic realm metadata; adding an independent Java
file/manifest search would duplicate canonical resolution and would not fix
publication. Packages created after compilation and changed runtime roots still
need true runtime loading, separately from exposing an existing compiled-backed
package. No source-backed fix or new pass is claimed in this checkpoint.

Source/evidence checkpoint:
`../docs/perf-baselines/2026-10-27-graal-dynamic-scalars-source-manifest.json`.
