# Safe bound members and void callable ABI — 2026-10-29

Safe member access now captures ordinary bound method values after a nil-only
receiver guard. Capturing evaluates the receiver once and defers invocation;
later calls observe mutations to the captured object. Contextual generic
factory receivers and optional nominal literals use ordinary specialization.
First-class void callables share the Unit result carrier, including static
method adapters, partials, hash traversal and generator callbacks. No named
nominal/container fast paths are added.

Compiler: `6a070d632c442e0e0891d710b10fad3239d3fe0c16e18fa8282c2461165c1773`.
Reference: `57e24e26e49bf9cf35bdc4f7eae7acde8aaa0305ae72965c8aaa2a73e985a78b`.
Frozen-overlay, workspace and closed-source compiler builds agree. The closed
build records 6,369 paths, retaining two preceding deletions. The reference
binary, spec and canonical stdlib sources are unchanged.

The corrected full JVM short suite passes (544.903s package, 545.934s wall).
Full strict Go treewalker/bytecode packages pass (230.039s/229.961s package),
as does the checker. Those results precede the final JVM bridge correction;
all nine changed paths are confined to the JVM backend, shared fixtures remain
unchanged, and the reference rebuild reproduces its original hash. Corrected
vet and all 1,093 Unicode cases pass freshly.

The fresh full audit passes 391/426, executing each runnable case twice.
Every preceding source, oracle and status is preserved. Eleven compile errors,
ten unverified diagnostics, three output mismatches and eleven unverified
setup cases remain. All 227 numbered spec headings remain unreviewed in the
inventory. Fixture compatibility does not establish full normative coverage.

Twelve bound-member programs and two contextual factory programs pass on the
JVM in both static and runtime-defined form. Separate void callable tests cover
empty bodies, named/partial functions, arrays, fields, Future cancellation,
cleanup and invalid callback rejection. The shared dynamic exec fixture agrees
with both strict Go modes. Independent Go CLI probes pass all twenty-eight
runtime-defined cases and twelve of twenty-eight static cases. Eight static
cases, run in both modes, retain checker rejections around nullable callable
shapes; their exact sources and diagnostics are retained.

The first candidate regresses hash traversal, generators and dependent
workloads after normalizing callable void results incompletely. Its full suite,
336/426 matrix and three failed existing smokes remain recorded. Correcting
callback descriptors, Unit consumption, generic semantic-void matching and
Unit function control flow restores every preceding pass. No failed-candidate
timing is transferred to the corrected binary.

All sixty-four fresh compilation/checksum smokes pass, retaining the preceding
sixty-three workloads unchanged. They check 191 excluded warmup and 955 timed
checksums across the preceding/current JVM compilers and native Go. All 143
preceding input hashes are preserved; three new inputs bring the total to 146.
The new workload binds interface methods from runtime-defined present/nil
receivers, including void calls and shared receiver mutation. Native Go uses
matching interface method values and fallback closures. The independent
million-step checksum is 437508750000.

A corrected-binary diagnostic checks 10,000 excluded warmup and 1,000 timed
results across five cohorts. It remains unranked because validation runs
concurrently. Short smokes and this diagnostic do not establish the 1.02 limit.
The qualified timing attempt verifies all 146 inputs and canonical-library
manifests, then fails idle admission. Unrelated Go build/test and jobs processes
remain active during the 120-second admission window; the required quiet
interval remains sixty seconds. No timing starts, no monitor rule is relaxed,
and no unrelated process is suspended or terminated. The process observations
and monitor source are retained. No historical 56/60 score is transferred to
this compiler.

The root wrapper retains its dated performance-ledger mismatch. Full v12 and
universal warmed execution within 2% of native Go remain unmet. See
[design and next steps](../../design/graalvm-safe-bound-members.md), the evidence
directory with this basename, and its companion source manifest. Raw probes,
frozen sources, build closure and benchmark records remain under
`/var/tmp/able-graal-safe-bound-*` with hashes in that manifest.
