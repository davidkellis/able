# Runtime composite formatting: complete OS pipe application

Final compiler18 misses the <=1.02x handwritten native-Go target at **2.219569x**.
This is observed warmed elapsed time, not an Able-to-Go comparison; the repeated
run is JIT-clean for the final/native-Go comparison; unqualified for the previous-compiler effect. Formatting and scratch
allocation changes add correctness; no work-removal optimization is selected.

| Cohort | Native Go ns | Previous Able ns | Final Able ns | Final / Go |
|---|---:|---:|---:|---:|
| 1 | 101316.880 | 212114.502 | 210202.548 | 2.074704 |
| 2 | 100467.177 | 211780.772 | 216167.620 | 2.151624 |
| 3 | 100615.632 | 327038.597 | 221626.230 | 2.202702 |
| 4 | 112067.496 | 218608.892 | 225928.044 | 2.016000 |
| 5 | 102180.067 | 223692.459 | 272809.718 | 2.669892 |

Ratio of means: 2.219568873; paired final/Go descriptive 95% interval:
1.900355017–2.545613655.
Final/previous ratio of means: 0.961029426; paired descriptive interval:
0.745587635–1.231385127. All five cohorts and normal host work remain included.
The previous compiler has JIT activity in the third cohort (index 2); the before/after effect is
unqualified and descriptive only. All five final-compiler windows are clean.
These intervals describe this host/run, without a universal speed claim.

The unmodified application allocates/fills all 65536 bytes, creates an OS pipe,
writes concurrently, reads through EOF, closes/joins and sums every byte. The
reference is standalone handwritten Go, ordinary go build with GOFLAGS unset and
GOMAXPROCS(1), with 100 excluded warmups. Each JVM process receives 320000 excluded
warmups and 4000 samples per cohort, five alternating paired cohorts. Java
25.0.4-graal uses CPU 0, -Xbatch, one active processor and 128–512 MiB heap.
Exact commands/flags remain in primary/progress records. Launch, first dynamic
compile and warmup are not counted as hot execution or substituted for it.

3200500 warmup and 60000 sample checksums pass.
9/10 timed JVM windows have no queued compilation, overlapping compile span,
new nmethod, deoptimization or trap within +/-2ms margins. Every window has an
active regular-entry level4 JVMCI guest run/profileBody method, verified from raw
compiler attributes. Qualification also requires every cohort and upper interval
to meet 1.02; the final row's qualification flag is False.
All JIT and background monitor records remain.

Source18/compiler18 is directly timed. Its 276 selected JVM roots, full 545-case
compatibility run, strict diagnostics, rebuild and actual-checkout checks are
fresh. The older broad backend audit and Go/AST/fixture runs retain their explicit
input scopes. No all-green final-source full-suite claim is made. The artifact
audit records every class addition/removal/change, normalizing only the cold
compiler-path constant; independent source/oracles and compatibility checks govern
correctness. No earlier row/application qualification transfers to this compiler.

Initial raw run: `/var/tmp/able-graal-open-format-03z6hf61/qualification-pipe18/primary.json` and `review18.json`: 2.115890x, unqualified with JIT activity in one timed trial window. All five cohorts remain. The complete repeated run uses longer excluded warmup, the same unchanged Java helper/workloads and all five fresh cohorts; no filtering or pooling occurs.

Raw repeated-run evidence: `/var/tmp/able-graal-open-format-03z6hf61/qualification-pipe18b/primary.json`, `review18b.json`, `effect18b.json`,
`artifact-reach.json`, `graal-compiler-proof18b.json`, JSONL/JIT XML and host monitor.
Protocol inputs: `/var/tmp/able-graal-open-format-03z6hf61/qualification-input18b.json`.

Next separate construction, host unsigned-array conversion, scheduler/reduction
and actual IO write sizes/partial writes. Preserve copies without ownership proof.
Full v12 and the application performance target remain incomplete.
