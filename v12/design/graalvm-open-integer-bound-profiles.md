# Guarded primitive loop-bound profiles

The preceding native loop version extracts an invariant signed integer from a
private open binding. The body retains the original value, and other shapes use
the general checked loop. Timed JIT-clean cohorts still show varying optimized
loop costs. This increment exposes that extracted primitive through an identity
site using the existing guarded CallProfiles bootstrap.

The constant pool helper now accepts a target owner. Existing generated-method
profiles use the same owner, signature and bootstrap arguments as before. The
new target is DynamicIntegerBounds.identity(long), called once before an already
proven native loop. After 32 stable observations, the existing profile machinery
binds the stable argument behind a value guard. A changed value takes its existing
fallback, disables that profile and executes the actual incoming bound. No loop
body, result or user operation is memoized. The original open binding remains
available to body operations and type tests.

Eligibility uses only the existing private invariant primitive proof. Captured,
changed or other unsupported bounds retain their previous lowering. No nominal
type, container, function, benchmark name or source annotation selects this path.
Comparisons, overflow proof, cleanup, transfers and scheduler backedges retain
their existing code. Ordinary tasks remain independent virtual threads.

The new regression warms a loop past both method and bound profiling thresholds,
then changes the producer to two distinct i64 bounds and an i32 bound. Original
overflow/control-flow/type tests and guarded-call effects/redefinition checks
also pass. The selected source is applied after complete staged validation and
checked again in the actual checkout.

## Validation

Source1 has 6018 pinned core inputs, 6016 mapped actual inputs, and a separately
pinned example used by an unchanged Go test. Source0 is a separate preserved
executable baseline. Both selected compiler builds are byte-identical.
58 fresh selected JVM roots pass (62 subtests, no skips; longest
3.94s), covering primitive bounds/arithmetic, existing profiles, producer
defaults/Future ownership, retired callers, handoffs and scheduler fairness.
This selected run does not replace the parent's broader 297-root source scope.
Fresh JVM compatibility preserves all 540 source/oracle/status results: 521
pass, nine compile gaps and ten default diagnostic cases. All ten exact strict
diagnostics pass. Scoped vet and the actual-checkout smokes pass. The required
wrapper retains three inherited fingerprint/admission failures.

All 4053 Go runtime/checker/parser/fixture/stdlib inputs match the parent. Its full
checker suite, 262 selected interpreter roots and all 540 strict shared fixtures
in both modes and both harnesses retain that unchanged source scope; they are
not rerun for this JVM-only increment. The three complete application checksum
controls pass. All 1340 class instances outside the changed guard class match
after only literal compiler-path normalization; no class is added.

All recorded jobs use the original serial bounded runner, 3 GiB/zero swap and
an 8 GiB host reserve. No OOM is observed. Peak, unsampled short scopes, owned
cache cleanup and sealed-parent verification are in the dated JSON record.
Frozen/archived and canonical stdlib implementations remain untouched.

## Performance and remaining work

The exact million-iteration Future/counter workload now qualifies at
0.936918x handwritten native Go. All five cohorts and the descriptive upper
interval meet 1.02x; timed JIT windows are clean. The 100000-iteration mean is
1.011850x but remains unqualified because two cohorts exceed 1.02x. All cohorts,
raw payloads and compilation events are retained. Paired predecessor mean
improvements are variable; their intervals include 1.0 and are not universal
speedup claims. No application timing qualification is inherited from class
or checksum controls.

Continue the small-row instability, general rendezvous/IO costs and producer
signature/owner/dependency graphs. Native/free method specificity, annotation-path
Future diagnostics, Go alias/qualified-call differences and canonical test-root
discovery remain open. Wider void-union coercion, inferred/top-level propagation
and nil/void Error implementations remain explicit questions. Full normative v12
and application-wide native-Go acceptance remain incomplete.
