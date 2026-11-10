# Nominal fallback formatting and finite formatter graphs

V12 section 6.12.0 requires nominal fallback text with named fields sorted
alphabetically and recursively rendered values. The baseline rejects plain,
positional and recursive structs. Prior inline Array rendering also rejects
finite static nesting beyond 64. Unchanged Go CLI controls reproduce declaration
order for named structs stored in positional slots and a type placeholder for
a singleton. These are reproduced implementation gaps; the spec is unchanged.

The JVM emits private static String-returning helpers for Array and nominal
fallback graphs. Reserve a helper before emitting child formatting, so recursive
types use calls instead of expanding forever at compile time. Helpers belong to
one source callable and retain its defining scope, substitutions, interface
context and per-value dictionary evidence. The cache uses semantic carrier and
captured-dictionary keys. Ordinary selected to_string and Error.message behavior
runs before nominal fallback. No named non-primitive type receives special rules.

Named fields are read in alphabetic order, after preceding formatting effects.
Positional fields retain declaration order without field labels. Values are
not snapshotted or reconstructed. Array helpers retain the previously validated
initial backing-buffer/length view and ordered slot loads, including Display
writes and buffer growth. Helper entry and Array backedges poll the scheduler.
Raised Display failures leave through rescue before an outer line is printed.
False/nil/void, function/Future handles, widths and union payloads retain their
existing representations. Compiler state resets do not retain formatter graphs.
Runtime-compiled producer code uses the same helpers; runtime-only FieldValue
formatting and broader open producer/interface rendering remain separate work.
This does not define cycle truncation for cyclic object values.

The Go shared renderer sorts named positional storage while preserving true
positional field order, and renders singleton values using their ordinary empty
nominal fallback. The production CLI and fixture callback use that representation.
The new shared seven-line fixture covers sorted, recursive, optional, Array,
generic, positional and singleton cases. Broader Go Display/error and open
formatting surfaces are not claimed complete by this correction.

The source-loop performance audit rejects reusing the existing native bulk
push_all helper unchanged. Appending ten elements into an empty Array via the
canonical source method leaves capacity 16 in all three runtimes. The native
helper emitter instead chooses max(4, 2*oldCapacity, total), which implies 10.
Capacity is observable. Any general copy-loop lowering must prove selected
callables/effects and preserve growth boundaries, aliases/self-append, numeric
and error prefixes, cancellation and concurrent progress. Earlier profiling
already establishes inlined push calls; another inlining switch is insufficient.
No copy, host borrowing or scheduler optimization is applied here.

Validation, source snapshots, inherited failures, class controls, resource
limits and remaining work are recorded in the structured dated record.
Handwritten native Go remains the performance denominator. The latest clean
pipe baseline remains 3.241999x in its original scope, above 1.02. No timings
are refreshed by unchanged-class checksum controls. JVM tasks remain virtual
threads. Full normative v12 and application-wide performance are incomplete.

Next: runtime-only/open producer/interface formatting and remaining native/free
selection and oracle/phase work. Prove general append/copy-loop effects before
optimizing. Wider void-union coercion, inferred/top-level propagation and user
nil/void Error implementations remain unresolved by this work.

## Validation and continuation

General nominal fallback now prints named fields alphabetically and positional
fields in declaration order. Private shared JVM formatters support recursive
struct/Array graphs and finite nesting beyond the old 64-level limit. Display
effects, raised payloads, Future/function handles, private dictionaries and
runtime-compiled formatting retain their tested behavior. The Go renderer,
production CLI and fixture printer align named storage and singleton fallbacks.

Validation: 334 checker roots, 520 selected Go roots and 252 effective selected
JVM roots pass, with no final scope skips. All 183 AST fixtures pass in both
modes under the unchanged warn harness. All 544 strict shared exec fixtures pass
in both Go modes and both harnesses (2176 explicit passes). Fresh JVM
compatibility is 525/544, preserving all 543 prior sources/oracles/outcomes;
nine raw legacy errors and ten diagnostic cases remain, with ten exact strict
diagnostic checks passing. Vet, identical rebuilds and actual-checkout checks
pass. The required wrapper retains its exact three inherited spec-fingerprint/
admission failures. Broad JVM/checker evidence is source3; final source5 keeps
all JVM backend/prior test bytes and adds a separate two-root regression file.
Final Go, AST/exec fixtures, JVM corpus, strict diagnostics, eight focused JVM
roots, production CLI and application controls are fresh on source5.

No performance optimization is applied. Canonical append of ten elements leaves
capacity 16 in all three runtimes; the existing bulk helper's emitter implies
10, so substitution needs a general effect/growth proof. All 1343 application
class instances remain equal after compiler-path normalization; fifteen checksum
smokes are unranked. The latest clean pipe baseline remains 3.241999x handwritten
native Go in its retained scope, above 1.02. Full normative v12 and application
performance acceptance remain incomplete. JVM tasks remain virtual threads.

Next: runtime-only/open producer/interface formatting, broader Display/Error and
native/free selection, remaining phase/oracle work, and proved source-copy loops.
Preserve growth, aliases, failures and scheduler progress. Wider void-union
coercion, inferred/top-level propagation and nil/void Error implementations are
still open; this correction chooses no broader rules.

Workspace: `/var/tmp/able-graal-nominal-format-astq0sh6`. Selected source5 has 6040 pinned inputs and 6038 verified
actual inputs; compiler5 is `f382a830247ad33cd86cc3ba8186edd628acbadb16ba3693655bc8cc5620e629`.
All heavy jobs use the original serial 3 GiB/zero-swap scope and 8 GiB reserve.
Across 138 bounded reports, peak observed memory is 1.305 GiB with no OOM observed;
6 short scopes lack a final event sample, while their limits are verified.
Owned cache/tmp cleanup removes 1699090432 allocated bytes; the immediate
filesystem-free delta is 16211968 bytes, a separate observation.
All 70619 preceding sealed files verify unchanged. Spec, canonical stdlib,
parser/AST, frozen workspaces and archived stdlib are untouched.

Design: `v12/design/graalvm-nominal-fallback-formatting.md`. Validation: `v12/docs/graal-nominal-formatting-2026-11-08.json`.
Performance audit: `v12/docs/perf-baselines/2026-11-08-graal-copy-loop-audit.md`. Final seal verification is recorded at
`/var/tmp/able-graal-nominal-format-audit-zqu9pytr/verification1.json`.

Preserve failed controls and their corrected snapshots. Independent main
programs need separate source directories. Generated recursive helpers must
handle missing source nodes before inheriting diagnostic locations. Use distinct
versioned stdout paths for controls; never overwrite an earlier draft's output.
Verify input hashes and parent seals before resuming in a fresh workspace, and
redirect all cache/tmp/JDK paths before another build or test.
