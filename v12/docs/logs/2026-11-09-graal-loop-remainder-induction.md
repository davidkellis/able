# 2026-11-09 — Primitive loop remainder induction

Primitive signed-i64 remainder in a proven zero-start, unit-step private Array
fill can now use induction state for a positive constant divisor. Source operand
emissions, checked value operations, counter writes and scheduler backedges remain.
Unsupported shapes retain ordinary lowering. Tasks continue to use virtual threads.

Fresh validation: 164 JVM roots/131 subtests pass without skips; maximum
22.27s per root. The complete corpus preserves all 559 prior sources,
oracles and outcomes: 540 pass, nine compile_error and ten default diagnostic-
unverified cases. All ten exact strict diagnostics pass separately. Ten actual
checkout roots, scoped vet and an identical compiler rebuild pass. The original
wrapper retains three inherited admission/budget failures and stops before Go
suites. No reference Go runtime/checker, AST, parser, shared fixture or canonical
stdlib source changed; their earlier validation retains that unchanged scope.

The complete 65536-byte pipe application measures 157047.798 ns
against 100379.431 ns for standalone handwritten native Go:
1.564542x Go. The preceding compiler measures 172942.322 ns in
the same paired run. Trial/base is 0.908093, a 9.19% lower
mean; paired descriptive interval: [0.874185687969559, 0.9421842259288126].
Every cohort improves. All ten JVM windows are JIT-clean and retain active
regular-entry level-4 JVMCI guest code. The application still misses <=1.02x Go.
Full v12 and application-wide performance completion remain open. Earlier generic
workload qualifications retain their preceding 9d008c compiler/artifact scopes.

Five cohorts use 320000 excluded warmups per JVM and 100 Go warmups, then 4000
measured calls per implementation. All 3200500 warmup and 60000 measured payloads
are checked. Every cohort and normal host activity is retained. The exact timed
trial JAR also passes 80000 warm calls and 18 changed inputs, including negative
and zero counts, period/quantum boundaries and reservation threshold fallbacks.
Bytecode checks prove the timed application reaches induction lowering before
measurement. Native Go uses ordinary optimization, goroutines, os.Pipe and
io.ReadAll; it is not Able compiled through Go. No timing transfers to an untimed
actual-checkout binary or later compiler are claimed.

The earlier chunk-only prototype remains unapplied: all three screen cohorts
regress, with mean trial/base 1.008488. The paired collector initially omitted the base lane from its warmup map. All
five base raw records independently verify 320000 warmups and 4000 measured
checksums. Only that missing metadata entry was restored; original metadata and
all raw measurements are retained. The remainder screen is diagnostic only;
its shorter warmup does not replace final qualification. Separate boundary-clock
phase estimates on the previous compiler can perturb JIT decisions. Allocation
sample weights and inlined polling leaves do not establish exact operation cost.

All heavy work is serial through the original 3 GiB cap, 2 GiB high, zero swap,
128 pids and 8 GiB host reserve. Peak observed: 1.177 GiB; no OOM.
Consumer generic obligations, nominal/callable ownership graphs and application
misses remain. Wider void-union coercion, inferred/top-level propagation and
nil/void Error questions remain explicit. Frozen workspaces, archived stdlib
and canonical external stdlib are untouched.

Design: `../../design/graalvm-loop-remainder-induction.md`.

Removed only this run's four owned rebuildable cache directories: 1.014 GiB allocated file bytes. Source/artifacts/raw timings remain retained. Physical free-space change was not measured.
