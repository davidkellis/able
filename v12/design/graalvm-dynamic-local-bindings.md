# Live helper bindings in runtime-defined bodies

Date: 2026-11-01

Runtime-defined bodies previously compiled unqualified helper calls directly to
that source generation. A saved partial could therefore keep calling an old
helper after the package replaced it. The supported calls now use typed native
mutable call sites owned by the dynamic namespace. The selected partial keeps
its body while that body's helper calls observe current package definitions.
Full v12 conformance and the universal warmed 1.02x native Go limit remain unmet.
The specification is unchanged.

The checked compiler source is frozen in
`/var/tmp/able-graal-live-symbols1/source-closure5.json`, with its Go overlay in
`overlay5.json` and executable `compiler6` in the same directory. Its parent is
the immutable `/var/tmp/able-graal-dynamic-omissions1` checkpoint. Validation and
performance results will be recorded in the dated local-bindings report.

## Native linking and private access

The compiler emits internal `META-INF/able-jvm-local-abi` declarations, separate
from public exports. Its reserved local-call marker obtains the namespace from
the defining class loader rather than a temporary source filename. Private
helpers receive the same producer-owned argument decoders, default factories,
partial factories and result encoders as supported public functions. They stay
absent from the public dynamic ABI. External attempts to import them still fail.

Linking selects a native MethodHandle and installs ordinary typed argument and
result filters. Stable hot calls perform neither declaration parsing nor
reflection. Underapplication uses the producer's factory, preserving converted
arguments and the selected body. It bypasses the static partial emitter.
Contextually required generic record fields use their expected carriers and
checked semantic projection when their input is an open value. Dynamic module
initializers likewise check open values at their required storage boundary.
Primitive method consumers retain checked native receivers; a known String
helper can therefore feed the existing String method lowering.
Declared callable parameters supply placeholder/lambda construction context;
argument expressions still finish before producer-owned conversion filters run.

Open numeric casts now select the existing primitive cast lowerer by semantic
identity. The producer executes once and Future observation precedes selection.
Native narrowing, wide-integer conversions, floating-point rounding and range
checks are shared with static casts. Invalid nonnumeric values raise an Error.
This closes a nullable-float arithmetic regression exposed by the checksum sweep.

Typed destructuring can probe open primitive values, nullable/results, and
anonymous primitive unions through the ordinary semantic pattern matcher.
Numeric widening and Future observation use the existing projection rules.
The probe commits no bindings on a miss. Nominal and handle type annotations
outside this checked primitive boundary remain separate work.

While a new generation initializes, its own call sites use its staged native
definitions. Publication relinks existing sites only after initialization and
native-target preparation succeed. Failed initialization preserves the prior
JVM namespace publication. Removing an eligible declaration invalidates its
previous sites; a later compatible definition can repair them.

## Nominal carrier ownership

A function signature can retain a nominal value even when no package global
mentions its type. Replacement programs now retain actual nominal carrier
owners found in native parameter and return signatures. The existing sharing
mechanism still requires matching semantic identities, class bytes and the
complete dependency graph. This preserves the tested Array alias across a
private-helper redefinition without a container-specific lowering rule or a
chain retaining every prior Program loader.

## Current boundary and remaining work

New unqualified linking is limited to ordinary, non-generic, non-overloaded
package source functions with explicit scalar, nullable-scalar, result-scalar,
or void return types. Parameters can use existing native nominal/callable
bridges. Inferred, nominal-returning and Future-returning declarations retain
their preceding lowering. Generic/overloaded dispatch, live naked function
references and all open Future/await consumers still need implementation.
Internal metadata covers additional ordinary declarations so an existing site
can validate a replacement or reject an incompatible shape.

An initial broader rollout broke inferred native Future payload identities,
handle storage/await operations, and contextual nominal carriers. Those failed
runs remain in the workspace. The final eligibility boundary avoids claiming
support before all of those consumers exist. Required typed Future handle tests
continue to exercise their preceding native lowering.

The exact programs also retain reference differences. The tree-walker selects an
unqualified helper before argument effects, while the JVM currently selects it
after supplied arguments complete. Bytecode and tree-walker partial-selection
results differ. The maintainer has been asked to choose that call-order rule;
no spec wording is changed here. Failed initializer publication and private
import recovery also differ between the JVM and Go references. These cases are
separate from the shared fixture, which contains only common behavior.
The numeric probes retain two more differences: both Go runtimes return the
minimum i64 for a floating-point value at 2^63, contrary to the cast range check,
and reject a numeric cast on a Future instead of observing its numeric payload.

A static unannotated callable returned from a dynamic call still requires more
work: `value := callback(); value(1)` can fail lowering, while an explicit
callable annotation works. Preserve the failed probes when continuing this
work. The general indexed-update performance miss also remains an acceptance
failure until a new qualified measurement proves otherwise.

## Verification approach and lessons

Freeze Go sources and every embedded Java source together before full JVM
validation. Child compilers must use that same overlay; mixed runtime ABIs are
invalid evidence. Adding a Go file during a run also changes the child package's
input set, even when the older files are overlaid; stop the old run first. One
such superseded child build failure is retained and excluded from final results.
Run the shared fixture through both strict Go harnesses and
keep executor-dependent Future examples separate. A goroutine-only channel
example does not qualify as a deterministic shared fixture.

The new workload captures a closure before replacing its private helper, then
executes the saved body in a dynamic loop. Native Go uses an ordinary helper
and an inlineable closure with the same arithmetic. An independent series-sum
oracle checks each iteration count. The parent compiler fails the one-element
case with checksum 3 instead of 7; the current compiler passes it. Warmup,
compilation, installation and timed execution remain separate. Short checksum
smokes carry no performance qualification.
