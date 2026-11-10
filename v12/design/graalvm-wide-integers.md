# GraalVM wide integers and exceptional expression contexts

Date: 2026-10-24
Status: implemented subset; full v12 and the native Go performance gate remain open

## Result and provenance

The checkpoint passes 121/295 exec fixtures, versus the preceding 116/293.
There are 153 compile errors, four output mismatches, ten unverified diagnostics,
and seven unverified setup cases. No previous pass regresses and no compiler
panics. New passes cover the two wide-value fixtures, typed DivMod, fixed-integer
alternative arithmetic, and the existing compound-assignment fixture.

The final compiler is `/var/tmp/ablegraal-v12-wide-final4`, SHA256
`3b4b257174eb4cc56ac82d1459e06fa7546110acea9bdf8d11d5f422b95e2c09`.
The source snapshot is `/var/tmp/able-graal-wide-final-source`. Evidence uses
the `2026-10-24-graal-wide-integers-` prefix in `v12/docs/perf-baselines/`.
The source manifest binds compiler inputs, dependencies, canonical stdlib,
checks, JIT traces, and benchmark artifacts. Earlier interface/Future evidence
remains immutable and describes its own compilers.

## Representation and arithmetic

`i128` and `u128` share an immutable JVM carrier with two native long fields.
Signedness and width remain part of the language type identity, specialization,
interface payload identity, union variants, and array types. Narrow primitives
continue to use native JVM primitive carriers. Wide values use the ordinary
reference/capture/nominal machinery at representation boundaries; their native
fields remain visible to Graal's optimizer.

Add/subtract use limb carry/borrow and explicit signed/unsigned overflow checks.
Multiplication uses `Math.unsignedMultiplyHigh` and low products, including exact
minimum-negative and saturation boundaries. Wrapping, saturating, and checked
methods keep the receiver's exact integer type; checked overflow yields nil.
Negation, bit operations, comparisons, shifts, and exponentiation have boundary
checks. Exponentiation and unsigned long division use native limb locals within
their loops, avoiding per-iteration carrier construction.

Euclidean division supports signed/unsigned 128-bit values and the previously
missing unsigned 64-bit operations. Signed adjustment keeps the remainder
nonnegative for either divisor sign. Quotient overflow is checked even when only
the remainder is selected. This also fixes narrow `min % -1` behavior. Division,
shift-count, and negative-exponent failures cross into language Error values;
ordinary checked overflow retains the existing ArithmeticException conversion.

Integer casts preserve/truncate two's-complement bit patterns. Widening extends
the source's signedness. Integer-to-float conversion rounds directly to the
requested 24- or 53-bit mantissa, avoiding cancellation for negative values and
double rounding into f32. Float-to-wide conversion truncates the exact binary
input, checks its range, and rejects infinities/NaNs. BigInteger/BigDecimal are
used for cold formatting and float-to-wide conversion, not the ordinary limb
arithmetic/division paths. Hot float-to-wide workloads still need optimization
and measurement.

Literal contexts, parameters, returns, aliases, generic calls, nominal fields,
arrays, interface views, typed/literal patterns, closures, and Future payloads
retain wide identities. Mutable captures use the common reference-cell lane.
Wide array storage currently contains carrier references; contiguous primitive
wide storage and representative array performance remain unverified.

The language `/%` operator now constructs a correctly typed
`DivMod T` using the shared generic nominal layout and field machinery. Its
kernel-provided template is a language-syntax result boundary, not a container
optimization. Source-defined nominal types continue through the same pipeline.
The legacy i64 identity is retained while the other primitive widths have
distinct instantiations.

## Correctness found at the boundaries

An explicit `arr[index]!` can use the native array lane's unboxed success value
and existing raised IndexError. This enables valid postfix propagation without
introducing a wrapper on the successful path. Complete first-class Index/IndexMut
result handling, custom indexers, and error inspection remain separate work;
this change does not establish the full indexing protocol.

Explicit Error declarations and imports now create exported bindings, including
aliases/re-exports. Ambient availability of the language Error protocol alone
does not export Error from every package. Error implementation recognition uses
the resolved interface identity, so an imported alias can supply message/cause.
Error implementation method JVM names include nominal identity across packages.

The wide fixtures exposed two reference issues. The bytecode primitive pattern
lane now inspects interface payloads, matching the shared pattern matcher.
Negative integer exponents now produce an Error that rescue can catch in both
Go modes while preserving their prior diagnostic wording. The exact concrete
negative-exponent kind is an implementation extension; the spec requires a
runtime error but does not prescribe its name.

The shared numeric fixture compares the large floating conversion as a numeric
value. The Go fixture printer and current JVM printer use different legal
decimal/exponent spellings for that value. The independent rounding oracle
checks the actual IEEE bits. Shared Error catches use the ambient protocol;
backend tests additionally check specific numeric error kinds.

The corpus also exposed incorrect compound-assignment ordering. The resolver
now evaluates/stores the RHS, then evaluates the target address/index and reads
its current value, then applies the operator and writes once (§5.3.1). Pure
untyped integer literals retain the resolving numeric context without address
side effects. The old
prototype unit oracle expected the prior order; it was corrected only after
both Go modes independently produced the new expected output. Existing shared
fixture expectations were preserved.

JVM exception handlers discard the operand stack. Rescue previously lost outer
function arguments or expression operands, causing verifier errors or missing
values. Prescan now reserves prefix storage; entered rescue regions preserve
their already-evaluated operands and restore them in the handler. Primitive
category-one/category-two values and references are restored with their actual
verifier types. Clause results receive the protected expression's expected type.
Exception/interface scratch locals start as typed nulls, so handler updates
remain compatible with loop backedges. Tests cover mixed call arguments, nested
handlers, array elements, loops, and wide/narrow numeric prefixes. Explicit
protected prefixes may box/spill; allocation-free exception contexts are not
claimed.

## Validation

The independent Java oracle uses mathematical BigInteger operations, explicit
128-bit bounds, independent binary-float truncation, and IEEE result-bit checks.
It passes 445,523 checks across boundary cross-products and seeded random values.
The language tests cover all ten integer widths, wide context/boundary transport,
casts, division/power/shifts, standardized failures, and checked intrinsics.

The final backend short suite passes in 23.188s. The full Go interpreter package
passes in 78.522s; bytecode fixture mode passes in 74.177s. Focused shared-fixture
parity, parser/driver/moduleenv, and vet pass. New JVM subprocess checks have
30-second limits. Every new/changed handwritten file remains below 1,000 lines.
The canonical v12 spec hash is unchanged.

The repository wrapper passes exec coverage (295 seeded fixtures) and still
fails its historical evidence-ledger checked-selection equality before Go
suites. That failure is retained; historical accepted evidence was not rewritten.
The earlier broad Go short run's unrelated admission-count failure and slow
generated-Go build remain described in the interface checkpoint.

## Warmed performance

The two new dynamic workloads use native unsigned long-pair arithmetic and
Euclidean quotient/remainder. Their native Go controls use uint64 limbs and
math/bits, with ordinary compiler inlining and no artificial noinline barriers.
Independent formulas validate every measured result. These are matched limb
kernels, not representative application benchmarks or a fastest-possible-Go
claim.

Five alternating process cohorts retain ten separate warmup and ten measured
runs per implementation on each of fifteen workloads: 1,500 verified checks in
each phase. Compilation and process launch are excluded. JIT controls retain
tier-four run-loop compilation and inlining of native wide helpers. Virtual
thread allocation counters remain unavailable and are not reported as zero.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 1.00834 |
| array | 1.47329 |
| bool_array | 0.79562 |
| text_array | 1.15285 |
| wide_array | 1.55925 |
| wide_bool_array | 0.68995 |
| wide_text_array | 1.35966 |
| text | 0.33917 |
| float_arithmetic | 1.40112 |
| spawn_roundtrip | 0.21330 |
| spawn_yield | 0.70977 |
| spawn_handoff | 10.11936 |
| interface_values | 0.60936 |
| wide_integer | 0.16223 |
| wide_integer_division | 0.85440 |

Six rows miss 1.02. Earlier same-session compiler pilots remain separately
identified; their ratios must not replace final rows. Nearby small-kernel ratios
vary across runs, and no application parity or full v12 gate passes.

## Remaining work and lessons

- The canonical kernel no longer stops at i128. Most stdlib imports now stop at
  implicit generic interface implementations, notably `impl Iterable T for
  Iterator T`, and imported declaration contexts. Complete general dictionary
  composition, implicit impl parameters, interface-target blankets, and finite
  anchored constraint proofs; do not bypass named standard interfaces.
- Complete the remaining kernel externs/stdlib, generic static/named/qualified
  interface dispatch, dynamic values and nominal interchange, await/waker and
  host protocols, diagnostics/setup, and all normative spec coverage.
- Complete integer helper/context surfaces, wide ranges, wide array storage,
  imported aliases/composite numeric contexts, and every numeric API required
  by the spec. Current kernels do not prove every wide program is fast.
- Keep profiling the array/float misses and real blocking handoff. Full Index
  result behavior and unlike verified applications remain required.
- The parser currently treats a compact `while i<2` condition as a malformed
  type prefix; the spaced equivalent parses. Record this grammar ambiguity and
  fix it through grammar corpus coverage before changing AST mapping.
- Keep prefix temporaries planned before emission and initialize reference
  locals with their stable verifier types. Add failing nested/loop contexts
  when introducing exception boundaries, not only top-level print examples.
- Run the exec coverage checker immediately after adding manifests; entries
  require `status: seeded`. An initial missing-status failure was fixed before
  the final repository check.

Preserve this binary/snapshot before changing the next barrier. Unsupported
features, setup/diagnostic omissions, and retained mismatches remain failures to
complete the requested full-v12 and universal 2% objective.
