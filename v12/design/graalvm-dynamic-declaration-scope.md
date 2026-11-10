# Retained dynamic declaration scope

Section 6.10 defines dynamic packages as namespaces that can be extended.
Compiling each `dyn.def` as an isolated source file lost earlier nominal types,
aliases, private helpers and implementations. A new Future producer referencing
its preceding Error type was silently omitted; a previously installed Boolean
producer remained callable. The source and original output remain in evidence.

## Representation and publication

The Go parser supplies declaration spans and canonical AST categories. A cold
JAR resource, `META-INF/able-jvm-declarations`, carries a versioned Base64 source
snapshot with group keys, original declaration paths and incoming value names.
Java validates this envelope and passes it back to the same compiler. It never
lexes Able source. Static imports use the parsed module's import list.

Functions replace their same-name group, retaining overloads introduced together.
Nominal declarations share a type namespace. Each method name has a replacement
group under its parsed generic/where header, so extending a method block does
not discard its preceding methods. Implementations group by their header and
optional name, excluding visibility. A public/private change replaces that
group. Named distinct implementations remain distinct. AST spans preserve
Unicode, CRLF, private declarations and comments that resemble code.

A retained nominal keeps its original declaration path for logical identity.
A new declaration uses its new source path. This does not relax class-image,
dependency or loader checks. Source-backed packages collect spans and original
paths across their complete merged module before lowering changes the AST.

Successful compilation and registration commit the new snapshot. Parse and
compile failures leave it unchanged. Incoming declarations without an emitted
public callable clear any preceding callable target; ordinary relinking can
repair the site after a later valid definition. The typed dynamic ABI remains a
subset of the fully dynamic language, so making an unsupported replacement
visible is a correctness improvement, not full support for that replacement.

Initializers and main bodies are immediate, not replayable declarations. A unit
with global assignments also keeps its functions with the original initialized
program; later extensions do not recreate that state. This preserves existing
state but does not expose it to newly compiled functions. The retained global
reproducer is an explicit next task, not a passing declaration-scope claim.

The compiler still emits ordinary JVM methods and stable typed dynamic call
sites. Snapshot parsing and source compilation occur outside hot calls. There
are no per-container or benchmark-name lowering rules. Temporary merged source
units are retained for diagnostics and archived with the runtime inputs.

## Validation and remaining work

Dynamic package definitions now retain parsed nominal declarations, aliases,
private helpers, methods, implementations and imports for later extensions.
Retained nominals keep their source declaration identity; redeclarations get a
new identity. Replacement invalidates an old callable when the new declaration
has no supported public callable target. Failed definitions preserve the prior
snapshot. Existing initialized program state is kept without replaying its
initializers. Public/private implementation changes replace the same proof group.

Full JVM short passes (627.953s, 2071 pass events).
Both full strict Go suites pass (276.565s treewalker,
263.486s bytecode; 3227 events each). The shared fixture checks
seven output lines. Scoped vet and byte-identical closed rebuilds pass.
Compatibility is 429/462; all preceding 461 sources, oracles and statuses remain
unchanged. All 87 checksum smokes pass with 208 pinned inputs, preserving all
preceding 205. Short timings are unranked. Five accepted mutation controls build
and fail. Two exact programs agree across the JVM and both Go runtimes; additional
replacement and method-redefinition differences are retained.

The retained-declaration workload measures 0.077817x native Go, with a paired
descriptive 95% interval of 0.075644–0.080049. It meets the 1.02 limit in all five cohorts and the upper descriptive interval.
Quiet admission and whole-window monitoring pass, with no JIT compilation or invalidation overlapping measured calls.
JVM warmup is 100000 calls per cohort; Go receives 100. All 500500 excluded warmup
and 1000 measured checks pass. The previous compiler cannot run this workload
to a valid checksum and receives no speed score. No warmed qualification
transfers to the preceding 86 workloads.

A later dynamic function still cannot read an earlier mutable global on the
JVM; both Go runtimes return 7 in the retained reproducer. Fully dynamic typing,
value/type/callable interchange, relative namespace routing, generic exports,
and broader mutable nominal/proof publication remain open. The Go runtimes also
report ambiguous overloads when replacing a method and differ in private-import
errors. All 227 normative heading reviews remain unverified. The root runner
retains three historical spec-fingerprint failures. Full v12 and universal warmed
1.02x native Go remain unmet.

Two initial timings remain unqualified: the 10000-warmup run and the
100000-warmup repeat both show JDK activity near the final sample boundary. The
selected harness sleeps for 20ms before warmup and after the last sample to
separate teardown from the conservative 2ms JVM clock margin. These pauses are
excluded; the measured Able calls are unchanged. The selected audit traverses
all nested JIT XML nodes, including events under `tty`, rather than inspecting
only root-level nodes. A read-only re-audit of the preceding Future-context logs
also passes this complete traversal; those original files remain unchanged.
No prior workload inherits a new qualification.

The first full JVM attempt exposed the visibility-key collision. The existing
separately-published-proof test failed with both public and private proofs
retained. Revision 2 removes visibility from the replacement key and restarts
all JVM validation and checksum smokes. The partial first runs remain unselected.
The first visibility-control execution used the module root as its working
directory; its nested compiler could not build there. That rejected harness run
is retained. The corrected control runs from the compiler package and detects
the intended ambiguity. The first exact-program script also assumed Go would resolve a
function declared after a global initializer; the corrected shared probe declares
that function first. All original failures and reference differences are kept.

Five controls remove prior-snapshot passing, callable invalidation, per-method
grouping, retained nominal provenance or implementation visibility normalization.
Every mutant builds and fails its bounded probe. Additional checksum checks use
eight counts, including zero, one and the million-iteration boundary. The native
Go source uses ordinary generic records and inlinable functions/methods without
added dispatch, boxing or artificial synchronization.

The selected compiler is revision 2 in
`/var/tmp/able-graal-dynamic-declarations1`. Sixteen unique selected source inputs
and eight documents are published with a manifest linked to the preceding
immutable Future-context checkpoint. The canonical spec, parser/AST, Go runtimes
and all 543 pinned external runtime/stdlib inputs are unchanged.

Next, share dynamic global locations with later definitions without replaying
initializers or copying mutable state. Audit namespace ownership, old active
calls, object interchange across generations and symbol-granularity races.
Preserve typed ABI rejection cases as unsupported until the general dynamic
value model can execute them with the specified semantics.
