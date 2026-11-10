# Assignment values across locations

This historical stage precedes the maintainer's post-conversion decision.
[Converted assignments](graalvm-assignment-conversions.md) supplies the current
rule and validation; the original stage and its evidence remain below.

Fields, indexed writes and interface bindings now expose the assigned RHS value
through their native representations. For example, `take((box.value = 7))`
accepts an i32 even when the field can hold `i32 | String`. Previously the JVM
returned the destination union representation and rejected the typed call.
Both Go runtimes already accept these cases. The AST and specification are
unchanged; this follows the maintainer's existing single-value RHS rule.

## Lowering and ordering

Binding inference recognizes concrete RHS values assigned to interface storage.
Field stores preserve the logical value before converting the copy written into
the field. Conversions and RHS evaluation still precede receiver evaluation.
Implicit fields use the enclosing first parameter, as required by §7.6.1.

Index plans retain separate logical and converted RHS slots when their types
differ. Both are staged before evaluating the receiver/key. The setter receives
the converted argument. Success returns the staged logical RHS; failure returns
the setter's original Error. Native arrays and IndexMut share that policy.
No getter runs after a simple write, and no RHS/address is evaluated twice.

Scalar-array plans now refer to the converted storage slot. Their result path
loads the logical RHS slot. The first prototype exposed a frame-padding failure
when a primitive RHS used the former reference slot; the revised plan keeps
those physical types separate. Ordinary equal-type scalar paths retain their
existing slots and emitted operations. All non-primitive values use the existing
nominal/union/interface machinery; there is no named-container special case.

## Validation

Nine isolated sources pass in the prototype and both strict Go references.
They cover field/interface values, implicit fields, scalar and ordinary arrays,
failed writes, protocol setter errors and RHS-first one-time address evaluation.
The expanded target suite passes in 9.771s. The production compiler reproduces
the prototype artifact byte-for-byte:
`96d8720f8101eff6d43ad96f428067baada6c8e3cfadaaf1ae16e74904556789`.
The new shared fixture passes before the broad runs.

Full JVM short passes (544.354s), both full strict Go fixture suites pass
(231.456s/230.771s), scoped vet passes, and all 73 checksum smokes pass with 179
unchanged inputs (146 excluded warmup/730 sample checksums). The first fresh
444-fixture matrix has one compilation timeout in regex_set. Two isolated
repeats pass; the qualified combined report is 411/444. Every preceding 443
source/oracle/status is unchanged after that retry. The original timeout and
both reruns remain retained; existing failures/oracles remain visible.

The maintainer subsequently resolved typed reassignment: required conversions
precede both storage and the successful expression result. Both x and r are i64
in `x: i64 := 0; r := (x = 13_i32)`. The later converted-assignment stage updates
the specification and all three runtimes. Wide-first guards from this historical
stage establish compatibility only; later narrow-first and arithmetic controls
validate actual widths. The original-RHS numeric prototype remains unselected.

The root wrapper retains its historical spec fingerprint failure. No qualified
performance window or full normative conformance is established. Arbitrary
captured writes, callable schemes, first-use generic proofs, nominal conversion,
namespace lifetime/publication and the full 227-heading review remain open.
The warmed <=1.02 native Go target is unmet.

See [shared storage](graalvm-shared-local-storage.md) and the
[Result checkpoint](graalvm-result-value-contexts.md). The source/evidence archive
retains both stages, failed prototypes and the resolved numeric decision.
