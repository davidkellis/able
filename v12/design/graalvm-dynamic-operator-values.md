# Dynamic nominal operator values

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

Sections 6.3.3, 6.10 and 14.1.4 require unknown runtime values to use the same
nominal operator contracts as static code. The preceding compiler's open helper
only selects numeric/String leaves. This addition retains those leaves and
adds a native protocol invocation for an unmatched nominal receiver. The AST,
parser, specification, Go interpreters and canonical stdlib are unchanged.

## Producer-owned native operations

A semantic value can carry binary and unary operations in its existing ValueView.
Inventory reads already materialized, visible protocol evidence through the
same selection machinery as Index and Apply. It does not instantiate unrelated
generic implementations or treat a same-named inherent method as an operator.
Named implementations remain unavailable unless their dictionary is selected.
Only a single concrete parameter contract is admitted per operation; runtime
choices between different contracts and erased interface receivers remain open.

The view exposes Add, Sub, Mul, Div, Rem, BitAnd, BitOr, BitXor, Shl, Shr, Neg
and Not. A constant operator name selects a checked native bridge, reused from
the callable transport. It converts arguments, calls the ordinary selected
protocol implementation and semantically packs its declared result. Result is
not presumed to be the receiver type: tests include narrow integers, f32,
String, bool, nominal values, callable values and returned Error outcomes.
There are no branches for a named user or stdlib container. Primitive and static
nominal operations continue through their existing lowerers.

## Arguments, Futures and errors

Operands evaluate once in source order. The receiver requests its value view;
the RHS is kept raw until the selected operation supplies its expected type.
A declared Future parameter receives the original handle, rather than joining
before the operator has a chance to release that task. The primitive leaf still
requests the RHS value view before numeric arithmetic. Pure unsuffixed integer
literals retain contextual adoption; stored and suffixed values cannot narrow.

Native bridge failures use ordinary KernelFailure conversion. Returned Errors
remain values and raised Errors retain rescue behavior. Indexed updates reuse
this binary path after their getter-Error short circuit and then call their
native setter. There is no additional getter or nominal dispatch interpreter.

The old open-result linker uses a scalar-only Future observer, which rejects a
Future containing a generic nominal value even when the producer can decode it.
Observed result metadata now names a producer-owned packer accepting the native
FutureTask; it uses the same semantic Future value decoder as stored handles.
The original declaration ABI and actual JVM input carrier remain checked by
the existing result encoder. The malformed-return ABI oracle still rejects a
forged declaration. Raw result entries preserve handles. This change does not
complete every typed Future/foreign ABI context.

## Coverage and reference differences

Nine focused programs cover all twelve mapped operations, argument conversion,
literal bounds, result types, inherited evidence, generic fields, callable
results/arguments, blocked Future arguments, indexed mutation, error identity,
recovery and exclusion of named/inherent methods. A tenth exact program checks
a failed Future receiver before RHS effects. Each uses JVM verification; cold
root class payloads are compared separately from dynamic units, which are
compiled by the selected compiler.

Four programs agree across all three runtimes. The 16-line shared fixture uses
one producer namespace with one Add/Neg/Mul declaration and four receiver types.
Combining separate same-named local protocol declarations fails in both Go
runtimes, even after renaming receivers. Both original combined sources and all
raw outputs remain retained; the JVM passes them. The final common fixture does
not claim this reference gap is resolved.

Separate exact results retain Go Future value-view, argument/range checking,
bytecode nominal remainder and runtime diagnostic recovery differences. A
parser failure also remains: a semicolon followed by an anonymous function was
parsed as a trailing call on the preceding binary expression. The callback test
uses an explicit return; the original failing source and diagnostic compiler
are retained. No grammar or AST mapping was changed to bypass that issue.

Seven compiled mutations disable inventory, binary/unary fallback, protocol
selection, literal context, raw RHS transport or Future-encoder publication.
Each must fail its intended probe. A separate observation-removal mutation did
not change its probe and is excluded from accepted controls. An initial extra
Go probe ran with the wrong source environment and is rejected; its corrected
canonical-environment rerun is retained. Source the task env before every Go
probe, including scripts that create and then execute programs.

## Performance and remaining work

The new workload replaces a nominal producer before warmup. A separate dynamic
consumer stores its receiver and repeatedly adds its loop index through Add.
The native Go reference uses an ordinary inlinable factory, pointer to a struct
and concrete method, with the same count guard and reduction. No artificial
reflection, dispatch, boxing or noinline directive is added to Go. Its independent
checksum is n*(n-1)//2+7*n; eight boundary counts include zero and one million.

The indexed-update control is remeasured on this compiler. Other workloads keep
their preceding compiler scopes; the 95 short checksum runs are unranked. A fast
nominal reduction does not establish the numeric mutation loop's 1.02 gate.
Keep required overflow and mutation ordering checks intact.

Runtime-dependent overloads, unmaterialized generic proofs, comparisons, unknown
member calls, generic exports, retired nominal generations, relative namespaces,
general simple writes and fully dynamic typing remain open. The simple-write
conversion-order question in 14.1.1 is still pending; it is not changed here.
All 227 normative heading reviews remain unverified, and full conformance and
universal warmed speed are not established.

## Handoff

[2026-11-01 evidence](../docs/perf-baselines/2026-11-01-graal-dynamic-operator-values.md)
binds the source revision, full suites, corpus, exact programs, controls and two
quiet timing windows. The evidence root is
/var/tmp/able-graal-dynamic-operator-values1; the immutable parent is the
preceding dynamic-index-updates manifest. Retain every prior source and timing
layer, including failed/debug/unranked attempts. Cold root class equality is not
proof of cold dynamic-compilation reproducibility. Continue with runtime
operator overloads/comparisons or unknown member invocation, and preserve the
checked numeric loop performance gap in either case.
