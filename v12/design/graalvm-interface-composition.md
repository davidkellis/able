# GraalVM generic interface composition

Date: 2026-10-24
Status: tested subset; full v12 and the native Go performance gate remain open

## Result and provenance

The checkpoint passes 122/296 exec fixtures, including the new shared generic
interface-target fixture, without losing any preceding pass or panicking.
There are still 153 compile errors, four output mismatches, ten unverified
expected diagnostics, and seven unverified setup cases. Every numbered spec
heading still needs the integrated normative review.

The compiler is `/var/tmp/ablegraal-v12-interface-composition-final1`, SHA256
`6e1383d0fad77de9cc26b6ebf6c3c2904e5c15b1e07fdea398a86207ddcb243a`.
The source snapshot is `/var/tmp/able-graal-interface-composition-final-source`.
Evidence uses `2026-10-24-graal-interface-composition-` under
`v12/docs/perf-baselines/`. The wide-integer, interface-value, and Future
checkpoints retain their original compiler hashes and source snapshots.

## Implementation

Free implementation parameters are inferred from the implementation header and
where-clause subjects using the existing free-type traversal. Method-level
parameters remain separate. Existing nominal blanket lowering accepts these
inferred parameters, with the same representation and layout rules as explicit
parameters. The AST's structure and field semantics are unchanged.

An implementation such as `impl View T for Read T` is recorded in its defining
package. When a concrete `Read T` view is used, ordinary type-pattern binding
matches the target and resolves the provided interface arguments. The compiler
checks inline/where constraints before publishing any method evidence. It
retains declaration-site types, private functions, implementation identity, and
visibility. Applicable dictionaries are retried to a fixed point; an active
recursive obligation supplies no evidence for itself. Unsupported targets and
failed constraints do not become successful implementations.

The composed JVM view stores its incoming interface view as a typed reference.
Calls to implementation bodies receive that incoming view. Calls to provided
interface defaults receive the new captured view, so calls through `self` see
the chosen overrides. Generic slots retain their enclosing implementation
substitution and declaration scope, including when another receiver demanded
the same method specialization earlier. Newly discovered receivers materialize
those existing generic slots before class emission.

The interface marker distinguishes two operations. `$carrier` returns the
immediate stored receiver for exact `Self` returns. `$payload` and
`$typeIdentity` follow composed views to their original nominal or primitive
payload for matching. This preserves mutable nominal aliasing while keeping
an exact `Self` result in its originating dictionary. The wrapper uses the
shared nominal/interface pipeline; no standard interface or container name is
recognized by the implementation.

The general mechanism gets past the canonical stdlib's `impl Iterable T for
Iterator T`. Sixty-three former `type T` failures now reach the next unsupported
surface, methods on kernel-backed types such as the stdlib's Array alias.
This is progress through the import graph, not 63 newly passing programs.

## Reference corrections

The shared fixture exposed an omission in Go's captured method-table builder:
generic interface targets are registered outside the nominal implementation
bucket. Both registries are now considered, with target matching, constraints,
private visibility, and named-implementation exclusion. An inapplicable
conditional implementation is omitted rather than preventing construction of
the original valid interface view.

Dynamic interface defaults now receive the captured view. Explicit methods on
an interface target receive that view too; explicit nominal methods still
receive their nominal receiver. `FunctionValue.InterfaceDefault` records the
actual default origin rather than guessing from method priority (explicit
implementation methods also have negative priority). Both default builders
set it. Exact `Self` detection for a composed slot inspects its captured
callable instead of selecting an implementation again in consumer scope.

The Go reference still exposes other limits in exploratory controls: an
unannotated generic function result can retain its nominal runtime value
instead of materializing its declared interface, and typed nominal patterns
can bind a view rather than its payload. Those controls were not turned into
passing shared fixtures by changing their expected behavior. The backend
keeps its stricter value-boundary and payload tests; full reference alignment
for these cases remains open.

## Validation

Backend tests exercise inferred nominal implementations, two distinct generic
interface instantiations, default calls, exact `Self`, generic default/override
slots, nominal payload matching, declaration-private functions, distinct private
implementation dictionaries across packages, visibility rejection, missing
argument constraints, and rejection of an unanchored constraint cycle.

The shared `10_21_interface_target_composition` fixture exercises captured
composed methods, defaults, exact `Self`, primitive/text instantiations, and an
unrelated inapplicable conditional implementation in both Go modes.

Final backend short suite passes in 29.155s.
The final full Go interpreter package passes in 91.203s.
The final full Go bytecode fixture-mode package passes in 90.289s.
Vet, runtime/parser/driver/moduleenv, and focused shared-fixture checks pass.

The repository wrapper passes exec coverage with 296 seeded fixtures, then
retains the historical evidence-ledger checked-selection equality failure.
Historical accepted evidence is unchanged. Earlier unrelated admission-count
and generated-Go build limitations remain in the interface-value checkpoint.
Every changed handwritten file remains below 1,000 lines. The normative spec
hash remains unchanged.

## Warmed performance

The added `interface_composition` workload is compiled from source at runtime.
It composes two generic interface views, calls through an exact `Self` result,
and mutates the shared nominal payload before reading through both views. Its
Go control uses ordinary typed interfaces, an adapter, and a shared pointer,
with normal compiler inlining. An independent formula checks the result.

Five alternating process cohorts retain ten warmups and ten measured runs
per implementation on all sixteen rows. Every one of the 1,600 checksums in
each phase matches. Process launch, source compilation, and initial warmup
are excluded from measured method time.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 0.99050 |
| array | 1.58180 |
| bool_array | 0.80482 |
| text_array | 1.16767 |
| wide_array | 1.57305 |
| wide_bool_array | 0.68019 |
| wide_text_array | 1.30987 |
| text | 0.33031 |
| float_arithmetic | 1.37332 |
| spawn_roundtrip | 0.20946 |
| spawn_yield | 0.70978 |
| spawn_handoff | 9.72271 |
| interface_values | 0.72339 |
| wide_integer | 0.16102 |
| wide_integer_division | 0.87664 |
| interface_composition | 0.03464 |

Ten rows meet 1.02 and six miss. The new composition row is 0.03464 of its
idiomatic Go control; the real blocking-handoff row remains 9.72271. Kernel
ratios vary across independent runs. JIT traces retain tier-four compilation
and inlining; the native control retains normal compiler inlining and escape
analysis, with no artificial noinline annotations.

These kernels are boundary evidence. They do not establish representative
application parity, fastest-possible Go controls, or full v12 support. Missing
virtual-thread allocation counters remain unavailable, not zero.

## Remaining work and lessons

- Lower methods and implementations on language/kernel type constructors
  through shared representation rules. The stdlib Array extensions are a
  syntax/kernel boundary; do not create arbitrary named-container fast paths.
- Complete general blanket targets, arbitrary nested/repeated generic target
  patterns, imported aliases, higher-kinded Self, constraint dictionaries and
  coherence/specificity across every implementation form. The existing
  nominal blanket path remains narrower than the interface-target path.
- Complete named/qualified dispatch, Error-derived dictionaries, all kernel
  externs, full Index/IndexMut results, Awaitable/wakers, dynamic non-i64 ABI,
  host/stdlib/tooling, diagnostics/setup, and normative spec coverage.
- An incoming interface's additional explicit-implementation slots still need
  a complete cross-package visibility/coherence audit. The private-dictionary
  tests prove transport of a returned provided-interface view, not every
  implicit additional-method lookup through an arbitrary incoming view.
- Address the retained array/float and real blocking-handoff misses, then
  measure representative applications. No full performance gate passes.
- Keep generic slot demand separate from concrete receiver discovery. A slot
  can be specialized before a later receiver acquires its dictionary; do not
  reinterpret its raw generic signature as a nongeneric implementation.
- Verify conditional nonmatches as well as positive examples. A failed bound
  must not reject the original interface or become circular proof evidence.
