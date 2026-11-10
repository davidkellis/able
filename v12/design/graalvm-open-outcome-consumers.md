# Open dynamic outcome consumers

Postfix propagation and direct match subjects must inspect a dynamic producer's
actual value. A scalar call-site descriptor cannot represent a returned Result,
Option, callable, nominal value or Future without the corresponding producer
metadata. The reproducer retained in the kernel-pool checkpoint used a valid
runtime definition returning `!i64` and failed with an illegal JVM call-site
name containing `Lable/prog/Outcome;`.

Open dynamic propagation now requests the existing semantic-value result linker.
It uses the declaration-owned encoder and the ordinary nil/Error dispatcher.
Inference also keeps the result open, allowing a later definition to return a
different scalar type without freezing the original successful variant. Required
numeric, nominal, callable and return types still use checked projections. Known
native result plans retain their existing handling.

A static function consuming an explicit dynamic boundary can encounter an actual
failure variant outside its return contract. That variant is checked when
encountered; an incompatible conversion raises an Error. Known static Option or
Result mismatches remain compile errors. Four negative controls retain this
distinction. Section 6.10's deferred typing must be considered alongside 11.2.2
before requiring definition-time validation of all runtime-created bodies.

Direct dynamic match subjects now use the same semantic-value path. The first
benchmark controls exposed this second consumer: matching a returned Error
requested `(long)long` from a producer returning `(long)Outcome`. The correction
also permits scalar redefinition and explicit pending-Future patterns. It reuses
general semantic encoding and pattern dispatch, with no nominal-name lowering.

Future layers retain their boundary. An outer Future producing an outcome is
observed; a Future inside the outcome stays a handle after propagation. The
producer's outcome marker and the consumer's required handle context preserve
that distinction. A channel-ordered control checks the handle while pending,
then releases and observes it. An early test draft incorrectly promised
`Future i64` while its body returned `?i64`; explicit channel-close handling
corrects that source. Its timeout and thread dump remain archived separately.
Another draft hit the known compact-comparison parser issue; spaced comparisons
are used in the valid controls. Neither draft establishes an implementation bug.

Tests cover returned Errors, nil, both shorthand nesting orders, raised
exceptions bypassing `or`, early-return effects, external consumers, scalar
redefinition, deferred variant checks, pending handles, and static rejections.
Both Go CLI modes report an existing overload ambiguity for all six original
runtime-definition probes. Their complete sources and diagnostics remain; they
are not counted as verified parity. The Go interpreter, AST, fixtures and stdlib
sources are unchanged from the preceding full passing reference suites.

The runtime-cache test's ten-second cold-compile limit timed out in the first
full run. Its operations now share a fifty-second budget, including program
execution. Cache reuse, corruption recovery, compiler identity, fallback and
concurrent access checks are unchanged. The selected four complete batches pass
all 1237 roots or their two specified skips, with 2803 passing leaves and a
maximum leaf of 18.16 seconds. Superseded candidates and the timeout remain.

The new matched workload forwards successful typed Results through postfix
propagation, then handles the Result in a loop. Native Go uses equivalent value
and error returns. Its independent oracle sums `2*index+1`, yielding count^2 for
nonnegative counts and zero for negative counts. Fourteen static/dynamic controls
cover -3, 0, 1, 3, 8, 17 and 64, including the returned Error path. Eight native
controls cover the same prefixes and error identity. Failure paths are checked
for correctness; timed calls use count 64 and successful results.

The first timing window used 100000 excluded JVM warmups and recorded harness
compilation in every timed phase. Its observed mean was 0.466437x Go, with all
cohorts below 1.02, but it is unqualified. A separately declared window extended
warmup to 200000, retaining the same source, payload, samples, cohorts and normal
host policy. All five phases are JIT-clean; its mean is 0.835560x Go. One cohort
is 1.048101x and the upper descriptive interval is 1.053777x, so it remains
unqualified. Both complete windows and all 1701000 payloads remain recorded.
Graal-compiled Able methods are present before timing in all ten phases.

No qualification transfers from the preceding compiler's 13/16 campaign. Only
this new workload is timed on the selected compiler; 123 checksum workloads
remain untimed on it. The kernel-pool snapshot remains closed and unchanged.
Full v12 and the universal warmed 1.02x native-Go target remain unestablished.

Before freezing another compiler, exercise a new workload in static and dynamic
prefix controls, including direct failure inspection. Otherwise a second
consumer can remain hidden behind the successful payload path. Match inference
and emission together, preserve raised-versus-returned failures, and retain
every superseded window when adjusting excluded warmup from compilation logs.

Evidence: `/var/tmp/able-graal-result-consumers1`.
