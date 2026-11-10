# Captured lexical generic member performance — 2026-11-06

Compiler: `22fa9e367aab905725ba8af98f463dcba62d2220a9a27caae937ea4fcfc87bbd`. Source closure: `0379b2b1cc56c094fe28f3a47f3dc2dbced885040946c25c54b2b2786b7a83ad`.
[Implementation and validation](../../design/graalvm-captured-lexical-generics.md).

| Workload | Graal mean | Native Go mean | Graal / Go | Paired descriptive 95% interval |
| --- | ---: | ---: | ---: | ---: |
| lexical_generic_member | 57007 ns | 451368 ns | 0.126298895 | 0.124202–0.128415 |

All five paired cohort ratios and the upper interval meet 1.02. All timed JIT
windows are clean. Each process checks a million-iteration wrapping sum;
100,500 excluded warmup results and 10,000 timed results are independently
verified. Graal receives 20,000 warmup calls per process; Go receives 100.
There are 1,000 timed calls per process and five independent cohorts.

The baseline is independently authored standalone Go compiled directly with
native `go build`. No Able compiler/interpreter supplies the timing baseline.
Normal host activity and every cohort are retained. Compilation, installation,
launch and warmup are excluded from measured run-method time.

The one-cohort diagnostic is retained separately and does not qualify a score.
The preceding 32-row qualification belongs to the preceding compiler and is
not transferred to this binary. Full v12 and representative concurrent/IO
application performance remain incomplete.

Raw samples, timestamps, JIT logs and per-cohort review are under
`/var/tmp/able-graal-lexical-generics-wohumn2z/qualification2/lexical_generic_member`.
[Machine-readable evidence](../graal-captured-lexical-generics-2026-11-06.json).
