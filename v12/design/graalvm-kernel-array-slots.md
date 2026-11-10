# Kernel Array slot capabilities

Date: 2026-11-08 (local session date)

Kernel `read_slot(i32) -> T` and `write_slot(i32, T) -> void` now use the
producer-owned ordinary callable ABI for dynamic Array values and method values.
The fallback preserves stored callable fields and the visible callable pool.
Captures retain the evaluated receiver; copied, partial and safe callables reuse
ordinary argument conversion, nullable omission and Future handling.

This is the Array syntax/kernel buffer boundary in §6.12.0. Ordinary nominal
containers and structs named Array retain shared nominal lowering. No container
name or benchmark receives an optimization branch.

## Index and completion contracts

The shared slot emitter supplies signed i32 context and performs ordinary
conversion. Unsuffixed literals can adopt i32, narrower integers can widen,
and concrete i64/u32 arguments cannot silently narrow. Both direct and generated
bound calls invoke the existing typed buffer operation. A negative valid i32
raises Error after the receiver and arguments have been evaluated. A failed
write preserves stored values and length; `or` does not catch that raise.

Both Go kernel hooks and the bytecode exact/canonical slot fast path now carry
negative failures through the Able raise signal. The write hook returns actual
void for nil, false, Error-valued and void elements. Stored payloads survive.
Array.set and indexed assignment keep their existing distinct results: void
completion for a successful set call; the assigned value for successful indexing
assignment. The new shared fixture checks that assignment still yields 19.

No parser/AST shape, normative spec wording, canonical external stdlib declaration
or archived source changes are needed. Kernel declarations already say i32/void.
The large array emitter was split before exceeding its existing 999-line limit.
All changed/new Go source files remain below 1000 lines.

## Validation and reference difference

Final selected source passes 100 JVM roots/98 subtests and 248 Go roots/72
subtests without skips. Maximum unit root: 23.43 seconds. All 551 strict exec
fixture IDs pass per Go mode and official harness: 2204 explicit pass nodes.
Both AST modes pass 183 fixture IDs plus 54 scheduler children under the existing
explicit warn policy. Scoped vet passes. The actual checkout has a fresh build,
eight focused passing roots and four new-fixture passes. Its distinct compiler
hash has functional scope; no timing transfers to that binary.

The first shared fixture omitted the final argument of a receiver-bound nullable
T. §7.4.1 requires implicit nil; Graal passes this, while both Go runtimes
reproduce the already tracked partial-callable difference. The original source,
oracle, coverage row and failures remain under `controls/nullable-omission`.
The shared fixture now supplies explicit nil. Its green result does not establish
Go omission conformance. The JVM omission regression remains in the unit suite.

The original wrapper still stops before Go on the three inherited labels:
`test_checked_artifacts_are_current`,
`test_current_design_does_not_admit_a_prototype`, and
`test_three_family_reach_without_backend_does_not_admit`.
No historical fingerprints or admission rules were rewritten.
The preceding JVM corpus's 531/550 passes, nine compile errors and ten default
diagnostic-unverified cases remain historical scope; that corpus was not rerun
on this compiler. The new fixture passes on the current compiler.

## Performance and retained evidence

The complete 65536-byte pipe averages 333399.014 ns against
200363.492 ns for independently written standalone native Go:
1.663971x. The row qualifies: False. Every cohort remains;
paired descriptive interval: [1.256211, 2.022075]. JIT-clean windows:
True. Each timed window has a regular level4 JVMCI
guest entry. No performance change is attributed to the capability correction.
Full normative v12 and universal <=1.02x application acceptance remain unmet.

The first timing JVM hit its 120-second deadline during excluded warmup after
285772 correct recorded calls; it produced no JVM timing samples. A separate
retry preserves the same compiler, workload, five cohorts, 4000 samples per lane,
320000 JVM and 100 Go warmups per process. Only the benchmark deadline becomes
240 seconds. All raw failed/native-only records remain. Unit roots stay at 59
seconds. No host-quiet admission or cohort exclusion is used.

The JFR diagnostic and javap output use the exact current timed JAR. Sample
counts and allocation weights are diagnostics, not elapsed-time attribution or
qualification. See the performance record for actual optimized guest locations.

Workspace: `/var/tmp/able-graal-array-slots-06c7cxv9`. Source manifest pins 6094 selected files; 11 code/fixture paths
are applied and all selected actual source bytes match. Selected compiler:
`d10a408c145cfa8230e69f33e05f74305a0230e5a821cca2b0c5ed5f4952220e`. Source/tool identities, output events, JAR entries,
JIT XML, raw timings, failures and controls remain in the workspace.
All expensive work uses the original serialized runner: 3 GiB max, 2 GiB high,
zero swap, 128 pids and 8 GiB host reserve. Pre-publication peak observed:
1.546 GiB; no OOM observed. Missing final event samples:
9. Owned rebuildable caches account for
0.744 GiB removed; concurrent filesystem free-space change is recorded
separately. Preceding sealed workspaces, frozen versions and archived stdlib
remain untouched.

## Next steps and process

Finish storage-handle interchange, metadata compounds and remaining kernel
capabilities. Reconcile nonnullable uninitialized reads/gaps and Go metadata
assignment conversions explicitly. Complete Go nullable omission, iterator close
failures, normative/foreign/producer coverage and representative native-Go rows.
General void-union coercion, inferred/top-level propagation, nil/void Error
implementations and non-callable field collisions remain unchosen.

Prepare and format all test sources before building; require explicit test
root discovery and pass events. Keep reference failures separate from shared
fixture claims. Launch profiling only after its artifact exists. Give long
benchmark warmup an explicit deadline without weakening unit-test limits.
Use explicit workspace configuration and evidence names, preserving every
failed attempt and the exact compiler/artifact scope.
