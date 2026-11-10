# Runtime callable fields — 2026-10-29

Runtime-defined bodies now call non-colliding optional/Result/generic function
fields through the shared typed callable and nominal lowering. Partial calls,
callee snapshots, receiver/argument effects, nullable trailing arguments,
callback contexts and nominal Apply values have focused coverage. Static
optional/Result calls still require handling.

The Go bytecode reference now captures stored callees before argument effects
and avoids injecting a receiver into plain function fields. Actual fields use
a private prepared call operand; non-field receivers retain member instructions
and caches. Global, unknown and safe receivers have coverage. An early draft
bypassed canonical String fast paths; its failed full-suite logs are retained.
The corrected implementation passes those tests and both full interpreter suites.

Compiler: `1dbecf57229e5f0009f85ff9d3bd1b382dbcdb10cf5a27f453c23bae7e643ab3`.
Reference: `8b53729863c311b9eeb8e2264e5204df16857f9dafc927b7164f406781a555c1`.
Frozen, repeated and ordinary workspace builds match. Full JVM short passes
(530.607s wall), both strict full Go modes pass (209.874s/209.673s wall), as do
checker/vet, focused checks and all 1,093 Unicode cases. An additional focused
safe-receiver regression was added after the full suites; production bytes did
not change.

Canonical compatibility is **387/422**. Every preceding fixture source, oracle
and status is unchanged; the new callable-field fixture supplies the one added
pass. Eleven compile failures, ten unverified diagnostic cases, three output
mismatches and eleven unverified setup cases remain. Corpus results do not
establish the full 227-heading normative contract.

All **62 workloads** pass compilation/checksum smokes: 185 excluded warmup and
925 timed checksums. Every preceding 137 benchmark input hash is unchanged.
These short checks establish no speed ratio. The new matched native-Go field
workload uses runtime-generated Able definitions and ordinary nominal lowering.
Its separate warmed diagnostic validates all 10,000 warmup and 1,000 timed
checksums: mean JVM/Go time 0.166650803, cohort range 0.123150154–0.214053344.
Shared-machine diagnostics remain **unranked**.

The full 62-workload qualification attempt failed sixty-second continuous idle
admission; **no timing started**. Its planned 620,000 warmup/111,000 timed checks
were not executed. The monitor leaves unrelated work untouched and excludes
only previously specified stable, untraced, childless, fully OS-stopped groups.
Historical 56/60 belongs to its older frozen compiler.

Wrapped callable-field/method collisions still lack runtime target selection;
actual callable-field priority is already specified. The pending language
decision concerns non-callable fields only. Safe wrapped-field calls, failed
indexed receiver errors in the Go references, general dynamic union/arity
dispatch and cross-loader nominal/interface interchange remain open. The root
wrapper retains its dated performance-ledger failure. Full v12 and the warmed
1.02 limit remain unmet. See the [handoff](../../design/graalvm-dynamic-callable-fields.md).
