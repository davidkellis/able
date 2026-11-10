# Graal test-command compiler: native Go comparison, 2026-11-09

Compiler: `abf05162d893a873c1223727b3c53062e16c1e3a42646ed8ce0a56f93ae20767`. Workspace: `/var/tmp/able-graal-test-command-e5bwgh7x`.

The full 65536-byte pipe workload measures 159915.495 ns for Able on Graal and
102234.772 ns for equivalent standalone handwritten native Go: **1.564199x**.
This misses <=1.02x. No speedup is attributed to this cold tooling increment.

All five cohorts and normal host activity are retained. Per cohort, 320000 JVM
warmups and 100 Go warmups are excluded, followed by 4000 measured complete calls
per implementation. Every one of 1600500 warmup and 40000 measured payloads is
checked against the independent sum(i mod 251) oracle. Native Go is built normally
with GOFLAGS unset; it uses goroutines, os.Pipe and io.ReadAll without an Able
runtime. The actual timed artifact requests virtual-thread execution.

Source, compiler, raw records and complete emitted JAR entries are pinned.
Every JVM window retains active regular-entry level-4 JVMCI guest code. Recursive
JIT events and compilation spans are checked with a 2ms margin; all windows clean:
true. The SDK JVM runs under the same verified 3 GiB/zero-swap scope;
compile/test wrappers do not wrap benchmark Java. No old timings are transferred
to this compiler or its separately built actual-checkout binary.

Raw records: `/var/tmp/able-graal-test-command-e5bwgh7x/qualification/primary.json`.
Review: `/var/tmp/able-graal-test-command-e5bwgh7x/qualification/review.json`.
Full v12, canonical test-framework options and application-wide performance
acceptance remain open. The adapter's forwarding tests do not qualify those flags.
