# Index protocols and generic interface signature contexts

Date: 2026-10-25 (local session date)
Status: historical checkpoint. The maintainer selected RHS results on
2026-10-28; see `graalvm-ratio-dependent-bounds-and-reductions.md` for the
spec clarification and value-producing protocol lowering. The discussion
below records the earlier unresolved decision and recommendation.

## Declaration and call contexts

Generic interface signatures resolve nominal parameter/result types in the
declaring interface's package. Generic defaults resolve their signature and
constructor names there as well. Explicit method type arguments and constraint
evidence belong to the caller. Entering definition scope must not erase the
initial collection environment or move caller-private evidence selection into
the interface's package.

The early specialization pass can encounter an inferred generic struct literal
before its concrete carrier exists. It now defers that case. The typed member
callable pool materializes a missing generic method specialization once argument
types are available, using the existing specialization queue and dictionary
selection. It does not introduce runtime method-name dispatch.

Existing 10_04 and 10_15 generic nominal-result fixtures now compile and match
their expected output in focused JVM tests. The full conformance runner still
marks them setup_unverified, because it does not verify manifest setup execution.
They are not counted as full corpus passes.

Shared 10_28 covers cross-package declaration types shadowed in the caller,
renamed method type parameters, generic defaults and caller constraint evidence.
Its public Shown implementation passes both checked Go modes. The stronger JVM
test makes that caller implementation private and still passes; the Go reference
rejects that default method constraint. The unsuccessful reference probe is
retained rather than presented as cross-runtime parity.

## Typed indexing

Non-array index reads select an applicable Index dictionary. Their key receives
the declared key type, including lambda/placeholder callable context. The result
is !Value and participates in propagation, truthiness, patterns and error
handling. Receiver and key evaluate once, in that order. Captured interface
views use their dictionary. A free or inherent get method and an unselected
named implementation do not enable indexing.

Statement-only non-array indexed writes select both Index and IndexMut, verify
matching key/value types and require a !void setter. The RHS evaluates first,
then receiver and key, once each. Setter results are discarded only because the
statement's value is unused. Returned setter errors remain ordinary values;
mutation performed by a custom setter is preserved. Indexed assignment as a
value and custom compound indexed writes remain deliberately unsupported while
the conflicting normative result is unresolved.

Both Go references now use captured Index dictionaries before consulting the
underlying receiver. Calls respect bound methods, concrete receiver payloads,
interface-target/default methods and the native method arity convention. A
bytecode cache cannot key only on an underlying Array while ignoring a captured
dictionary: two views of the same storage may select different getters. Real
dictionary views bypass that cache; transparent wrappers retain its existing
fast path and no-materialization behavior.

The AST and grammar are unchanged. Native-array result/error interoperability,
all indexed update contexts and complete contextual protocol coverage remain
open. No container-specific nominal lowering was added.

## Reconciling indexed assignment results

The current full spec is inconsistent: 5.3 says assignment success produces the
RHS; 14.1.1 says indexed assignment directly desugars to a setter returning
!void. These yield observably different values. The normative spec is unchanged
pending the maintainer's decision.

Real execution probes in /var/tmp/able-index-semantics-reconcile establish:

| Able execution path | Successful indexed assignment | Failed setter |
| --- | --- | --- |
| Go tree walker | RHS | returned Error |
| Go bytecode | RHS | returned Error |
| Go semantic bytecode | RHS | returned Error |
| Go AOT compiler | RHS | returned Error |

A custom setter accepts 8 and stores 9; assignment still returns 8. A direct
custom set call returns void. Thus the current behavior is a deliberate
success-value adaptation around set, not a readback of the stored location.
The AOT probe omits direct set calls because the larger probe exposed a separate
generated-code error: passing a direct !void call as an argument emitted a call
with a missing argument. Both source variants and the failed build log remain.
The array's inherent helper returns !nil; its IndexMut adapter converts success
to void. The inherent helper is not the protocol's result contract.

Recommendation, not yet a language decision: retain 14.1.1's !void and explicitly
exclude indexed writes from 5.3's RHS result rule. Apply it uniformly to arrays,
custom indexers and compound indexed updates; leave ordinary binding and field
assignment results alone. The successful result reports that the operation
completed even when the assigned data is false, nil or Error. Under 6.11, void
is truthy and a returned Error is falsy. A setter need not expose or reread the
stored value, which it may transform.

The tradeoff is that indexed assignment no longer supports value chaining:
`x = (items[i] = value)` receives void on success. Code wanting the data should
bind it separately and inspect/propagate the write's status. Statement-only
writes remain ordinary imperative code. The !void result alone neither adds
allocation requirements nor establishes a speed improvement; the compiler can
erase unused success values while preserving required errors.

If accepted, the coordinated change must cover:

- 5.3's result and truthiness wording plus the explicit indexed exception;
  14.1.1's simple and compound result/error contract and examples.
- Tree walker, bytecode, semantic runtime, Go compiler, checker and JVM result
  typing, including raw arrays. No path may silently keep returning the RHS.
- Compound updates returning a getter Error without invoking set, returning the
  setter result after a successful read/update, and evaluating RHS/receiver/key
  only as required by the existing order and once-only rules.
- Fixtures for successful false/nil/Error data, returned setter errors and
  identity, chaining rejection/type diagnostics, void forwarding, propagation,
  arrays/custom indexers and direct protocol calls.
- Canonical stdlib adapters and ordinary assignment-result dependencies, while
  keeping historical workspaces and archived stdlib sources untouched.

For external comparison, Go defines assignment statements rather than a
value-producing assignment expression ([Go specification](https://go.dev/ref/spec#Assignments)).
Rust assignment and compound assignment produce unit
([Rust reference](https://doc.rust-lang.org/reference/expressions/operator-expr.html#assignment-expressions)).
These are precedents for mutation without an assigned-data result, not rules
that settle Able's fallible protocol design.

## Verification and handoff

Repeated JVM corpus: 194/324, with three executions per pass. All preceding
323 inputs and 191 passes are preserved. Remaining: 106 compile failures,
four mismatches, ten diagnostics and ten setup cases unverified. All 227
numbered spec headings still require normative review.

JVM short checks pass in 37.443s and the disabled-remainder control in 34.664s.
Both full Go interpreter commands pass (83.517s and 78.727s); strict new-fixture
checks, captured-dictionary/cache unit checks and vet pass. The repository wrapper
validates 324 seeded entries then stops at its existing evidence-ledger failure.
That failure and earlier broad-package admission failure were not weakened.

Compiler: /var/tmp/ablegraal-v12-protocol-contexts-final.
SHA-256: 78558ed7c287914d5a7a099edd7cae661ea39c8a01ec08fe42e6e4d736ddc38b.
Evidence prefix: v12/docs/perf-baselines/2026-10-25-graal-protocol-contexts-.
The warmed scorecard and immutable source capture accompany this handoff.

## Warmed comparison

The new index_protocols row dynamically defines both protocols and uses a
captured read view, a shared carrier alias, successful mutation, returned setter
failure and read-error fallback. The native control permits every getter/setter
call to inline and its carrier allocation does not escape. JVM and Go checks at
counts 0, 1, 2, 5, 17, 128 and 1,000,000 match the independent checksum
`n*(n-1) + 10*n - 5*((n+4)//5)`. The preceding compiler rejects the exact row.
Both preflights and all validation markers precede primary timing.

All 29 preceding native controls retain their frozen sources. Five alternating
cohorts use fifty warmups and ten samples: all 29,750 warmup and 5,950 timed
checksums match. No build, test suite, conformance run or competing benchmark
overlaps primary timing. The checked control disables only the positive constant
remainder optimization. Eleven separate diagnostic traces have no Able
compilation/inlining events in timed samples; no first sample is over three
times its later median. No samples are filtered.

15/30 meet 1.02 native Go time. The retained misses are:

| Workload | Current / native Go |
| --- | ---: |
| array | 1.597763 |
| text_array | 1.171742 |
| wide_array | 1.565552 |
| float_arithmetic | 1.408519 |
| wide_text_array | 1.340305 |
| spawn_handoff | 1.194713 |
| ufcs_pattern | 1.482668 |
| union_payload | 1.042591 |
| function_overloads | 1.694068 |
| generator_linear | 1.326787 |
| union_interfaces | 1.465902 |
| named_implementations | 1.898260 |
| operator_protocols | 1.209743 |
| inherited_implementations | 1.837055 |
| index_protocols | 1.322134 |

Three preceding-JVM comparisons exceed 1.02: wide_text_array 1.022428,
interface_values 1.031288 and array_method_fold 1.023229. Twenty-two of 29 old
Program images are identical. The first two regressions have identical full
class images; the third disassembly differs only in the order of two initial
local stores. These observations do not remove the measured regressions or
establish their cause. Profile general checked arithmetic, loop and allocation
costs before selecting another performance change.

Source snapshot: /var/tmp/able-graal-protocol-contexts-final-source. Earlier
checkpoints, canonical stdlib and selected package cache remain unchanged.
The acceptance criteria are not met: complete v12 semantics, representative
application coverage and universal native speed remain open.
