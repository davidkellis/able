# Existing interface workloads: guarded alias elimination

Two existing native-speed misses now meet the warmed target: interface patterns
average 0.920728x Go and explicit interface adapters average 0.899741x Go.
A related foreign-interface control averages 0.624396x Go, with a selected/previous
interval of 0.982267–1.008233. These qualifications apply to the selected compiler
and these three unchanged workloads. Full v12 and universal warmed 1.02 remain unmet.

Selected compiler SHA-256:
`7cb60bdf6421cb0f9202c533e90019889255f23b66e7326ec1233072f2a1ebfa`.
Previous compiler SHA-256:
`f1adb65afb9249ad2270547bab40c3877051f9628d6a40db890f75c542880edc`.
The primary trial, selected compiler and closed rebuild are byte-identical.
The source closure adds one production lowering change and two test files to
the preceding shared-handle closure. Eight documents record the result. No
benchmark, oracle, warmup, reference implementation or normative text changed.

| Existing workload | Previous / Go | Selected / Go | Selected / previous | Selected / Go descriptive 95% interval |
| --- | ---: | ---: | ---: | --- |
| `dynamic_interface_patterns` | 1.059946 | 0.920728 | 0.868655 | 0.896294–0.945450 |
| `dynamic_interface_adapters` | 1.063845 | 0.899741 | 0.845745 | 0.870510–0.929658 |
| `foreign_interface_views` | 0.627428 | 0.624396 | 0.995168 | 0.622799–0.625995 |

Each existing workload has five alternating Go/previous/selected cohorts,
1,000,000 iterations, 10,000 excluded warmups and 100 retained samples per
implementation/cohort, pinned to CPU 0. Each row checks 150,000 warmup and 1,500
timed results. All checksums pass. All selected cohorts and upper intervals meet
1.02. Native/JVM compilation and initial warmup are outside the timed samples.
Raw warmups, samples, launch/compilation metadata, commands and source hashes
remain in the reports. Intervals are descriptive paired t intervals over five
cohorts; no universal inference is made.

Pattern means are 3712469.146ns Go, 3935017.116ns previous,
3418173.154ns selected. Explicit-adapter means are 3728656.736ns Go,
3966712.802ns previous, 3354827.062ns selected. Foreign-interface means are
1520661.428ns Go, 954104.858ns previous, 949495.098ns selected.
The selected/previous interval for the foreign control is 0.982267–1.008233;
it shows no measured regression and does not establish an improvement.

Sixty quiet seconds precede each primary. Monitoring observes no build/test
interference. Primary timestamped JVM harnesses and compilation logs cover every
sample window, with a 2ms clock margin. All 30 JVM phases are clean, including
spanning-task review. Diagnostic JFR/assembly runs occur separately. Short smoke
timings remain unranked. Other rows retain their original compiler scopes.

## Validation and retained failures

The full JVM short suite passes (550.377s, 1844 pass events), scoped vet passes,
and the frozen-source rebuild is byte-identical. All 81 checksum smokes pass,
with all 195 preceding inputs unchanged and no new workload. Compatibility stays
421/454; all 454 fixture sources, independent oracles and statuses are unchanged.
The 33 remaining cases comprise 9 compile errors, 3 output mismatches,
10 diagnostic-unverified and 11 setup-unverified cases. All 227 normative heading
reviews remain unverified. The root runner still fails its same three historical
native-hot-tier spec-fingerprint checks; their evidence has not been rewritten.

The alias-boundary test warms 20,000 calls before changing reference shapes,
checks distinct saved/payload views and missing/nil cases, then observes mutation
through a held view. An inverted reference guard fails semantically, without a
build failure. Existing open-interface tests pass. Preceding full strict Go
results are reused only after checking their exact unchanged reference inputs;
no fresh full Go suite is claimed. The prior Go semantic differences remain.

The baseline and candidate diagnostics select the actual sampled `$ArgumentProfile$1`
body, correcting the initial last-method decoder selection of `$2`. Bytecode,
assembly, selected-method metadata and sample exports are retained. Public JFR
files remove initial environment/property/process-inventory events. Allocation
samples do not establish steady allocation rates.

## Reproduction and source closure

Design and pending work:
[`graalvm-interface-pattern-alias-checks.md`](../../design/graalvm-interface-pattern-alias-checks.md).
[Source manifest](2026-10-31-graal-interface-pattern-alias-checks-source-manifest.json) links the preceding immutable
manifest, selected source, validation, source audit and selection. The
[2026-10-31-graal-interface-pattern-alias-checks-evidence/](2026-10-31-graal-interface-pattern-alias-checks-evidence/) directory contains
`selected-source.tar.gz`, `artifacts.tar.xz` and `publication-audit.json`.

The artifact archive retains `/var/tmp/able-graal-interface-patterns1/`, three
byte-identical compiler images, primary/control report directories and source
views from all 81 smoke reports. Absolute paths omit their leading slash.
Standard tar/xz hard links deduplicate identical content and modes. The embedded
artifact index records every logical file's SHA-256; the publication audit
verifies all file hashes and generated JAR CRCs. Private unsanitized profiler
recordings are excluded. Earlier layers follow the parent-manifest link.

Start with `source-closure2.json`, `overlay2.json`, `checks2.json`,
`validation2.json`, `source-audit2.json`, `selection2.json`, `timing1/plan.json`,
`timing1/review.json`, `controls2-plan.json`, both control `review.json` files,
`smokes81-final2.json`, `profile1/selected.json`, `profile2/selected.json`, and
`counter2/output.log`. Retained scripts separate diagnostic, correctness and
primary runs. Do not overlap builds/tests/profiling with admitted primary timing.
The unchanged spec hash is
`ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.

Full v12 conformance and the universal warmed 1.02 goal remain false.
