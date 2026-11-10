# Pipes, implicit receivers, and checked doubling

Date: 2026-10-25
Status: partial v12 implementation; full conformance and native Go gate open.

## Retained implementation

`|>` and `|>>` lower through ordinary typed calls and partial application.
The subject evaluates once into a typed local before the RHS callee and explicit
arguments. Tests cover named/generic/qualified/renamed functions, stored
callbacks, callable expressions, partial results and defining-package scope.
Result contexts do not constrain subject evaluation. Rejected candidates cannot
commit pipe or partial plans that constrain later signatures.

Pipe placeholders use concrete subject types and internal parameter names
distinct from source identifiers. Capture analysis retains outer bindings.
Tests cover chains, fields, indices, numeric casts, strings, floats, remaining
parameter contexts, nested operand stacks and loops. A pipe owns its placeholders;
they cannot turn an enclosing call into a placeholder lambda. General
placeholder/context combinations remain incomplete.

`#member` resolves to each function's first named parameter before capture
analysis. Reads, calls, bound values, direct and compound writes share ordinary
member lowering. Explicit lambdas reset that context; a zero-parameter lambda
cannot borrow an enclosing `self`. Method shorthand expands before lexical
resolution. The canonical AST schema is unchanged.

The Go checker routes implicit member assignment through member-location checks.
It checks function/lambda bodies statement by statement so nested placeholders
do not hide inference facts or later diagnostics, and respects pipe boundaries.
Its general implicit receiver type inference remains incomplete.

Newly reachable nested powers exposed an inherited operand-stack bug. Power
branches and exact-multiply success edges now preserve their incoming prefix;
exception handlers retain the JVM exception stack. Tests exercise nesting,
arguments, arrays, fields, negative exponents and overflow rescue. The panic,
source overrides and exact compiler reproductions remain preserved.

Checked multiplication by a literal two now duplicates the evaluated operand
and uses existing checked addition. This general primitive rule applies through
64 bits after promotion; wide integers retain existing lowering. The other
operand runs once, with width/signedness/overflow preserved. Tests compare every
i8/u8 value with ordinary multiplication, plus mixed widths, signed/unsigned
64-bit boundaries and side effects.

## Verification

The corpus passes **163/312**: 128 compile errors, four mismatches, ten unverified
diagnostics and seven unverified setup cases remain. All preceding 310 fixture
inputs and 157 passes are preserved. Two new fixtures pass both Go modes with
zero checker diagnostics. Four preceding failures now pass: lexical/comments,
operator precedence, shorthand/placeholders and bytecode placeholders.
No compiler panic remains in this run. All 227 numbered spec headings still
require a normative audit.

The final JVM short suite passes in 28.366s; vet passes. Full Go suites pass in
139.423s and 138.821s, the latter with `-args -exec-mode=bytecode`. The broad Go
short sweep passes every package except the inherited admission assertion
(23 capabilities versus 21 expected); compiler and semantic runtime pass in
364.615s and 335.403s. That sweep predates the final localized power/doubling
changes, covered by the fresh JVM suite. The repository wrapper validates 312
seeded entries, then fails its inherited evidence-ledger assertion.

## Warmed measurements

The primary run starts after tests, conformance and builds finish. Twenty-one
preceding kernels compare native Go, the frozen partial-callable compiler and
current. New `pipe_calls` uses Go/current; the predecessor cannot compile it.
Five alternating cohorts use ten warmups and ten timed samples. All **3,250
warmup and 3,250 timed checksums** match. Compilation, launch, first definition
and warmup are excluded. Virtual-thread allocation counters remain unavailable.

Native pipe closures sit directly in the measurement loop; Go optimization
logs confirm they inline. The independent checksum sums `2*n+6`. Before doubling
the JVM takes 1.07193x Go time. An isolated doubling control passes semantics
and reaches about 1.007x. The promoted full run reaches **0.97717x**. Generated
typed adapters and JIT decisions are retained for both stages. Interface
composition also improves 17.4% against the preceding JVM compiler.

**13/22** meet 1.02. Nine miss: array 1.58535, text_array 1.15447, wide_array
1.57175, float_arithmetic 1.38465, wide_text_array 1.32262, spawn_handoff
10.01007, ufcs_pattern 1.45686, function_overloads 1.70869, union_payload
1.03499. Union payload improves against the JVM baseline but misses native Go
in this run; its earlier passing result cannot replace this miss. All preceding
JVM A/B rows remain within 1.02. These kernels do not establish application parity.

## Remaining conflicts and next work

The written pipe-prepending rule conflicts with unchecked Go dropping the
subject for an already bound method. Clarification was requested. The Go
checker rejects the demonstrated extra-argument case while unchecked execution
returns 12; the JVM rejects it through ordinary prepending. The Go
`box |> #method` fixture remains unlowered on the JVM. Diagnostic controls also
retain a Go cast-placeholder runtime failure and rejection of an annotated
partial-placeholder return accepted by the JVM. These are not extra corpus passes.

General generators/iterators and callback suspension remain a major stdlib
barrier. Complete interface/where/coherence, runtime-selected callable groups,
dynamic values/namespaces beyond the i64 ABI, Awaitable, kernel/IO/host and
tooling coverage. Preserve pinned stdlib failures and unresolved keyword and
field-collision policies. Investigate remaining array, checked numeric,
dispatch and handoff costs without removing required checks.

Compiler: `/var/tmp/ablegraal-v12-pipes-final3`.
SHA-256: `92a04822a29c7d5657de4ae66723ccec4cf81d32c8107133277b7c256c241221`.
Snapshot: `/var/tmp/able-graal-pipes-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-pipes-`.
Earlier checkpoints remain immutable. Intermediate sources/compilers reproduce
exactly through retained Go overlays; no timing data is relabeled.
