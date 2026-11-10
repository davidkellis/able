# Late captured generic source slots

Date: 2026-11-09
Status: original source-backed native slot increment; full project acceptance open.

Late generic interface methods on original source-backed struct producers now
specialize the captured override/default body in its retained source scope.
Private helpers, live native/namespace cells and receiver aliases survive;
hot calls use typed method handles. No consumer implementation selection or
per-call reflection/argument arrays are introduced.

Fresh validation: 90 JVM roots pass without skips (maximum 13.66s).
The new shared fixture passes both official Go harnesses in both execution modes.
JVM corpus: 538/557 pass; the preceding 556 sources/oracles/outcomes are unchanged.
Nine raw compile failures and ten default unverified diagnostics remain explicit;
all ten strict diagnostic oracles pass separately. Twelve actual-checkout roots,
scoped vet and an identical selected compiler rebuild pass. No Go runtime/checker
implementation changed; their broader preceding results retain their original scope.

The new native Go comparison qualifies at 0.276978x:
506.439 ns versus 1828.441 ns per 1000-step call.
All five cohort ratios, the upper descriptive interval and JIT checks pass 1.02.
Each JVM receives 320000 excluded warmups; Go receives 100. All 40000 timed and
1600500 warmup payload rows are checksummed. All five timed windows have active
regular-entry level-4 JVMCI guest code and no compilation/deoptimization events.
A further 320000-call warm check and 18 varied inputs pass on that exact JAR.
The baseline is standalone handwritten Go, built normally, with equivalent scalar
state, an interface and the same loop. Go may inline and devirtualize normally.

Full v12 and application-wide <=1.02x remain unmet. The previous cleanup 0.120096x
and pipe 1.683318x results retain their earlier compiler scopes; no timing transfers.
Tasks retain virtual threads, including caller-side spawn preparation and cold
compiler cancellation/retry coverage. Every heavy job remains serial under the
original 3 GiB cap, 2 GiB high, zero swap, 128 pids and 8 GiB host reserve.
Observed peak: 1.222 GiB; no OOM observed.

Next: merged declaration-generation compiler contexts, consumer constraint and
dependent dictionaries, nominal slot conversions and remaining application costs.
General void-union coercion, inferred/top-level propagation and nil/void Error
implementations remain explicit questions. Frozen workspaces and archives remain
read-only; the canonical external stdlib is unchanged.

Workspace: `/var/tmp/able-graal-captured-slots-3wj2tpwn`.
Selected compiler: `b308cad23f4032824d4629d8a11a1935559a36f75e40f606e2974a01062b2a3c`.
Source inventory: `source2.json` (6134 files), verified in the actual checkout.
The timing belongs to the selected frozen artifact; actual compiler debug/build
paths produce a different binary digest and receive their own semantic checks.
Machine-readable record: `../docs/graal-late-captured-generics-2026-11-09.json`.

## Implementation and boundaries

`foreign_generic_slots.go` records a producer-owned receiver type, implementation
identity and generic slot identity. A consumer supplies native signature/type
arguments. The compiler restores the original source and instantiates that exact
slot, using the ordinary generic method lowering. Private bodies come from that
source; calls through a default's self retain its captured dictionary.

`ForeignGenericSlots` reads the defining archive, obtains its original executable
owner and uses the existing bounded `ScopedCalls` cache. It checks exact native
argument/result classes and the original receiver class before linking typed
handles. Existing closed-forwarding proofs remain the first choice. Missing or
incompatible evidence remains an explicit failure; no consumer default fills it.

Retained source packages also record their dynamic-entry flag and recreate the
empty synthetic loader entry omitted from source files. Helper initialization
does not replay module initializers. `ScopedGlobals` links either original native
fields or original typed namespace cells. Cell writes use `DynGlobals.write`,
including its mutable-site invalidation, followed by the ordinary defined marker.
No current value is copied into a helper-owned variable.

Concrete captured struct storage and dynamic global storage use exact class-image
proofs. The specialization owns its growing interface ABI. An early attempt also
borrowed executable generator classes and broke ordinary scoped array calls and
cold cancellation/retry. The independent baseline still passed. The final storage
roots exclude that attempt; all 90 related roots pass, including those controls.
Use an original baseline reproduction before classifying a failure as inherited.

Merged `dyn.def` generations also need declaration origins, stable prefixes,
retained callable capabilities and live-storage context. A source-only snapshot
does not prove those. Such generations advertise no new late source capability.
Existing captured views still work after publication; a fresh late specialization
requiring the missing generation context is explicitly rejected and regression
covered. This is an open implementation gap, not a new language restriction.

The new path currently admits struct receivers and proof-free native arguments,
type arguments and results. General consumer dictionaries, dependent obligations,
nominal arguments/results, exact generic Self results and nested bridge ownership
remain work. Existing supported native slots and closed forwarding defaults retain
their paths. No AST, language-spec semantics, checker or canonical stdlib change
is part of this increment.

## Validation scope and process

The new fixture `13_57_late_captured_generic_bodies` checks private overrides,
declaration-owned default helpers, live namespace/native state and receiver aliases.
Focused JVM cases additionally check all scalar/reference cells, JIT invalidation,
integer widths, nil/void/false, returned/raised failures, publication and rejection
of missing compiler context. All roots use a fresh process and a 59-second limit;
fixture compiler/execution children retain their 50-second deadlines.

The selected backend compiler is unchanged across the final benchmark-adapter
source-root and independent-checksum corrections. `source1.json` plus the phase1
adapter retains the source inventory for the 90-root/Go-fixture phase;
`source.json` is used by corpus, timing and the actual semantic checks. Final
`source2.json` adds only the coverage-index row for the already-tested fixture.
The compiler and qualified artifacts are unchanged. Earlier failed
trials and smoke logs are retained as diagnostics and are not qualifications.

The original top-level wrapper still stops on the three inherited admission/budget
labels recorded in `wrapper.json`. It does not replace the fresh JVM, Go fixture
and strict-diagnostic evidence. New work must use a fresh workspace after sealing;
keep all old parent seals and the unsigned host-array trial untouched.
