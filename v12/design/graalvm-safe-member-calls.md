# Safe member calls through ordinary call lowering

Section 6.3.4 requires a safe call to evaluate its receiver once, skip member
resolution and arguments only for nil, and otherwise use ordinary member-call
resolution. Its result is nullable; an existing nullable result is flattened,
while a Result still needs the nil alternative. Redundant safe navigation on a
non-nullable receiver is permitted.

The preceding implementation reused ordinary lowering only for callable
fields. Its separate safe-method paths rejected interface and UFCS receivers,
partial calls and void-returning array methods. Void calls and calls under live
operands could also crash the compiler. A nil receiver calling a Result-returning
method could be observed as an Error instead of nil. The retained before-change
probes reproduce these failures.

Generalize the cached derived call to all member calls. Evaluate and store the
receiver before entering the derived call, whose member has Safe=false and a
hygienic receiver binding. Inference, contextual arguments, overload resolution,
generic dictionaries, partial captures, callable fields and invocation now use
their ordinary paths. Keep the existing operand prefix and exclude locals
initialized only on the present branch from its JVM join. Represent void with
Unit before wrapping it. Discarded safe calls must enter the same value lowerer;
the ordinary statement-call shortcut would otherwise bypass the nil check.
Remove the obsolete safe array/scalar/nominal call paths.

Fourteen focused programs run both as static code and as runtime-defined code.
They cover void, mutable arrays, generic method sets and interfaces, UFCS,
partials, Results, live two-slot operands, redundant safe navigation, contextual
lambdas, nullable chaining, overloads, omitted nullable arguments and raised
argument errors. Existing safe callable-field tests remain intact. The new
shared exec fixture passes in both strict Go interpreter modes and on the JVM.
No language decision, grammar, AST mapping, reference production code or stdlib
source changes in this tranche.

All twenty-eight runtime-defined probes also match both Go CLIs. Of twenty-eight
static CLI probes, twenty-two pass. The remaining six are whole-program checker
rejections: a nullable partial callable retains an incorrectly nullable return,
a chained nullable method result is not flattened, and a direct Array literal's
method lookup misses the kernel method. Preserve these exact sources and
diagnostics. The strict shared fixture passes, but that alone does not prove
whole-program checker parity. These gaps do not require a new language decision.

Compiler 78f2c6a48ea101034acbab421dafe16276d7ef0c236721f6dc34df399d6c97ed
matches a frozen-overlay build and an ordinary workspace build. The reference
remains 57e24e26e49bf9cf35bdc4f7eae7acde8aaa0305ae72965c8aaa2a73e985a78b.
Both full strict Go suites, checker/vet and all 1,093 Unicode cases pass.
The fresh full compatibility audit is 390/425, with two executions per runnable
case. Every one of the preceding 424 sources, oracles and statuses is preserved.
There are eleven compile errors, ten unverified diagnostics, three output
mismatches and eleven unverified setup cases. All 227 numbered spec headings
remain unreviewed by the inventory. All 63 fresh checksum smokes pass, retaining
all 143 input hashes and checking 189 excluded warmup and 945 timed checksums
across the preceding/current compiler and native Go. Short smokes do not prove
warmed performance.

The first full JVM run exposes one legacy test that passed a nullable safe-call
Result into a non-nullable Result parameter. Add an explicit nil match in that
test without changing its output oracle. A separate rejection regression fails
on the preceding compiler and passes here. Retain the original test source,
failed suite, first incorrectly configured baseline overlay and its corrected
reproduction. Production compiler bytes are unchanged by the test migration.
The corrected full JVM rerun passes (374.607s package, 375.760s wall). Both
strict Go packages pass (258.850s/258.720s package). Four independently built
compiler artifacts match; the closed build records 6,366 input paths, including
two removed source files. The corrected test snapshot changes only two test
files from the first source closure and produces the identical compiler.

A diagnostic float run checks all 1,000 warmup and 100 sample checksums.
LogCompilation records level-4 JVMCI compilation of generated step methods and
the hot $profileBody$run loops, including argument-profile specializations.
The first analysis incorrectly looked for the cold run wrapper; the corrected
analysis reuses the same raw data. Concurrent validation makes this compilation
evidence only, not a qualified performance result. The initial timing controller
correctly stops at the failed legacy test without measuring. The second
controller passes semantic admission but fails idle admission: unrelated active
Go build/test, service, testutil and jobs processes remain visible throughout
the allowed window. No timing starts. Preserve the process observations and
monitor source; do not weaken admission or transfer earlier timings.

This does not complete general dynamic value/union/arity/nominal interchange,
wrapped callable-field/method collision selection, safe bound-member values,
or the normative spec review. The dated root performance-ledger check still
fails and remains unchanged. Full v12 conformance and the universal warmed
1.02 limit remain open. Evidence:
`../docs/perf-baselines/2026-10-29-graal-safe-member-calls.md` and its companion
source manifest. The exact 6,366-path closed build and raw probe/benchmark/JIT
records remain under `/var/tmp/able-graal-safe-methods-*`.

Next, extend safe access to bound method values and share ordinary receiver
factory context inference before selecting a receiver specialization. Keep the
three reproduced whole-program Go checker failures visible. Wrapped callable
fields colliding with methods still need runtime target selection under the
already specified callable-field priority; general dynamic nominal identity
and interchange remain separate architecture work. A future quiet timing
attempt must use a new output prefix and verify the selected compiler, all
143 inputs and canonical-library manifests again. Do not overwrite failed
admission records or alter unrelated processes to obtain a quiet window.
