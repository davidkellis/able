# GraalVM interfaces, character values, and construction

Date: 2026-10-24
Status: implemented subset; full v12 and native Go performance gates remain open

## Result and reproducibility

This checkpoint adds general interface views for nominal and primitive values,
concrete recursive `Self` substitution, static factories, character values,
generic constructor inference, source-ordered field evaluation, and checked
interface casts. It does not complete the interface specification or kernel.

The final binary is `/var/tmp/ablegraal-v12-interface-values-final4`.
SHA256: `99b9fed4dd23fc02c5b530d3cccaa95fe5e2f784eebdef8e8ddd212e8ef2c301`.
The source snapshot is `/var/tmp/able-graal-interface-values-final-source`.
Evidence uses the `2026-10-24-graal-interface-values-` prefix under
`v12/docs/perf-baselines/`. The source manifest binds the binary, compiler inputs,
canonical stdlib inputs, checks, and measurement artifacts. Previous Future
evidence remains immutable and describes its own earlier binary.

The corpus passes 116/293 cases: 157 compile errors, four output mismatches,
ten unverified diagnostics, and six unverified setup cases remain. There are
eight additional passes versus the immutable 108/290 Future checkpoint, no
preceding-pass regressions, and no compiler panics. Six separate static-import
controls match their expected output, while their corpus setup statuses remain
unverified. Passing the corpus would still require a normative review of all 227 spec headings.
Setup and diagnostic cases remain unverified in the corpus harness. Separate
static import controls do not change those statuses.

## Concrete signatures and existential dispatch

Interface declarations accept a simple self binder such as `for T`. Concrete
implementations resolve `Self` recursively through supported nominal, nullable,
union, callable, array, and future type constructors. Implementation return
annotations may spell the actual concrete type. An omitted annotation uses the
interface signature as context. Static methods can be called through concrete
type names and specialized constrained type parameters.

Methods whose nonreceiver signatures contain nested/additional `Self` remain
available to supported concrete calls and are excluded from erased interface
vtables. An exact top-level `Self` result retains the captured interface view.
Self-dependent base interfaces belong to each implementation dictionary rather
than the global erased interface inheritance graph.

Every user interface upcast uses the shared view translation. A view stores a
native primitive or nominal reference and a fixed set of method slots. Ordinary
structs keep their native fields and identity. Distinct traits can supply the
same method spelling; a captured view selects its own slot. Safe defaults run
with the declaring interface view as `self`, so calls within a default observe
overrides in that same dictionary. These rules do not depend on container names.

Implementation identity includes its definition site. Private implementations
are selectable only in their defining package; public implementations follow
the loaded import graph. Returning an interface value does not require the
consumer to import the interface's source-level name or implementation. Captured
values keep the original choice across storage, calls, alias mutation, copies,
and exact `Self` returns. Conflicting visible choices reject an upcast even if
no method is invoked. Named implementations are excluded from implicit selection;
their explicit call forms still require implementation work.

Concrete generic constraints select dictionaries in the caller, while template
names and bodies resolve in their defining package. Specialization identity
includes the selected dictionaries without changing the underlying nominal type
identity. Generic interface slots also distinguish constraint dictionaries when
their JVM parameter descriptors coincide. Explicit method type arguments are
preserved through primitive method calls, including methods without value
arguments. An interface argument retains its runtime dictionary instead of
being treated as a concrete implementation candidate.

## Characters, construction, and casts

`char` has a distinct language identity and a native long carrier containing one
Unicode scalar. It supports supplementary characters, scalar comparison, literal
patterns, native arrays, captures, futures, and generic/interface boundaries.
String conversion uses the full code point. Arithmetic and integer casts remain
rejected under §6.3.5; kernel code-point conversion remains separate work.

Generic struct literals infer parameters from supplied fields or an expected
nominal type. Normal struct literals stage their fields in source order before
allocation and field stores, as §6.1.7 requires. Prescan reserves these locals,
including literals inside raise expressions and callable receiver expressions,
so branch stack maps remain valid. Staging boxes at the construction boundary;
the warmed interface benchmark and JIT log assess this representation without
claiming allocation-free execution from unavailable counters.

Checked interface casts evaluate the source once. Unsupported concrete values
raise language errors at runtime; supported payloads select the target view.
User-interface typed patterns test the underlying language identity before
unboxing, distinguishing char, signed/unsigned widths, and nominal types even
when their JVM carriers coincide. Error casts can recover supported concrete
Error payloads. Union/result/option carriers follow the same checked path.

## Cross-runtime validation

Three shared fixtures cover characters, captured interface overrides/aliasing,
static factories, constructor inference, and field evaluation order. Both Go
interpreters exercise them. Their fixture print helper now renders char scalars;
production stringification already did so. Their shared typed-pattern matcher
also inspects exact primitive/nominal payloads of interface values while retaining
the dictionary for interface patterns.

The parser must be relinked after generated C changes. The default Go cache
reused an older parser during an initial run, producing Unicode and `.value() or`
failures. Rebuilding parser tests with `GOCACHE=$PWD/.gocache go test -a ./pkg/parser`
and using that cache consistently removed those failures. Do not diagnose these
as language regressions before checking the parser link.

Focused backend tests cover recursive Self, native carriers, static factories,
safe/unsafe dynamic calls, default dispatch, distinct private dictionaries,
generic constraint capture across packages, equal-descriptor generic slots,
explicit method arguments, checked casts, source ordering, and character type
boundaries. The full short suite remains the regression gate.

The root test wrapper still fails its historical performance evidence-ledger
checked-selection equality before reaching Go suites. The log is retained;
historical accepted evidence was not rewritten to make that gate pass.

The broader `go test -short ./...` run also exposes the existing semantic-runtime
admission test's hardcoded feature count (21 versus the live 23). Its native Go
compiler package was interrupted at 362s while a PersistentMap test waited on
generated `go build`; a separate 45-second-limited rerun of that test passes in
4.059s. The broad run is not a pass. Its interpreter package passes in 110.989s.
These results remain separate from the completed focused checks below.

Final checks: backend short suite 24.217s; full Go interpreter package 84.819s;
the same package in bytecode fixture mode 85.673s; parser/driver/moduleenv and vet
pass. These package totals contain many tests; new JVM execution checks use
30-second subprocess timeouts. `git diff --check` passes. The canonical spec hash is unchanged.

## Performance evidence

The new `interface_values` workload is dynamically defined after JVM launch and
uses the same compiler as static source. It constructs a nominal counter,
captures an interface, performs three mutating calls through a helper, and reads
the aliased nominal value. Native Go performs the same operations and can inline
and devirtualize freely. An independent arithmetic checksum validates every run.

Five alternating process cohorts use ten separate warmup runs and ten timed runs
per implementation for each of thirteen kernels. Compilation and process launch
are excluded. JIT controls show tier-four compilation of the dynamic run loop and
inlining of the view constructor, interface slot, and concrete implementation.
Virtual-thread allocation counters return unavailable values, preserved as
`-1`/null; timing and inlining do not prove zero allocation. The existing twelve
rows, including the real blocking handoff, remain in the scorecard.

| Workload | JVM / native Go |
| --- | ---: |
| arithmetic | 1.07716 |
| array | 1.58000 |
| bool_array | 0.88307 |
| text_array | 1.33650 |
| wide_array | 1.41145 |
| wide_bool_array | 0.75021 |
| wide_text_array | 1.38005 |
| text | 0.34027 |
| float_arithmetic | 1.38268 |
| spawn_roundtrip | 0.22262 |
| spawn_yield | 0.73001 |
| spawn_handoff | 9.93797 |
| interface_values | 0.69812 |

Seven rows miss 1.02. The 1,300 warmup checks and 1,300 timed checks all match
their independent checksums. The first interface pilot was 0.65109 across three
cohorts; the final five-cohort result above binds the final compiler. Differences
between repeated small-kernel ratios are measurement variation, not proof of
an optimization in unchanged paths. No representative application gate passes.

## Remaining work and next steps

- `i128`/`u128` remain unsupported. After the interface and char declaration
  barriers were removed, 93 corpus compile failures reach the kernel's first
  i128 use. Add correct wide primitive carriers, numeric operations, casts,
  promotion, boundary tests, and matched native controls; never truncate to long.
- General self-pattern-bound variables, higher-kinded self constructors,
  recursive anchored constraint proofs, Self-dependent method obligations, and
  complete target-subset validation remain incomplete.
- Fully qualified/named implementation calls, generic static interface methods,
  all specificity/coherence cases, and complete import-name visibility checks
  still need work. Generic contextual inference and arbitrary generic bodies
  are not established by the focused cases above.
- Error-derived interfaces, general dynamic nominal identity/value exchange,
  and casts involving types unavailable to closed-world compilation remain open.
- Alias constructor inference, contextual empty/lambda operands, and interleaved
  functional spread evaluation need broader implementation and coverage.
- Canonical kernel externs/stdlib, complete await registration/wakers, diagnostics,
  setup execution, and the four retained output mismatches remain unresolved.
- Numeric-array, floating, and real synchronization performance misses still
  require profiling. Add unlike application workloads before claiming parity.

Preserve the measured binary and snapshot before changing these paths. Do not
replace unsupported diagnostics or retained mismatches with weakened fixtures,
nor infer full conformance or the universal 2% requirement from these kernels.
