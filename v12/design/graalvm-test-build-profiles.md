# Graal test build profiles

Date: 2026-11-09. Status: applied increment; full acceptance remains open.

The Graal compiler now supports `--with-tests` under v12 section 17.1.
Production builds exclude `.test.able` and `.spec.able`; selected tests share
private package scope. Checking and lowering select the same sources. Runtime
source acquisition, dynamic definitions and retained generic helpers inherit
the producing artifact's test profile. Package privacy remains enforced.

Fresh validation: 216 JVM roots/108 subtests pass without skips; maximum
18.22s per root. All 559 corpus source/oracle/outcome records are preserved:
540 pass, nine compile_error and ten default diagnostic_unverified cases.
All ten exact strict diagnostics pass separately. Fourteen actual-checkout
roots, scoped vet and an identical staged compiler rebuild pass. The original
wrapper retains the same three inherited admission/budget failures and stops
before Go suites. No reference runtime/checker, AST, parser, shared fixture or
canonical stdlib source changed; earlier validation retains that unchanged scope.

A fresh complete 65536-byte pipe run measures 158023.379 ns for Able on Graal
against 100462.692 ns for standalone handwritten native Go: 1.572956x.
The <=1.02x goal remains unmet. All five JVM windows retain active regular-entry
level-4 JVMCI guest code; JIT-clean in every measured window: true.
Five cohorts use 320000 excluded JVM warmups and 100 Go warmups, followed by
4000 measured calls per implementation. All 1600500 warmup and 40000 measured
payloads are checked. Normal host activity and every cohort are retained.
This API/tooling increment makes no speedup claim. Previous performance evidence
retains its original compiler/artifact scope; no timing transfers to the
separately built actual-checkout binary are claimed.

Build/test/timing work is serial through the original 3 GiB cap, 2 GiB high,
zero swap, 128 pids and 8 GiB host reserve. Peak observed before sealing/audit:
1.090 GiB; no OOM observed. Tasks continue to use virtual threads.
Full v12 conformance remains open: section 17.2 discovery, harness execution,
filters, reporters and exit codes still need Graal command integration. Consumer
generic obligations, nominal/callable ownership graphs and concurrent/IO speed
misses remain. Wider void-union coercion, inferred/top-level propagation and
nil/void Error questions remain explicit. Frozen workspaces and archived and
canonical external stdlib are untouched.

## Implementation

`ablegraal --with-tests [-typecheck strict] -o program.jar entry.able` selects the
test build profile. A direct test-file entry without the flag is rejected.
Single-file source entries use package aggregation when tests are selected, so
plain scripts gain the same private test scope as declared packages. Bare runtime
evaluation retains its expression/source namespace behavior.

One loader-options helper supplies IncludeTests, KernelProvided and
ResolveDynamicAtUse to source checking, static lowering and late package loading.
Checking continues to use a separate AST. The CLI saves/restores its input profile
even on errors; resetting lowering state does not erase the selected input flag.
The file-loading functions moved out of lower_package.go to keep changed files
below 1000 lines. No AST/parser or nominal/container special cases were added.

The existing v1 source-context resource gains an optional `with-tests` line.
Production resources retain their two-line representation. The JVM reads the
producing class's defining archive and forwards the profile to cold compiler
calls for runtime definitions and source-backed packages. Stable published calls
continue to bypass source acquisition. Generic/private-helper snapshots retain
the exact selected source files; scoped helper tests also cover runtime imports.

Nine focused regression roots cover both suffixes, private scope and cross-package
privacy, checked source locations, malformed-test exclusion, direct test entries,
profile restoration, late source packages, dynamic imports and generic/private
helpers. Broader validation includes the existing primitive fill/remainder and
peer-progress controls. Shared fixtures and the Go runtimes are unchanged.

## Next work

Finish the Graal test command by discovering targets once and generating an
ordinary Able runner that calls `able.test.harness.discover_all` and `run_plan`
with the canonical protocol and reporters. Reuse shared path/filter parsing and
package discovery rather than the Go interpreter's execution/value machinery.
Preserve per-package private scope without merging unrelated roots. Exercise
list-only behavior, filters, repeat/shuffle/parallel/fail-fast, reporter formats,
initialization-once and the specified 0/1/2 exit codes. Both test and production
sources must be statically checked for the test command. The compiler's existing
explicit off/warn/strict checking policy remains unchanged by this profile flag.

Continue real rendezvous/pipe and host-boundary optimization against standalone
native Go. Keep representative per-workload acceptance and full normative
positive/negative evidence; passing the compatibility corpus is insufficient.

Workspace: `/var/tmp/able-graal-test-profile-l9wlm3a9`.
Compiler: `2c03417de6e6ecddd4d454132006793297ea1648c0de4719d07dd412d7592058`.
Machine record: `../docs/graal-test-build-profiles-2026-11-09.json`.
