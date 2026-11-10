# Dynamic field projections and await failure cleanup

Checkpoint: 2026-10-30. Continue from
[generic callable fields](graalvm-generic-callable-fields.md). Full v12
conformance and universal warmed execution within 2% of equivalent native Go
remain open.

An opaque value received through a kernel channel previously lost usable
member access during JVM lowering. Runtime-defined code can now read named,
positional and nested fields through the generated nominal field projection.
The receiver is evaluated once. Reads observe current field contents while
already read scalar values remain snapshots; nominal payloads keep their
identity. The projection preserves logical integer/char widths, nil, returned
Errors, generic fields and explicitly projected callable values.

This follows the dynamic-realm runtime-check rule in §6.10 and the ordinary
field and safe-navigation rules in §6.3. Missing fields and invalid receivers
raise catchable Able Errors. Safe navigation skips nil and retains ordinary
checks for other receivers. Nullable, Future-result and union carriers that
contain an erased value use the same semantic packing before projection.
Known struct receivers retain their existing direct field lowering. Static
erased receivers still require checked typed projection. No language decision,
parser, AST, specification or canonical stdlib change is introduced.

The helper uses the existing `NominalFields` contract emitted for nominal
values and the existing semantic `FieldValue` encoding. It adds no reflection,
Go interpreter bridge, named-container rule or benchmark-specific lowering.
It is an incremental kernel-boundary correction, not a general dynamic
value/callable/type ABI. Arbitrary methods and call arities, dynamic interface
proof recovery, mutable erased locations, namespace/protocol scope and native
array metadata still need review.

A separate typed-union defect skipped erased alternatives before reaching
the ordinary checked typed-pattern matcher. Such alternatives now participate
in that matcher. Independent regressions distinguish i8/i16, nominal and Error
payloads, plus typed-assignment failure, destination preservation, widening,
original RHS result type, a failed fresh binding and void discard (§5.3).
An early investigation changed assignment lowering; that production change
was reverted completely. The actual correction is in typed-union matching.

Nineteen independently specified dynamic programs cover scalar/nested/
positional reads, aliases, snapshots, wrappers, safe navigation, missing and
invalid receivers, widths, one-time evaluation, callable projection, mixed
nominal receivers, live f64 operands, generics, nullable fields, nullable
receivers, Future results and union receivers. Independent tests cover a
compiled nominal crossing into dynamic code, getter redefinition, the static
checking boundary and semantic union patterns. The new shared fixture
`exec/13_27_dynamic_open_fields` combines sixteen positive cases and the
cross-realm/redefinition case in one dynamic compilation with 30 expected
lines. Its original 24-line draft remains an unchanged prefix.

Exact-source Go CLI probes pass 35/40 executions, including the independent
nil-snapshot program. Both modes currently report
fatal member diagnostics for missing fields and scalar receivers rather than
the catchable dynamic Error required by §6.10. Bytecode also accepts one
incompatible i64-to-i8 typed assignment that the tree-walker rejects. These
five failures are retained rather than made shared expected output. A separate
canonical Display interpolation probe produces `tag7` on the JVM and the
placeholder `<interface Display>` in both Go references (§6.6). Generic
width/identity and Error-field probes agree across all three runtimes.

The await protocol had an independent reference-runtime cleanup defect.
Exceptions from readiness, registration or commit left registrations and
cached iterable state alive when rescue retried the same await expression.
Both Go evaluators now release that state on terminal failure, preserving the
original exception when cancellation callbacks also raise. Cooperative serial
suspension retains its snapshot and winning registration; it is not terminal
failure. The shared `exec/12_17_await_error_cleanup` fixture has 21 expected
lines and runs in both Go modes with serial and goroutine executors, as well
as on the JVM. The original four reference combinations fail its counters.

Race verification exposes a separate repeated-suspension publication defect.
The serial scheduler rewrote task identity/wake callbacks and compiled resume
channel pointers while an already published worker read them. Those values
are now initialized once before publication. A native 32-yield regression
reproduces the original race independently of await error cleanup; targeted
race checks then pass three repetitions. The initial race run also exposed
an old parser C-cache link. The parser was force-relinked following AGENTS.md
before investigating the genuine runtime races; both failures are retained.
Atomic selection across arbitrary competing multi-arm awaits and scheduler
fairness remain open.

The final compiler is
`f61f612433b1171e0639c05786250859934acc74b7633c540d9fd9691c84d356`;
the Go reference is
`75550fe1d7871792dd13ab7ca2659052e47b39bffdbd5cdd345595f7983cf0b7`.
Closed-overlay and ordinary workspace builds reproduce both. The overlay maps
6,384 paths and retains the preceding two deletions. Ten selected Go files
and one Java file are formatted as applicable and shorter than 1,000 lines.
Inherited mappings contain archival non-build data; Go build inputs match
the workspace, while runtime fixture/spec inputs are independently hashed.
Frozen v10/v11 and deprecated stdlib sources remain untouched.
The unchanged full spec and two large historical logs retain their parent
source snapshot and digests; the new selected snapshot references them there.

The first warmed diagnostics reveal a nullable projection cost: 4.436286x
native Go versus 0.566812x for the direct case, both unranked. A delayed JFR
recording samples `FieldValue` and boxed `Long` allocations in JIT-compiled
loop bodies. The profiles and ablations implicate the join between reused nil
carriers and fresh field snapshots in the allocation cost.
A fresh nil snapshot preserves identity/type/truth/formatter/owner metadata;
its logical payload is the known nil value. With that change, the delayed
candidate profile samples neither hot-loop carrier nor Long allocations.
This is evidence about the sampled path, not an exact zero-allocation claim.

Paired five-cohort trials retain all checksums and every rejected candidate.
The fresh-carrier trial runs at 0.584565x its preceding nullable implementation;
the known-null payload then runs at 0.648007x the fresh-carrier trial. The
integer-cache, primitive-truth and nil-tag-pattern trials regress their paired
controls by 26.27%, 19.23% and 5.45%; none is selected. The primitive-truth
trial's first build also mistakes the char flag for a separate carrier kind;
that isolated failure and corrected trial remain recorded. Only the smaller
nil-snapshot correction is retained. The best candidate's raw nullable mean
is still around 1.9ms and misses its native Go control. No trial establishes
the 1.02 limit. The final source includes a comment and is validated and
measured separately; candidate timings do not transfer to its compiler hash.

The independent nil regression covers display, literal matching, equality,
truthiness and a second erased channel crossing. Earlier 100-warmup and
delayed allocation recordings remain separate. The first direct delayed JFR
launch omits the compiler environment and fails installation; corrected runs
set that environment explicitly. Recordings use normal profiling settings;
absent virtual-thread allocated-byte values do not mean zero allocation.

Two new matched native Go workloads exercise alternating nominal receivers
and nullable receivers through an erased channel boundary. Both Able and Go
perform the same mutable-field updates, selection and accumulation; channel
setup occurs outside the million-iteration loop. Their independent checksums
are 500000000000 and 437500500000. All preceding 67 workloads, controls,
oracles and 155 input hashes remain. The full timing plan has 69 workloads,
161 input hashes, 1,000 excluded warmups, five cohorts and 100 timed samples
per cohort (5,000 for await). A complete window checks 690,000 warmup and
118,000 timed results. Short checksum runs and contended diagnostics do not
establish the 1.02 limit.

For a stable single-long argument, the existing adaptive loop policy finishes
its observation/variant selection after 128 calls. The earlier 100-warmup
allocation diagnostic crosses that transition during its timed portion; it
does not establish steady allocation or timing. The 1,000-warmup window is
beyond that transition. This observation changes no profiling policy.

The preceding compiler's full 69-workload attempt passes quiet admission, then
unrelated activity interrupts its eighteenth row. Seventeen complete rows
retain 170,000 excluded warmup and 17,000 timed checksums, all independently
verified but unranked. That partial window belongs to compiler 93d46db2;
the final compiler receives its own admission and validation gates.

Final validation, quiet admission, timing disposition and source identities
are recorded in [the dated evidence](../docs/perf-baselines/2026-10-30-graal-dynamic-open-fields.md)
and its companion source manifest. Keep the initial compile timeouts,
same-input paired controls, complete audit reruns, rejected drafts and
reference mismatches. A full fixture compatibility audit is not the complete
227-heading normative review.

Continue general dynamic nominal/value/type interchange, heterogeneous
callable/union/arity dispatch, namespace/protocol scope, the reference member
Error and width gaps, static Array method lookup and the remaining canonical
compatibility failures. Profile erased field dispatch and allocation after
warmup on an admitted complete window before changing the representation.

Process lessons: test erased payloads both directly and inside every sum
carrier. Preserve the actual logical type through typed patterns instead of
inferring it from a JVM carrier. Keep terminal protocol cleanup separate from
cooperative suspension. Publish scheduler context once; repeated writes of
the same channel pointer still race with a worker's read. Stage expensive
conformance compilation after checksum smoke compilation to avoid creating
avoidable deadline interference in the agent's own validation jobs.
