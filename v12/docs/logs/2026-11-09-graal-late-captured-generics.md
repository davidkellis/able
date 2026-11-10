# 2026-11-09 — Captured generic source slots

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

Design: `../../design/graalvm-late-captured-generic-source.md`.
