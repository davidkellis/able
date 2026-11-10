# Checked dynamic callable fields

Sections 6.10, 7.4 and 9.4 require runtime calls through stored callable fields to
preserve value and invocation semantics. The selected 2f558309 compiler rejects
optional/Result function fields while installing runtime definitions; both Go
runtimes evaluate their arguments, invoke successful values and raise an Error
for nil/non-callable values. The exact baseline probes are retained under
`/var/tmp/able-graal-dynamic-callable-fields-before-probes1`.

The shared function/generic/partial/Apply paths now admit non-colliding stored
fields in runtime-defined bodies. Field lookup and target capture precede
argument effects; checked adaptation follows argument evaluation. Existing
nominal layouts and semantic field projection carry optional/Result and generic
function values. Static optional/Result calls still require explicit handling.
Tests cover partial snapshots, receiver effects/errors, original argument
exceptions, callback contexts, nullable trailing arguments and live f64 operands.

Two Go bytecode bugs surfaced in the reference probes: member calls loaded a
mutable field after arguments, and the inline path prepended the receiver to
plain function fields. The new preparation instruction captures actual fields
before arguments, including globals, unknown receivers and safe navigation.
Plain calls retain their arity. Non-field receivers keep the member instruction
and its caches. Existing non-callable-field method fallback retains those fast
paths; the first implementation accidentally bypassed the canonical String
paths, and its failed full-suite logs remain archived. Corrected focused and
full suites pass. The lowering file was split to stay below 1,000 lines.

The field/method boundary is still incomplete. Sections 7.4.3/9.4 give actual
callable fields priority. Wrapped callable fields with a method/UFCS collision
still use the earlier resolution path; this is an implementation gap, not a new
language decision. The separate pending decision concerns non-callable fields
blocking methods, including existing String-valued Error.message fields. Keep
those questions distinct. The retained collision regression records current
behavior and does not establish conformance for that case.

The failed indexed receiver test also exposes a reference gap: the JVM raises
an inspectable runtime Error before arguments, while the Go references produce
a host member diagnostic (and bytecode can evaluate arguments first). It is
excluded from the shared parity fixture. General dynamic union/arity dispatch,
safe wrapped-field calls and cross-loader nominal/interface interchange remain
open. No parser/AST, language spec, kernel or canonical stdlib source changed.

The frozen/reproduced and ordinary workspace compiler builds match
`1dbecf57229e5f0009f85ff9d3bd1b382dbcdb10cf5a27f453c23bae7e643ab3`;
the corrected reference builds match
`8b53729863c311b9eeb8e2264e5204df16857f9dafc927b7164f406781a555c1`.
Full JVM short passes (530.607s wall), both strict full Go interpreter modes
pass (209.874s/209.673s wall), as do checker/vet and all 1,093 Unicode cases.
The canonical audit is 387/422 with all 421 old fixture sources, oracles and
statuses unchanged. Eleven compile failures, ten unverified diagnostic cases,
three output mismatches and eleven unverified setup cases remain.

All 62 workload checksum smokes pass: 185 warmup and 925 timed checksums, with
all 137 preceding benchmark inputs unchanged. These short checks establish no
speed ratio. The new matched native-Go callable-field workload uses the general
nominal machinery and runtime-generated definitions; its separate warmed
diagnostic validates 10,000 warmup and 1,000 timed checksums. Mean JVM/Go time is
0.166650803; the five cohort ratios range from 0.123150154 to 0.214053344.
This shared-machine diagnostic remains explicitly unranked.

The full 62-workload qualification attempt failed continuous idle admission;
no timing started. Sleeping/active unrelated work remained present, and the
monitor left it untouched. Historical 56/60 remains bound to its older compiler.
The root wrapper still fails its dated performance-ledger source-closure test.
Preserve the preceding selected checkpoint and every failed draft. Full v12 and
the universal warmed 1.02 limit remain unmet. Evidence and frozen source closure:
`../docs/perf-baselines/2026-10-29-graal-dynamic-callable-fields.md` and its
`-source-manifest.json` companion.
