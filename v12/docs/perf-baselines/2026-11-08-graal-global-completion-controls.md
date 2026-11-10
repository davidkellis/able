# Global completion correctness and application controls

The shared checker now gives print, future_yield and future_flush the void
completion types required by v12 section 6.12.0. Valid strict Graal code continues
after postfix ! and skips or handlers. The JVM and production Go CLI print
already returned actual void; Go scheduler natives and fixture/pipeline print
callbacks now agree. Raw serial AST/bytecode yield resumption also produces void
instead of leaking the preceding expression value or inserting nil.

All 334 checker roots, 269 selected Go roots and 149 selected JVM roots pass;
no skips and no root exceeds one minute. Both modes pass all 183 shared AST
fixtures under the unchanged warn harness, before and after the fix. All 542
strict shared exec fixtures pass in both modes and both harnesses (2168 passes).
Fresh JVM compatibility is 523/542, preserving every preceding source, oracle
and outcome. Nine raw compile errors and ten default diagnostic cases remain;
ten exact strict diagnostic checks pass. Actual-checkout focused roots and the
new shared fixture pass. Scoped vet and identical compiler rebuilds pass.
The required wrapper still stops on three inherited fingerprint/admission
preflight failures; these are recorded separately from passing scoped suites.

All 1343 pipe/channel application classes match W12 after only literal compiler
path normalization, with five checksum smokes per app. These are unranked
controls. Historical warmed ratios against handwritten standalone native Go
remain workload/compiler scoped: Future 1m 0.936918x qualified, Future 100k
1.011850x unqualified, clean pipe 3.330562x above target. Full normative v12 and
application-wide <=1.02x acceptance remain incomplete. Ordinary JVM tasks remain
virtual threads. No new timing qualification or backend lowering is claimed.

Next: general producer graphs and the remaining normative fixture/diagnostic
audit; helper-function async-context checking; native/free specificity; and
general append/copy, host marshalling, small-row stability and concurrent/IO
performance. Other kernel completions, the separate Able-to-Go generated yield/flush/cancel
helpers and compiler fixture print callbacks need their own audits. Wider void-union coercion,
inferred/top-level propagation and user nil/void Error implementations remain
undecided. Frozen workspaces, archived stdlib and canonical external stdlib are
untouched; authoritative spec bytes remain unchanged.

Design: `v12/design/graalvm-global-completion-contracts.md`.
Validation: `v12/docs/graal-global-completion-contracts-2026-11-08.json`.
Controls: `v12/docs/perf-baselines/2026-11-08-graal-global-completion-controls.md`.
Workspace: `/var/tmp/able-graal-global-completions-d3g5jdxd`; selected source2
(6028 inputs, 6026 mapped actual inputs), compiler2
`9cf32d71a564ae0400110de62bb2b46b99f8dc1c757568d7b4da17165f82de92`.
All heavy jobs use the original serial 3 GiB/zero-swap limits and 8 GiB host
reserve. Peak observed memory is 1.283 GiB; no OOM is observed.
Only owned rebuildable caches/tmp were removed: 1367547904
allocated bytes; immediate filesystem-free change 93777920
bytes. All 49433 preceding sealed evidence files verify unchanged.

No performance sampling was performed in this increment. The denominator is
standalone handwritten Go, never Able compiled by the Able-to-Go backend.
