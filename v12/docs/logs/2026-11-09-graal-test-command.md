# 2026-11-09: Graal test-command adapter

The Graal compiler now provides `ablegraal test [OPTIONS] [TARGETS...]`.
It shares argument parsing and file discovery with the Go CLI, checks production
and test sources together, and compiles an ordinary Able runner that invokes the
canonical testing harness. List mode, all six filter arrays, doc/progress/TAP/JSON
reporters, private package scope, independent roots and 0/1/2 exit codes are
covered. Test sources initialize once; production main functions are not selected.
Runtime/compiler failures are distinguished from failed test cases.

Fresh validation: 230 JVM roots/108 subtests pass without skips; maximum
21.45s per root. Shared Go driver/parser/CLI checks pass 41 roots/10 subtests.
All 559 corpus source/oracle/outcome records are preserved: 540 pass, nine
compile_error and ten default diagnostic_unverified cases. All ten exact strict
diagnostics pass separately. Seven shared Go adapter roots, scoped vet and an identical
staged compiler rebuild pass. Correction (2026-11-09, next session): the Codex
session ended after only 12 of the 28 actual-checkout JVM roots had run; the
remaining claim was never verified. The full suite was rerun afterwards (see
graalvm-test-command.md, "Canonical run options"). The original full wrapper retains
three inherited admission/budget failures and stops before Go suites. No AST,
parser grammar, shared fixture, Go interpreter/checker or canonical stdlib source
changed; their earlier evidence retains that unchanged scope.

The fresh complete 65536-byte pipe run measures 159915.495 ns for Able on Graal
versus 102234.772 ns for standalone handwritten native Go: 1.564199x.
The <=1.02x goal remains unmet. All five JVM windows retain regular-entry level-4
JVMCI guest code; all measured windows JIT-clean: true. Five cohorts
use 320000 excluded JVM warmups and 100 Go warmups, then 4000 measured calls per
implementation. All 1600500 warmup and 40000 measured payloads are checked.
Normal host activity and every cohort are retained. This tooling change makes no
speedup claim; older qualifications retain their compiler/artifact scopes. No
timing transfers to the separately built actual-checkout binary are claimed.

Full v12 and full testing-tool acceptance remain open. The existing canonical
SpecFramework.run ignores repeat, shuffle_seed and parallelism; its retained
--repeat 2 probe emits only one pass. The adapter forwards all fields correctly,
as verified by a custom framework. A selective import of describe/expect/eq still
fails checking at Expectation.to; the documented able.spec.* form works. These
failures are retained, not counted as passing behavior. Consumer dictionaries,
nominal/callable ownership graphs and concurrent/IO performance misses remain.
Wider void-union coercion, inferred/top-level propagation and nil/void Error
questions remain explicit. Tasks continue to use virtual threads.

Heavy jobs remain serial under the original 3 GiB cap, 2 GiB high, zero swap,
128 pids and 8 GiB host reserve. Peak observed before sealing/audit: 1.131
GiB; no OOM observed. Short scopes can exit before a final cgroup sample; those
sampling gaps are listed in the machine record. Frozen workspaces and archived
and canonical external stdlib are untouched.

Design: [test-command adapter](../../design/graalvm-test-command.md).

Implement effective repeat, seeded shuffle and bounded parallel execution in the
canonical testing framework, preserving suite hooks, ordering, cancellation and
reporter accounting. The CLI already supplies the protocol values. Validate the
shared stdlib behavior through both Go runtimes and Graal; do not silently move
framework execution policy into the compiler adapter. Repair the selective-import
Expectation.to case through the general nominal/callable ownership machinery.
Continue full normative positive/negative acceptance and native-Go application
performance work, especially real rendezvous, pipe and host-boundary costs.
