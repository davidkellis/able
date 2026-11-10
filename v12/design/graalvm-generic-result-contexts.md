# Generic result contexts

Date: 2026-10-25 (local session date)
Status: partial v12; full conformance and universal native speed remain open.

## Inference and specialization

Spec 7.1.4 allows assignment, argument and explicit/implicit return types to
supply generic call arguments. The JVM compiler now carries the tested result
contexts through the shared call inference and nominal specialization path.

Explicit type arguments resolve in the caller. Concrete arguments constrain the
call before its result context; unresolved contextual expressions are deferred.
The declared return pattern can then supply remaining parameters. Array/nil and
unsuffixed integer literals receive the resulting parameter context, and nested
calls and untyped callbacks are retried with that context. Parameter and return
patterns resolve in the declaration's package; constraint dictionaries still
select at the caller. Final argument binding, constraints, literal fit and return
compatibility remain required. A conflicting explicit/concrete argument cannot
silently become a different nominal application.

The early specialization walk defers context-dependent arguments and reports
unresolved type parameters as a pending inference condition. The typed pass must
resolve or reject them. A no-argument generic factory can therefore obtain its
otherwise unbound parameter from its result position. Specialization keys retain
all concrete type arguments and dictionary identities.

Function scanning and emission carry result context into the final expression,
explicit returns, tested branches, closures and nested calls. A callable value
or partial-call probe uses the result component of its full callable context
while specializing the fully supplied call. It retains the full callable shape
for parameter/overload selection. The result type does not independently choose
an overload declaration.

Conditions and discarded expressions do not inherit a function's return context.
Native array argument/index emission likewise suspends the parent result context;
array keys receive their own kernel context. This preserves wide element returns
without accidentally making an index literal an i128. No container-specific
nominal lowering, parser or AST change was introduced.

This establishes the covered function, callback, branch and callable cases.
Generic interface/inherent method result inference, all subject/receiver/operand
contexts, incomplete partial contexts and complete flow/coherence proofs remain
incomplete or unverified. This checkpoint is not full 7.1.4 coverage.

## Shared and stronger checks

Existing fixture 07_08 now passes explicit and implicit return-context collection
construction. New shared 07_14 covers nested calls, empty factories, branches,
closures, nominal results and typed-byte array values. Both checked Go modes and
the JVM match its output.

The stronger unsuffixed nonempty byte-array variant passes on JVM. Both Go modes
instead construct Parcel<i32> and reject the declared Parcel<u8> return. The
failed logs and exact original fixture sources are archived in
/var/tmp/able-graal-result-context-reference-literal-source. The shared fixture
uses explicit u8 literals for that case. This records a reference limitation
without counting it as parity or changing the language contract.

JVM checks additionally reject out-of-range literals, conflicting explicit or
concrete arguments, and context leaking into discarded/condition expressions.
They cover nested generic calls, contextual array elements, result-only generic
parameters and generic function values supplied by callable return context.

## Verification

Repeated JVM corpus: 197/326, with three executions per pass. All preceding 325
fixture inputs and 195 passes remain unchanged. Remaining: 105 compile failures,
four output mismatches, ten diagnostics and ten setup cases unverified. All 227
numbered spec headings still require normative review. The full spec, canonical
AST/parser, canonical stdlib and selected package cache are unchanged.

JVM short checks pass in 38.778s; the disabled-remainder control in 35.499s.
Both full Go interpreter commands pass in 87.745s and 78.202s, strict new-fixture
checks pass in both modes, and vet passes. The root wrapper validates 326 seeded
entries, then stops at its existing evidence-ledger assertion. No historical
failure or admission check was weakened.

Compiler: /var/tmp/ablegraal-v12-result-context-final.
SHA-256: 36ac7fd616464e20d643788bb5016e5f289266f27240c2fa392299aa29fde202.
Snapshot: /var/tmp/able-graal-result-context-final-source.
Evidence prefix: v12/docs/perf-baselines/2026-10-25-graal-result-context-.

## Warmed comparison

The generic_result_context row dynamically defines a generic nominal factory,
an untyped callback and a concrete return context, then mutates the resulting
carrier through an alias. Its independent checksum is n*(n+1). The native Go
generic factory and callback inline, and its carrier allocation does not escape.
Seven-count JVM/native checks cover 0, 1, 2, 5, 17, 128 and 1,000,000.

The initial preflight expected the preceding compiler to reject the row. It
actually compiles and executes all seven counts correctly. That failed assertion
and its raw diagnostic data remain; it is an incorrect support assumption, not
a compiler failure. The primary comparison includes the preceding compiler on
all 32 rows. The single-warmup preflight timings are not ranked results.

All 31 preceding native controls retain frozen sources, including the module
re-export control. The new row uses the new native generic factory sequence.
Required checks and corrected preflight interpretation precede primary timing.
Five alternating cohorts use fifty warmups and ten samples: all 32,000 warmup
and 6,400 timed checksums match. No competing build, test suite, corpus run or
benchmark overlaps primary timing. Thirteen diagnostic traces have no Able
compilation/inlining events during timed samples; no first sample exceeds three
times its later median. No samples are filtered. The checked control disables
only the existing positive constant-remainder optimization.

15/32 meet 1.02 native Go time. Seventeen miss:

| Workload | Current / native Go |
| --- | ---: |
| array | 1.602966 |
| text_array | 1.141023 |
| wide_array | 1.567907 |
| float_arithmetic | 1.409720 |
| wide_text_array | 1.307644 |
| spawn_handoff | 1.185034 |
| ufcs_pattern | 1.503731 |
| union_payload | 1.048078 |
| function_overloads | 1.724124 |
| generator_linear | 1.266149 |
| union_interfaces | 1.478674 |
| named_implementations | 1.730250 |
| operator_protocols | 1.204199 |
| inherited_implementations | 1.802500 |
| index_protocols | 1.305236 |
| module_reexports | 1.034550 |
| generic_result_context | 1.612088 |

Three preceding-JVM comparisons exceed 1.02: spawn_roundtrip 1.023021,
spawn_yield 1.021046 and generic_result_context 1.027249. All three have identical
static class images in the comparison; 17/31 old Program images are identical.
These observations do not remove measured regressions or establish their cause.
The new row is 1.612088x native Go despite native inlining. JVM allocation data
remains unavailable, so native no-escape evidence is not a zero-allocation JVM
claim. No universal native or representative application parity is established.

## Next work

Complete remaining method/callable/context inference, canonical kernel/stdlib and
dynamic ABI shapes, and the full normative inventory. Resolve indexed assignment
results across the spec, checker and all runtimes before claiming that surface.
Profile the retained loop, checked arithmetic and allocation misses through
general language/kernel and nominal machinery. Full v12 and every representative
workload at 1.02 remain the joint completion requirements.
