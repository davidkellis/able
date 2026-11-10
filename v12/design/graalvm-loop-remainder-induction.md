# Primitive loop remainder induction

Date: 2026-11-09. Status: applied increment; full acceptance remains open.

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

## Eligibility and proof

This extends the existing private Array/kernel proof. It does not select named
nominal containers, benchmarks, expected checksums or source annotations. A closed
prefix contains initialized native scalar declarations and fresh empty arrays.
No earlier calls, captures, aliases or dynamic scope can publish the Array. The
top-level loop consists of a selected native kernel push and unit counter update.
The signed-i64 counter starts at zero; its local bound is invariant. Reservation
proves a positive count within the backing-byte limit. Later captures/aliases
occur after normal publication. Active handlers and unproven shapes use fallback.

Only native signed-i64 `counter % D` expressions with positive literal D representable in i64
qualify. Powers of two retain their existing mask lowering. Node and expression
limits bound code growth. Parameter divisors and different starts, strides,
carriers, source push implementations or oversized counts keep original code.

For C(0)=0 and C(k+1)=C(k)+1, maintain R(0)=0 and increment R, resetting exactly
at D. Induction gives R(k)=C(k) mod D. Because 0<=R<D, R+1<=D<=MaxI64: the hidden
increment cannot overflow. The source count guard bounds the original counter.
The lowerer still emits both operands, including explicit-literal fit checks.
Other value arithmetic/casts and their errors retain their order. Original source
counter writes and every original scheduler backedge remain. No result, Array,
function or task is memoized. A guarded original loop remains beside this path.

Independent tests check every element and scheduler charge over period, quantum
and reservation boundaries, multiple moduli and a later arithmetic failure.
Other controls cover bool elements, negative starts/divisors, altered strides,
parameter divisors, large constants, invalid suffix widths, aliases, source push
selection, rescue prefixes, one-carrier peer progress, primitive append failure
prefixes and argument-profile ownership. Exact timed-JAR reach and warmed
changed-input controls are separate from compileSource-only tests.

## Next work

The pipe remains above native Go. Investigate checksum traversal, construction
and host transfer using ordinary nominal/protocol machinery; preserve actual
iterator selection, copy semantics, cancellation and peer progress. Review general
primitive expression-range proofs at casts: a positive remainder has a bounded
range, but cast elimination needs its own failure-prefix and native-code evidence. Continue
consumer constraint/dependent dictionaries and imported callable/nominal owners.
Full normative acceptance needs section-by-section positive and negative evidence
beyond this optimization. Legacy corpus compile errors do not license forbidden
interface overloads or missing host-target bodies.

The first cold build hit its 59-second deadline without OOM; later builds used an
adequate build deadline. Review corrected scratch allocation in the discarded
chunk trial before runtime acceptance. Failed/provisional logs remain separate.
Every individually executed test stays below one minute.

Workspace: `/var/tmp/able-graal-pipe-phases-lwtes7bf`. Compiler: `c21583179c9027aa987538ce170022014c938739cb84cacc9aedc854f3daf520`.
Machine record: `../docs/graal-loop-remainder-induction-2026-11-09.json`.
