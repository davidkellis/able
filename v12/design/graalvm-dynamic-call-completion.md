# Dynamic named call completion

Date: 2026-11-01

This tranche extends the checked producer-owned native argument boundary to
final-nullable omission and partial application for tested non-generic dynamic
functions. It also corrects primitive inputs to semantic parameters, direct
dynamic `or` handling and synthetic callable capture bookkeeping. The v12
specification remains unchanged. Full v12 and universal warmed execution within
1.02 times equivalent native Go remain unmet.

## Defaults and partials

Under §7.4.1, omitting just the final nullable parameter completes the call with
nil. Supplying fewer required arguments produces a callable. For example,
`label(prefix, count, tag)` with nullable `tag` returns its ordinary result when
given two arguments; given one argument, it captures that prefix in a partial
whose remaining final parameter is still nullable.

The existing four-column `META-INF/able-jvm-arguments` format is unchanged.
Declaration-owned helpers gain zero-argument `omitted$N` methods and
`partial$N` factories. A default uses ordinary nil conversion into the exact
native parameter carrier, including named nullable unions and result layouts.
A partial uses the shared native partial class generator and semantic callable
encoding. Converted supplied arguments become native captures; remaining
parameters retain their complete callable signature. No nominal container or
application receives a special lowering rule.

Linking validates the original descriptor and published Able declaration.
An exact nullable factory is bound with MethodHandles.collectArguments; a
partial factory replaces an under-applied native target. Supplied argument
filters preserve their order. The stable target contains typed method-handle
composition, without a per-call symbol lookup, reflective invocation or argument
array. Incompatible replacements install an error target, and later compatible
definitions repair the same call site.

Dynamic-name selection occurs after supplied argument expressions run, matching
both Go runtimes. A redefinition performed by an argument therefore affects
the selected function. The constructed partial retains that selected body and
converted prefix. Rebinding a scalar argument later does not change its stored
capture; mutating an aliased Array remains observable. Required Future handles
remain handles and can still be pending when the partial is called.

Two deeper differences remain explicit. The JVM checks the supplied prefix at
construction; both Go runtimes defer a bad parameter until invocation and can
produce an uncaught interpreter diagnostic. Also, an old JVM body still freezes
unqualified helper references: redefining a helper after partial construction
prints `13, 103` in the retained JVM probe and `103, 103` in both Go runtimes.
The selected body is correctly retained, but its namespace dependencies need
further implementation. A naked dynamic function reference remains a separate
live-proxy requirement.

## Semantic inputs and results

Typed primitives keep their native call-site carriers. When a semantic target
requires a checked projection, the producer helper supplies a shared semantic
packer for the exact primitive type. This covers optional/result inputs and
retains signedness, width, char identity and the distinction between nil and
void. Native-to-native scalar adaptation keeps its existing path.

A complete non-scalar expected result requests the encoded dynamic value before
ordinary checked projection. Typed function patterns use that same raw subject
instead of an inferred integer carrier. This supports typed partial results
and returned callbacks without inventing a callable signature for an untyped
dynamic name.

Direct dynamic `or` operands request their actual returned outcome. An Error
or nil reaches the handler; a raised exception continues to rescue. Required
Future handles are preserved where the result context requires them. This
inference change is restricted to direct dynamic calls: the rejected broad
change altered an ordinary Future-result context.

## Helper ownership and local slots

Helpers must be loaded by the current producer's class loader. Loading by name
through that loader alone is insufficient: a missing child class can resolve to
a same-named parent helper. This was reproduced by removing a producer helper
class from an otherwise valid artifact while retaining that helper in the parent
JAR.
The cold linker now rejects that fallback for argument decoders, defaults and
partials. No additional ownership check runs on the hot target.

Synthetic callable adapters also have independent local slots. Copying the
enclosing generator's captured-slot map caused an integer parameter to be read
as a captured reference. Conversion contexts now clear captured-slot and
undefined-binding bookkeeping while retaining their type/namespace context.
The regression combines typed dynamic callbacks with a later mutable local.

## Validation and performance

The dated record supplies final counts, compiler identities and four measured
rows: `v12/docs/perf-baselines/2026-11-01-graal-dynamic-call-completion.md`.
Eighteen exact programs cover defaults, aliases, typed callbacks, widths,
Future handles, argument effects, selected bodies and replacement repair.
Eleven agree across all three runtimes; the remaining reference differences
are retained. The two shared fixtures check 19 and 22 output lines.

Eighteen artifact controls include absent, malformed, duplicate, incompatible
and missing helper metadata. The parent-helper collision is also a permanent
three-path Java oracle. Five built mutations independently disable ownership,
capture isolation, partial generation, nullable defaults and scalar packers;
each must fail its corresponding behavioral test. Forty benchmark count and
boundary controls exercise both new native Go/JVM programs.

Both new benchmarks define and replace a function before warmup. The native Go
controls use ordinary inlinable functions or non-escaping closures, with the
same inputs, count guard and arithmetic checksum. Definition, launch and warmup
remain outside the steady samples and are recorded separately. A short warmed
probe establishes no qualification. Final windows require quiet admission,
whole-window build/test monitoring and complete recursive JIT phase audits.

Runtime-dependent overload/generic selection, fully dynamic typing, retired
nominal generations, relative namespace routing, live callable references,
general unknown-receiver calls and simple indexed writes remain open. The
pending dynamic indexed-write ordering decision is unchanged. The normative
heading inventory remains unverified; corpus compatibility is not a percentage
of language completion.

## Process notes

Freeze Java runtime sources for the whole JVM suite. An isolated Go overlay
must also freeze every changed Java source used by its child compiler builds.
Keep individual tests below one minute and set the aggregate package timeout
explicitly.

Artifact fault tests need a colliding parent helper to detect loader fallback;
an unrelated runtime JAR cannot exercise that failure. Retain the failing
parent-collision probe and the separate unrelated-parent controls; the latter
do not verify ownership.

Cold Go cache action identifiers can change without changing executable content
identifiers. Here the cold compiler differs in 59 identifier bytes, while 3315
root class payloads match across 18 programs. Do not require or claim a
byte-identical cold executable, and do not extrapolate root class comparisons
to reproducible runtime-generated compilation.
