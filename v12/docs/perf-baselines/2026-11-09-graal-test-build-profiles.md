# Graal test-profile compiler: native Go comparison, 2026-11-09

Fresh compiler: `2c03417de6e6ecddd4d454132006793297ea1648c0de4719d07dd412d7592058`. Workspace: `/var/tmp/able-graal-test-profile-l9wlm3a9`.

The complete 65536-byte pipe application takes 158023.379 ns versus
100462.692 ns for equivalent standalone handwritten native Go: **1.572956x**.
This misses <=1.02x; no speedup or full-workload completion claim is made.
The cold build-profile feature adds no new hot dispatch mechanism.

Five independently launched JVM and Go cohorts retain all samples and normal host
activity. Initial compilation/launch and 320000 JVM / 100 Go warmups per cohort
are excluded. Each lane then records 4000 complete calls. The oracle checks all
1600500 warmup and 40000 measured payloads. Source, compiler, complete emitted JAR
entries and raw records are hashed. The exact timed artifact requests virtual
threads. Native Go is built normally with GOFLAGS unset; it uses goroutines,
os.Pipe and io.ReadAll, without importing an Able runtime.

Every JVM window has active regular-entry level-4 JVMCI guest code. Recursive JIT
events and compilation spans are checked with a 2ms margin; all windows clean:
true. JVM flags are recorded in primary.json. The explicit SDK JVM
runs within the same verified 3 GiB/zero-swap scope; test wrappers do not wrap it.
No quiet-machine admission is required. No old timing is transferred to this
compiler or its separately built actual-checkout binary.

Raw data: `/var/tmp/able-graal-test-profile-l9wlm3a9/qualification/primary.json`.
Phase review: `/var/tmp/able-graal-test-profile-l9wlm3a9/qualification/review.json`.
Regular JVMCI proof: `/var/tmp/able-graal-test-profile-l9wlm3a9/qualification/graal-compiler-proof.json`.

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
