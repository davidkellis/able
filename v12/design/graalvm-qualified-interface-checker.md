# Qualified interface receivers and callback contexts

Qualified instance calls expose the complete interface method signature. The
shared checker previously bound away the explicit receiver in `Trait.method(x,
...)`, so valid calls failed arity checks and `Self` results lost their concrete
type. This tranche keeps an inferred, constrained receiver in that signature.
Its internal binder participates in substitution and implementation checks,
but never appears in source generic argument counts, inferred AST type arguments
or diagnostics. Explicit method type arguments still name only method generics.

The raw interface signature determines whether a method has a Self receiver.
Static methods require a concrete type or named implementation. Qualified
methods whose signatures are static-only require a concrete receiver; an
existential interface value cannot supply erased nested Self information.
Ordinary dynamically safe interface methods retain bound receiver behavior.

Type and value provenance matters independently of their apparent type.
`pkg.Trait` denotes a namespace, while `pkg.view` can hold a value of that same
interface type. Environments and package exports now retain this distinction
through imports, renames and reexports. Lexical bindings shadow namespaces.
This avoids dropping the explicit receiver from a namespace call or requiring
one for a bound value call. Declaration provenance is explicit in checker test
environments too. Higher-kinded Self inference, copied type-definition values,
arbitrary flow provenance and general namespace coherence remain open.

Graal lowering also needs context when an imported generic interface method
receives an unannotated callback. It now passes the selected declaration's
original signature, explicit method arguments, receiver substitution and
argument expressions through the existing specialization argument matcher.
Earlier concrete arguments can then constrain later callbacks. This preserves
the shared nominal translation rules and does not introduce a type-specific
fast path. Same-module checker inference and imported-module lowering are
tested independently: the repaired checker can otherwise mask a deliberately
disabled lowering step.

The shared fixture exercises explicit and inferred generic results, nested
callback Self, returned Self, method values and interface-view receivers. Both
Go modes run it with checking enabled. Additional tests reject missing
implementations, excess source type arguments, incompatible returns and unsafe
existential calls, and cover package values, aliases and reexports. The seven
original programs retain their pre-correction failures and trusted executions.

Test-authoring failures remain evidence. A proposed negative typed-pattern
assignment was legal under section 5.2.7: mismatch returns Error without a
binding. Its corrected negative checks an incompatible function return.
The first namespace fix also misclassified package-held interface values;
the declaration-provenance correction has a separate regression test.
An initial mutation control disabled contextual lowering but passed because
the repaired same-module checker had already supplied its callback types.
The imported-module control isolates the required lowering behavior instead.

The new performance workload defines its generic interface and implementation
at runtime, then calls the qualified method directly in a bounded i64 loop.
The callback captures a mutable nominal offset. Equivalent Go uses a generic
free function with the same receiver, arguments and inline closure. Neither
side adds an artificial interface or noinline boundary. Independent count
controls use n(n-1)/2+7n. Checksum smoke runs and qualified warmed measurements
remain separate; all earlier source inputs and timing windows are retained.

Java runtime classes and production scheduling are unchanged. Able tasks use
JVM virtual threads. The preceding await profile points to channel commit and
locking; it does not establish a new optimization. Full v12 conformance and
universal warmed runtime at most 1.02 times equivalent native Go remain open.
The dated performance record contains the selected compiler's final results.

Additional higher-kinded probes remain outside the shared fixture and its
compatibility score. A closed interface alias call runs on the JVM, while both
Go checkers reject its implementation substitution and both trusted runtimes
cannot resolve the alias value. A direct open `Tag.tag(box)` call runs in both
trusted Go modes but fails JVM definition-value lowering; both Go checkers also
reject it. Retain these distinctions for the next constructor/interface review,
including the rules for omitted owner arguments. They do not certify that
broader surface or change the spec.

Performance review checks qualification flags, every cohort and the interval
before reporting a pass. The primary callback window overlaps ForkJoinPool
worker compilation; await and retired unions have JIT-clean cohort/interval
misses. Complete predeclared follow-ups retain those initial failures. Outer
program disassembly matches the preceding compiler. Dynamic program disassembly
matches only after mapping metadata-backed nominal/global declaration identities;
the class bytes differ. No code speedup is inferred from a fresh timing window.

Harness copies must include monitor support, source and nested class files.
The first follow-up launchers missed support files; two later metadata steps
failed after collecting all payloads. Their original reports stay archived.
Recovery verifies the exact encoding of every original timing/source field.
The adapter's incorrect Go warmup metadata is retained and corrected from the
actual commands and records. Recovery never reruns a measured payload. Analysis reads sample and
warmup counts from the predeclared command, rather than carrying primary-window
constants into a larger follow-up. All checksum, JIT and ratio gates remain.
