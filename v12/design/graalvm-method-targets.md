# General method and implementation targets on GraalVM

Date: 2026-10-25
Status: partial implementation; full v12 and the 1.02 performance gate remain unmet.

## Method targets and aliases

Sections 4.7.4 and 9 require transparent aliases and fully instantiated Self.
Method headers now bind through the same canonical type-pattern machinery for
nominal types, aliases, primitives, and existing kernel representations. This
removes the canonical stdlib's `methods Array T` import barrier without a
named-container lowering rule. Method bodies compile as typed JVM methods in
their declaration package; private helpers and aliases retain that scope.
Type arguments and constraint dictionaries come from the caller. The cache
includes receiver, substitutions, and dictionary identities.

Generic implementation targets use exact type-pattern binding followed by the
existing implementation/signature/visibility machinery for all supported
carriers. Previously that path handled only interface-target composition.
Failed conditional obligations provide no proof and can be retried after new
evidence appears. The template cache uses semantic type identities, including
primitive width and signedness, rather than an empty primitive JVM class name.

Nested generic aliases resolve caller arguments before entering the alias
expansion guard. Pattern inference uses separate alias/header substitutions,
so `Values (Values T)` terminates and does not capture an unrelated `T`.
Imported interface aliases resolve dictionaries by canonical JVM identity.

Public instance methods also export ordinary function bindings, including
selector renames and qualified package calls. Tested static methods resolve
transparent aliases and copied concrete definition values. Definition values
use typed JVM marker classes with canonical declaration identities. This
supports namespace initializers such as `Array := KernelArray`; it does not
complete dynamic type reflection or arbitrary operations on definitions.

## Kernel boundaries

Section 6.12 gives Array an existing syntax/kernel representation boundary.
The compiler recognizes Array/Channel/Mutex carriers at their actual
`able.kernel` declarations, carrying identity through imports and aliases.
User nominal types named Array, Channel, and Grapheme keep ordinary nominal
layouts. Array constructors now resolve the declaration behind their
qualifier, including fully bound aliases, explicit element arguments, and
copied kernel definition values. The existing native kernel methods supply
the intrinsic operations; native kernel source method bodies are skipped.
Array `len` and `capacity` return `i32`; `size` returns `u64`, including safe
calls and scalar-replaced literals. Physical JVM long carriers remain shared.

Host-provided scalar exports now include codepoint conversion/simple fold,
IEEE f32/f64 bit extraction, f64 sqrt, wrapping u64 multiplication, UTF-8
conversion, and exact f64-to-Ratio conversion. Imports, renames, and qualified
calls use the provider identity. An ordinary source function with a reserved
bridge spelling remains an ordinary function; it cannot override a qualified
kernel export. Foreign declarations are recognized as declarations rather
than executed initializers. Foreign bodies for other host targets are ignored;
this does not implement general host interoperability.

The Ratio bridge extracts the exact IEEE significand/exponent, removes common
factors of two, and checks signed i64 numerator and positive i64 denominator
bounds. Construction uses the canonical kernel ABI and its ordinary nominal
Ratio layout. There is no alternate nominal-container lowering path.

Unicode simple fold uses a generated, sorted mapping pinned to Go's Unicode
15.0.0 table, with an ASCII fast path and binary search otherwise. The generator
is `cmd/ablegraal/tools/unicode-fold/main.go`. UnicodeFold and its table share
the runtime parent class loader and participate in runtime-helper cache keys.
UTF-8 encoding copies unsigned bytes into the existing native Array carrier;
decoding rejects malformed input. Codepoint construction rejects surrogates
and values outside the Unicode scalar range.

## Validation and frozen inputs

Compiler: `/var/tmp/ablegraal-v12-method-targets-final2`.
SHA256: `262670f017b1188437745f88aeae9641085b2f3566a9e659eab54bbe5af76c03`.
Snapshot: `/var/tmp/able-graal-method-targets-final-source`.
Evidence prefix: `2026-10-25-graal-method-targets-` under
`v12/docs/perf-baselines/`. The preceding
[composition/cast checkpoint](graalvm-interface-composition-casts.md) remains
immutable.

The full exec corpus passes 132/298 fixtures: eight existing gains and two new
shared fixtures compared with 122/296. Remaining results are 145 compile
errors, four output mismatches, ten unverified diagnostics, and seven
unverified setup cases. There are no preceding-pass regressions or compiler
panics. Seven additional static-import controls match their expected outputs;
they do not establish manifest setup evaluation. The 227 numbered spec-heading
review obligations remain open.

The backend short suite passes in 27.224s and vet passes. The full Go
interpreter package passes in tree-walker mode (89.391s) and bytecode fixture
mode (88.690s). These reference sources did not change during this tranche.
Both new fixtures have focused output checks in both modes, and frontend,
module resolver, driver, and runtime checks pass. No individual new test takes
one minute. The root test wrapper validates all 298 exec entries but fails the
existing historical performance-evidence-ledger selection test before its Go
suites. Historical performance evidence was not changed to bypass that check.

Independent oracles validate all 1,114,112 codepoints against Go simple fold
and 20,414 exact Ratio cases against Java BigDecimal/BigInteger, including
subnormal exponents, signed limits, NaN/Infinity, and seeded raw bit patterns.
Negative tests cover invalid Unicode scalars, malformed UTF-8, private method
exports, constructor identity, and source/qualified kernel name shadowing.

Two prototype test programs had assumed all Array counts were i64. Their
inputs now explicitly cast numeric counts, or pattern-match an optional i32,
while preserving the previous expected outputs. The new shared fixture
independently verifies the specified widths on both Go interpreters.

The actual loader selects `/home/david/.able/pkg/src/able/0.1.0/src` for the
current pinned stdlib, rather than the sibling checkout alone. This snapshot
explicitly captures that cache root, actual `v12/kernel` inputs, embedded
kernel inputs, and the sibling reference inventory. Earlier inventories did
not capture that cached stdlib root completely; retain that limitation on
their imported-source conformance provenance. Their own-source warmed kernels
are unaffected. Do not change lock/pin selection to improve corpus results.

## Warmed performance

Five alternating process cohorts retain ten warmups and ten measured samples
per implementation. All 1,700 warmup and 1,700 timed checksums match. Compilation,
process launch, and warmup are excluded from sample time. Virtual-thread
allocation counters remain unavailable, rather than zero.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 0.99084 |
| array | 1.60820 |
| text | 0.33682 |
| bool_array | 0.80824 |
| text_array | 1.16328 |
| wide_array | 1.56326 |
| float_arithmetic | 1.36679 |
| wide_bool_array | 0.67674 |
| wide_text_array | 1.33971 |
| spawn_roundtrip | 0.21908 |
| spawn_yield | 0.73048 |
| spawn_handoff | 9.96754 |
| interface_values | 0.82133 |
| wide_integer | 0.15951 |
| wide_integer_division | 0.88438 |
| interface_composition | 0.03471 |
| array_method_fold | 0.69660 |

Eleven rows meet 1.02 and six miss. The new dynamically loaded array fold is
0.69660 of its generic native Go control. Native compiler diagnostics show
fold, callback, and caller inlining with nonescaping slice storage. JVM
inlining diagnostics show the generated method target inlined into the run
loop. These bounded kernels do not establish representative application
parity or the universal 2% objective.

## Remaining work and handoff

The implementation is incomplete. General callable-pool resolution and
specificity across free/inherent/interface candidates, static owner inference,
context-only lambda inference, named implementations, all import/coherence
rules, dynamic definition operations, and non-i64 dynamic interchange remain
open. The new method candidate selector rejects multiple applicable targets;
it does not yet implement the full specificity rules.

Current large import barriers include generic union/member declaration graphs
(`ReplacementLiteral String` in able.text.regex), complete nominal String/
Grapheme source integration, and additional await provider exports. Kernel
handle/field access, Array API details beyond the tested subset, general
Index/IndexMut, all Awaitable registration/wakers, host IO/process/tooling,
contextual/flow typing, and custom error payload identity need implementation.
Native UTF-8/Unicode failures are catchable errors, but their full stdlib
StringEncodingError payload contract is not established.

The cached stdlib's Array get/set index declarations use i32 while §6.12.2
describes u64 indices. This tranche does not resolve that source/spec mismatch.
The four existing error/scheduler output mismatches and diagnostics/setup
failures remain visible. Corpus success alone cannot establish full v12.

Continue from the immutable compiler and source snapshot. Use shared nominal
translation rules for StringBuilder, HashMap, other stdlib types, and user
containers; do not add per-container compiler branches. Reserve ABI handling
for documented syntax/kernel boundaries. Test declaration identity and import
aliases before introducing an intrinsic keyed by a familiar short name.
