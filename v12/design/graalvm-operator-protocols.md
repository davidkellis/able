# Typed operator protocols and Display

Date: 2026-10-25
Status: partial v12 implementation; full conformance and native Go gates remain open.

## Operator selection and emitted calls

Arithmetic and bitwise syntax now selects applicable interface slots through
the shared typed callable machinery. The mappings follow spec 6.3.3 and 14.1.4:
Add, Sub, Mul, Div, Rem, BitAnd, BitOr, BitXor, Shl, Shr, Neg and Not. Protocol
inheritance participates. An inherent/free function with the same spelling or
an unselected named implementation does not enable an operator. Primitive
intrinsics retain their existing lowering. Nominal `//`, `/%` and `^` are not
invented as additional protocols.

Inference uses the selected method's actual result, including generic results
and results differing from the receiver. Typed arguments receive the selected
parameter context. The emitted path uses ordinary typed JVM calls and existing
nominal layouts; no runtime operator-name lookup or container-specific lowering
was added. Arithmetic/bitwise interface operands remain rejected. Safe comparison
views use their captured dictionaries, while static-only Self slots still require
a concrete receiver.

Equality now shares protocol selection with the new operators. Ordering prefers
Ord.cmp and then PartialOrd.partial_cmp. Its result uses the ordinary nominal
Ordering union. Less/Equal/Greater tags are resolved from its layout rather than
assuming variant declaration order. A malformed comparison result is rejected.

The existing binding resolver already lowers compound updates to RHS-first
evaluation followed by single address capture, operator application and writeback.
That path now benefits from ordinary typed operator inference. Tests cover local
replacement, preserved aliases, nested array updates, field receiver/index side
effects, returned assignment values and incompatible operator results. A redundant
compound emitter experiment was removed after confirming this shared path.

## Callable operands, Display and unit

Unannotated lambda operands receive the selected callable parameter. A placeholder
inside such an operator argument belongs to that argument. Contextual placeholder
parameters/results now use the expected function shape instead of defaulting to
i64. Existing nested-placeholder and pipe checks remain green. All partial,
compound and generic callable contexts have not been established by these tests.

Nominal interpolation and direct JVM print conversion use the unified member
call pool for to_string, including Display and inherent definitions. Shared
coverage uses explicit to_string and interpolation because the Go fixture print
stub formats raw nominal values as `[struct_instance]`; that stub is unchanged.
Character print conversion produces the character rather than its numeric code.

Bare return supplies unit when the declared result accepts it, including !void
and ?void. Existing return adaptation packs it into the declared value shape and
runs ensure cleanup. A bare return cannot supply a missing integer payload.

The shared fixture also exposed premature String rejection in the Go reference:
Wrapped String + String failed before its Add implementation could run. The
tree-walker shortcut, shared arithmetic dispatcher and bytecode fast operator
path now let non-intrinsic combinations reach interface dispatch. String+String
remains intrinsic. Both full interpreter suites pass after this correction.

## Correctness evidence

Repeated JVM conformance passes **189/322**, requiring three independent runs
per compiled fixture. All preceding 321 fixture inputs and 186 passes remain.
The existing arithmetic/comparison and Display interpolation fixtures now pass;
10_26_operator_protocols adds shared coverage. Remaining: 111 compile failures,
four output mismatches, ten diagnostics and eight setup cases unverified.
All 227 numbered spec headings still require normative review. The canonical
AST, parser and full v12 spec are unchanged in this tranche.

JVM short checks pass in 36.847s and the disabled-remainder control in 41.677s.
Full Go interpreter commands pass in 98.504s and 79.142s. Explicit strict new
fixture checks pass in both modes; vet passes. The repository wrapper validates
322 seeded coverage entries, then stops at the existing evidence-ledger assertion.
Broad all-package tests were not repeated; their previous admission-count failure
remains recorded. Existing failures were not weakened or reclassified as passes.

Compiler: `/var/tmp/ablegraal-v12-protocols-final`.
SHA-256: `a37d0167cad2cef2ca112c5ab25ae93c0584e6f28ea19401ec1a53e5c49a4902`.
Snapshot: `/var/tmp/able-graal-protocols-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-protocols-`.

## Warmed performance

The scorecard retains all 27 preceding rows and their frozen native Go controls.
The new operator_protocols row dynamically defines nominal Add/Mul/Rem/PartialOrd
implementations, replaces a binding through compound updates, preserves and
mutates the original alias, and consumes an Ordering result. Its independent
checksum is sum(3*i + 10 + (2*i+6)%17), for 0 <= i < n. The shared fixture tests
canonical imports; this standalone dynamic row declares the catalogue contracts
locally, as other isolated kernels do.

The native control permits concrete operator calls to inline directly in its
driver loop. An initial helper exceeded Go's inline budget; the stronger final
control exposes the same call sequence in that loop. Both diagnostic logs are
retained. Native checks cover counts 0, 1, 2, 17, 128 and 1,000,000. Initial
benchmark compilation with a canonical import exposed repository-CWD discovery
of frozen archives; the failed log is retained. Final corpus imports use the
harness's existing source-root isolation.

Five alternating cohorts use fifty warmups and ten samples. All **27,750 warmup
and 5,550 timed checksums** match. All validation completion markers precede the
primary gate; no validation overlaps the timed run. No samples are removed.
The preceding JVM rejects the new operator row, which is recorded as unsupported.
The checked control disables only the existing constant-remainder optimization.

**15/28** rows meet the 1.02 native Go limit. Thirteen miss: array 1.604167,
text_array 1.144900, wide_array 1.576104, float_arithmetic 1.398753,
wide_text_array 1.326839, spawn_handoff 1.189654, ufcs_pattern 1.487664,
union_payload 1.053083, function_overloads 1.721853, generator_linear 1.274473,
union_interfaces 1.467151, named_implementations 1.890760 and
operator_protocols **1.213319**. No old row exceeds 1.02 against the preceding
JVM in this run; 16/27 preceding Program class images are identical.

Nine inlining traces have no Able compilation/inlining events during timed
samples, and no retained first sample exceeds three times its later median.
All four operator calls in the new row inline after warmup. Generated bytecode
still contains checked arithmetic, Euclidean remainder and ordinary nominal
construction; these are profiling targets, not proven cost attribution. No
overflow checks, aliasing rules or error behavior were dropped to improve timing.

## Next work

Finish Index/IndexMut, remaining protocol contexts, inherited required-method
delegation and mixed-carrier/interface-valued composition. Complete dynamic
namespaces/value ABI, general callable groups, kernel/stdlib/concurrency coverage
and normative spec review. Profile residual checked arithmetic and general
nominal allocation before choosing optimizations; inlining alone did not meet
the new row's speed gate. Full v12, representative application parity and the
universal 1.02 performance requirement remain unachieved.
