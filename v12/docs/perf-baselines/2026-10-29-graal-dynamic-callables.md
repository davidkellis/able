# Indexed and optional runtime callables — 2026-10-29

Runtime-defined indexed and optional function/generic/partial/Apply calls now
retain nil/Error until checked use, evaluate the callee and arguments in order,
and preserve saved targets and original argument exceptions. Computed call tails
retain their values. Stored generic closure families use ordinary union payloads.
The shared Go non-callable fallback raises an inspectable Error under section 6.10.

Selected compiler: `2f55830982f9a098aeda57252e27cc8ddf83a4733957af3e31728785fede7d08`.
Corrected shared reference: `9f10923f3f2fe00ad7150a181bb7516647c2c5395ecd366f3d03c40846d1feb5`.
Frozen/reproduced/working-tree compiler builds match. Full JVM short passes
(517.247s), as do both strict full Go packages (276.785s/274.289s), checker/vet,
focused/fixture checks and all 1,093 Unicode cases. A separate ordinary generic
closure union probe passes both checked Go modes and JVM.

Canonical compatibility is **386/421**. All 419 preceding expected outputs and
380 preceding passes are preserved. Two new passing fixtures and four documented
source corrections explain the increase: two regex sources handle nullable
values explicitly; two synchronization fixtures import canonical error identities.
Their original sources are retained, and all original oracles remain unchanged.
The other 415 sources/statuses are unchanged. Eleven compile failures, ten
unverified static diagnostics, three scheduler-order mismatches and eleven
unverified setup cases remain. The independent setup probe matches ten original
outputs and exposes an unsupported interface-valued dynimport in the eleventh;
it does not replace the harness's unverified setup classification.

All 61 representative workloads pass compilation/checksum smokes: 182 excluded
warmup and 910 timed checksums, with all 134 preceding benchmark inputs unchanged.
Those short runs establish no performance ratio. Completed raw reports survived
the server restart and were independently checked before reuse. Lost full-suite
exit results were rerun with a durable collector; interrupted logs remain retained.

The selected compiler's explicitly unranked warmed indexed-callable diagnostic
validates every 10,000 warmup/1,000 timed checksum. Mean JVM/Go time is
0.217627192, with all five cohort ratios between 0.202492142 and 0.229008983.
The preceding indexed-only compiler's separate diagnostic is also retained.
Shared-machine diagnostics do not pass the qualified performance gate. Actual
Graal traces inline all four callable targets and bodies, so cold smoke timing
did not justify a speculative megamorphic-call optimization.

The fresh full 61-workload qualification attempt failed sixty-second continuous
idle admission; **no timing started**. The monitor excludes only stable, untraced,
childless process groups whose every thread is OS-stopped; sleeping/active work
still blocks, every observation is retained, and unrelated processes are untouched.
Historical 56/60 remains attached to its original compiler and bootstrap.

The root wrapper retains its dated performance-ledger source-closure failure.
Full v12, general dynamic/nominal interchange, complete normative coverage and
the universal warmed 1.02 limit remain unmet. See the
[handoff](../../design/graalvm-dynamic-indexed-callables.md).
