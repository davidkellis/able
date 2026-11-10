# Open constructor interface namespaces

Qualified calls such as `Tag.tag(box)` now derive an open interface's arguments
from the concrete receiver's applicable interface applications. Existing
interface values retain their captured dictionary and private implementation
proof. Selection still uses the shared implementation resolver after choosing
the interface application. Multiple distinct applications remain ambiguous.
Declaration matching includes source identity, declaration name and namespace;
a source filename alone cannot distinguish two interfaces in one file.

Sections 4.1.7, 10.1.3 and 10.3.3 provide the explicit constructor-pattern and
qualified-call contracts. An interface declaring `for M _` interprets `Self A`
as a constructor application. Shared checking previously substituted the fully
applied receiver for Self and then applied A again. The checker now separates
that constructor from its trailing arguments, preserving an already-bound
nominal prefix such as `Pair String`. Plain Self remains the complete receiver,
including inherited methods from interfaces with a concrete Self pattern. Only
an explicit Self application uses the constructor substitution. Hidden receiver and omitted owner binders
participate in inference and implementation obligations but do not change
source method generic arity, inferred AST arguments or diagnostic names.
This does not add general higher-kinded inference to ordinary generic calls.

Both Go runtimes also need the complete receiver pattern for implementation
applicability and method receiver checks. They now complete that pattern for a bound constructor prefix while
retaining the canonical source header. Bare constructors keep their existing
lookup behavior for inferred or absent instance arguments. The nominal
declaration determines the missing arity; fully applied receivers retain their
existing target rather than receiving duplicate arguments. This fixes qualified and ordinary method lookup on partially applied
nominal constructors. The translation is general and contains no named
container or benchmark-specific branch. Parser and canonical AST are unchanged.

Namespace fallback respects lexical values and resolved type parameters.
A generic parameter named T must retain its concrete methods even when a
surrounding generic interface is also named T. Interface namespaces cannot
invoke static methods: those require a concrete type or named implementation.
Positive controls cover both permitted static forms. Package qualification,
private producer dictionaries, competing consumer implementations, method
values, explicit method generics and unannotated callbacks have separate tests.

The shared fixture prints nine independently specified results in both strict
Go modes and verifier-backed JVM runs. Initial drafts exposed two bugs: the
Graal resolver confused same-file interface declarations, and Go method lookup
lost a bound constructor prefix. Those failures and corrected runs are retained.
The full Go suites exposed bare-constructor lookup, inherited plain Self and
fully applied receiver regressions in early candidates. Focused stdlib cases
and full suites are repeated after the general corrections. The first runtime
correction preserved the Graal binary, but the later checker correction changes
it. The final selected compiler receives fresh JVM/Go suites, checksum runs and
all timing windows. Earlier candidate records remain in an indexed experiment;
no timing score transfers to the corrected compiler.
The repository coverage runner also caught the new fixture's missing seeded
status; the metadata correction is recorded separately from the frozen code.
An exploratory trusted-runtime launcher used an unsupported CLI flag; its
failure remains alongside a corrected invocation using `run --skip-typecheck`.

The new performance workload defines a constructor interface and implementation
at runtime, then calls its generic method with an inline callback capturing a
mutable nominal offset. Equivalent Go uses the same generic receiver, argument,
inline closure and reduction. Neither adds an artificial runtime interface or
noinline boundary. Independent count controls check n(n-1)/2+7n. Short checksum
runs are separate from warmed performance qualification. All earlier benchmark
source inputs, failures and timing windows remain unchanged.

This closes concrete receiver inference for explicit trailing constructor holes,
not the full higher-kinded surface. Generic constrained receivers still expose
shared checker gaps. Nontrailing holes, method-generic-only applications,
phantom owner parameters, inference from nonreceiver arguments, arbitrary
namespace flow and Go runtime interface-alias lookup remain open. A retained
closed-alias probe executes on the JVM but still fails Go runtime lookup.
No spec rule or oracle was weakened to absorb these differences.

Production concurrency still uses JVM virtual threads; runtime Java classes and
scheduling are unchanged. The dated performance record reports this compiler's
fresh windows. Full v12 conformance and universal warmed runtime at most 1.02
times equivalent native Go remain unestablished.

A complete suite can expose several independent failures after its first one.
Classify all terminal failures before freezing a correction; an early progress
sample is not the suite's final failure inventory. Preserve each failed run and
repeat the focused regressions before the next full validation. Constructor
normalization must check declaration arity and retain inherited plain Self,
including canonical stdlib cases, rather than relying only on new typed examples.
