# Sequential native local storage and compound promotion

Full Able v12 implementation and universal warmed runtime within 1.02 times
equivalent native Go remain unmet. This checkpoint extends the compiler's
native storage planner through sequential blocks and assignment RHSs. It
preserves the existing exclusions for captures, conditional joins and deferred
expressions. The [design note](../../design/graalvm-linear-local-versions.md)
explains the lowering and remaining implementation work.

The selected compiler is `able-graal-linear-locals-compiler3`, SHA-256
`bfee72678c1f955205e6a92186f0e145e165fdb59c62edb74e77293f2b608d13`.
The final frozen-overlay rebuild reproduces that binary byte for byte.
The reference CLI remains `able-graal-assignment-conversion-reference9`,
SHA-256 `6f1f1ef32a1eb0994e6bf77f504c0f4a41e74a26757084b1f66dfc838aa4f71c`.
The spec remains `ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.
Java runtime, parser, AST, Go interpreter/checker and all 543 retained runtime
library/configuration inputs are unchanged.

## Correctness evidence

Final validation uses frozen source revision 5:

- Full JVM short passes in 435.456 seconds, with 1,504 passing test/subtest
  events. Both full strict Go interpreter suites pass: 178.371 seconds
  tree-walker and 180.820 seconds bytecode (wall time).
- Fresh compatibility is 414/447. All preceding 446 source inventories,
  expected outputs and statuses are unchanged. The remaining results are nine
  compile errors, three output mismatches, ten unverified diagnostics and
  eleven unverified setup cases. All 227 normative heading reviews stay open.
- All 56 independent JVM programs pass. Each Go mode agrees on 50; the six
  dynamic literal-context differences are retained as reference gaps.
- The shared fixture has 103 output lines and passes focused strict checks in
  both Go modes, including parity. It covers 28 static and 21 dynamic cases.
- Removing any one of the four planner corrections makes its corresponding
  regression fail. Counterfactual overlays propagate to subprocess builds.
- All 75 checksum smokes pass: 150 excluded warmups and 750 timed checksums.
  All preceding 181 benchmark input hashes remain unchanged; the new compound
  workload adds two inputs. These runs qualify results, not speed.
- Scoped vet passes. The root wrapper fails the unchanged historical native
  hot-tier spec-fingerprint gate: expected `2dbcd789...`, current `ac4e7359...`.
  Historical evidence is not relabeled to bypass that failure.

The earlier full JVM run exposed an obsolete rejection assertion for an
unannotated nominal compound result. Both Go modes accept that rebinding; the
positive test now covers it, while an explicitly typed destination remains a
negative JVM check. Separate exact typed-negative observations are retained:
the tree-walker reports a runtime mismatch and bytecode leaves the old Box
when the failed expression is discarded.

The first combined nominal fixture draft collided in the Go dynamic protocol
registry. Revision 4's full Go failure and the stopped, incomplete broad runs
remain archived. The selected fixture keeps that dynamic nominal case in the
independent exact probes. Standalone nominal cases pass all three runtimes.

## Performance evidence

The new runtime-defined `local_compound_versions` workload performs one million
local i32/i64 promotions, explicit narrowing and sequential compound updates.
Native Go uses separate native variables for each version. The count and
remainder bounds prove its conversions and additions representable; the Able
program keeps the checked semantics. Its independent expected checksum is
518872110. Boundary/count controls at 0, 1, 2, 1020, 1021, 1022 and 1000000
match both JVM execution and the native reference.

The first one-warmup smoke is unranked. The primary run admits 60 observed quiet
seconds, then monitors all five alternating cohorts on CPU 0. Each cohort uses
10,000 excluded warmup calls and 100 measured calls per implementation. All
100,000 warmup and 1,000 sample checksums agree. Source compilation, dynamic
installation and warmup are excluded and retained separately.

| Measurement | Result |
| --- | ---: |
| Native Go mean per million iterations | 0.932203 ms |
| JVM mean per million iterations | 0.748494 ms |
| JVM / native Go ratio of means | 0.802930 |
| Paired cohort ratios | 0.791206, 0.804772, 0.809854, 0.802908, 0.806193 |
| Descriptive paired-ratio 95% t interval | 0.794219–0.811754 |

Primary compilation logs show no JVM compilation/invalidation events or
spanning compilation tasks during any measured phase, using a 2 ms clock
alignment margin. The monitor observes no build/test interference. The first
half / second half sample-mean ratios range from 0.990121 to 1.009521. This
workload meets 1.02; other workloads receive no transferred score. JVM
allocation accounting is unavailable on the selected virtual-thread path, so
this record makes no JVM allocation claim.

Recompiling the exact original source paths of the preceding interface-pattern
timing produces the same entries for its static wrapper and all five dynamic
JARs. That workload's qualified preceding mean, 1.064227 times native Go,
remains a miss. This storage change supplies no measured improvement there.
Other preceding workload scores keep their own compiler and warmup scope.

## Reproduction and retained failures

The work directory is `/var/tmp/able-graal-linear-locals1`. Source revision 5
extends the preceding [published checkpoint](2026-10-31-graal-open-interface-patterns-source-manifest.json).
Its delta includes the local planner, return scan, positive/negative tests,
shared fixture/index and the new benchmark. The compiler is built with the
inherited closed source overlay and those frozen replacements.

The [source manifest](2026-10-31-graal-linear-local-versions-source-manifest.json)
links the source and evidence archives. They retain exact commands,
stdout/stderr, source hashes, candidate failures,
the four counterfactuals, reference differences, complete selected suite and
corpus reports, checksum reports and primary timing diagnostics. Full normative
review of 227 headings and the remaining 33 corpus nonpasses stay open.
