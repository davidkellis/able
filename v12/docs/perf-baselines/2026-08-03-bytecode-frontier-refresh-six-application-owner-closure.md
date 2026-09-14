# Bytecode frontier refresh and six-application owner closure

Date: 2026-08-03

Decision: retain no production compiler, runtime, interpreter, bytecode VM,
canonical-stdlib, language, benchmark, dependency, frozen-workspace, or WASM
change.

Fresh current-artifact timing leaves bytecode as the only unmet performance
mission. Repeated CPU and allocation profiles across six unlike sustained
misses expose only aggregate dispatch and an already-closed stack-carrier
parent in common. No new exact general owner clears the implementation gate,
so no A/B prototype was started.

The machine-readable companion is
`2026-08-03-bytecode-frontier-refresh-six-application-owner-closure.json`.

## Measurement contract

All promoted paired work used CPU 15, one logical CPU, Go 1.26.5,
Python 3.14, Ruby 4.0, the canonical 70-file external stdlib tree, disk-backed
`/var/tmp`, and public output verifiers. The user explicitly directed this
active workstation to ignore busy-CPU availability, so no quiet-host gate was
used. Noise control instead came from serialization, fixed affinity, five-run
means, two Able cohorts, and repeated profiles.

Every Able/profile process ran behind a 3 GiB cgroup memory ceiling with
`GOMEMLIMIT=2GiB` and `GOGC=50`. Large artifacts remained under `/var/tmp`.
No memory-limit event occurred.

The first Python/Ruby refresh used CPUs 8, 1, 10, and 11. It completed 660
verified processes but was not paired with the later CPU-15 Able cohort, so it
is retained only as unpaired noise/provenance evidence. The final comparison
uses a fresh CPU-15 reference cohort. One nondeterministic Monte Carlo Python
sample failed its public range verifier; the complete five-sample row was
rejected and replaced by a fresh five-of-five verified row.

The ordinary timing inventory is:

- 660 verified Able processes across two five-run, 66-application cohorts;
- 660 verified unpaired Python/Ruby processes;
- 665 attempted CPU-15 Python/Ruby processes, yielding 660 promoted
  references after the complete Monte Carlo replacement; and
- 1,980 accepted timing observations from 1,985 ordinary attempts. The
  durable scorecard uses the 660 CPU-15 references and both 330-process Able
  cohorts; the earlier unpaired references are retained only in this summary.

The final reference, second Able cohort, and first Able cohort are preserved
as:

- `2026-08-03-bytecode-frontier-refresh-python-ruby-references.json`;
- `2026-08-03-bytecode-frontier-refresh-scorecard.{json,md}`; and
- `2026-08-03-bytecode-frontier-refresh-cohort-a.json`.

## Refreshed frontier

All 66 final Able rows completed five of five runs with five successful public
verifications, zero timeouts, and zero failures. Four applications meet both
the Python and Ruby `1.052632x` gates:

| Application | Able mean | Able/Python | Able/Ruby |
| --- | ---: | ---: | ---: |
| Fib | 0.224 s | 0.0417x | 0.0532x |
| Matrix Multiply | 0.850 s | 0.2694x | 0.2857x |
| JSON | 0.788 s | 0.3034x | 0.4723x |
| Pi Digits | 2.506 s | 0.6263x | 0.2506x |

The other 62 rows miss at least one target. Using an empirical Able
end-to-end mean below 0.200 seconds as the process floor classifies only
Future Await Race (0.142 seconds) as floor-dominated. The remaining frontier
contains 61 sustained misses.

The largest absolute target-excess rows are K-Nucleotide, Sudoku Masks,
TapeLang Alphabet, QuickSort, Binary Trees, N-Body, Fixed Width 128, Policy
Record Dispatch, Binary Event Log, and Wide Integer Records. Their gaps are
not launch-floor artifacts.

## Six unlike sustained profiles

Two verified CPU and two verified sampled-allocation processes were collected
for each selected application. One initial K-Nucleotide allocation process hit
the 59-second cap and was rejected; a complete verified replacement used the
90-second benchmark cap. Thus 24 profiles were promoted from 25 attempts.

| Application | Family | Able mean | Cohort delta | CPU samples |
| --- | --- | ---: | ---: | ---: |
| K-Nucleotide | text/map/String/integer | 44.722 s | 3.83% | 94.48 s |
| Sudoku Masks | search/bitwise/Array | 25.658 s | 3.42% | 52.97 s |
| TapeLang Alphabet | state/member/Array | 21.572 s | 2.72% | 51.78 s |
| Binary Trees | recursion/nominal/concurrency | 11.964 s | 1.36% | 26.96 s |
| N-Body | float/Array/member | 9.218 s | 2.82% | 18.76 s |
| Policy Record Dispatch | regex/policy/nominal/Array | 7.754 s | 1.98% | 15.62 s |

The complete merged CPU, allocation, and line-attribution reports are under
`2026-08-03-bytecode-frontier-refresh-profiles/`.

## Exact CPU intersection

Only three exact symbols reach at least 1% flat CPU in every selected
application:

| Symbol | K | Sudoku | Tape | Trees | N-Body | Policy | Disposition |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| `runResumable` | 7.90% | 13.72% | 9.39% | 4.71% | 7.30% | 12.48% | aggregate opcode dispatcher |
| `execCallOpcode` | 1.67% | 3.02% | 1.70% | 1.08% | 1.87% | 1.15% | aggregate call-kind switch |
| `appendSlotStackValueChecked` | 1.22% | 2.98% | 1.64% | 1.11% | 3.36% | 3.07% | closed stack-carrier parent |

`execCallOpcode` does not contain one common call mechanism. Its dominant
children split among call-name/member work in K-Nucleotide, Array get in
Sudoku, member/Array-slot work in TapeLang, self and fused self-sub calls in
Binary Trees, member/Array work in N-Body, and Array-slot/name work in Policy.
Changing the parent switch would be another broad dispatcher experiment.

The line-level carrier profiles also reproduce the prior closure:

- K-Nucleotide is led by boxed integer snapshot work plus raw integer and
  ordinary values.
- Sudoku mixes ordinary integer/struct values, general snapshots, and native
  `i32` sidecars.
- TapeLang and Policy mix ordinary/nominal values with general snapshots.
- Binary Trees transports nominal values under goroutine-backed execution.
- N-Body is dominated by stable float snapshots.

The helper must distinguish those ownership and aliasing shapes. Earlier
general ordering/carrier variants already failed broad wall-time guards, and
the current evidence supplies no new ownership rule that invalidates that
decision.

## Allocation intersection

There is no exact allocation site at or above 1% sampled space in all six
profiles. Dominant owners differ:

- K-Nucleotide: positional values, String host results, and integer boxing;
- Sudoku and TapeLang: process initialization dominates their small totals,
  followed by parsing/lowering and nominal work;
- Binary Trees: callee environments, environment mutexes, and nominal nodes;
- N-Body: float stack snapshots, float materialization, and normalized float
  slots; and
- Policy: Array capacity/storage, positional values, lowering, parsing, and
  String/Array host work.

The initialization small-integer cache appears in every whole-process
allocation profile but is below 1% in Binary Trees and is not sustained
application work. GC is therefore a symptom of different allocation owners,
not a shared candidate.

## Admission and verification

No exact open VM/runtime mechanism is material in all six applications:

- `runResumable` and `execCallOpcode` are aggregate parents;
- `appendSlotStackValueChecked` is a previously rejected carrier family with
  different required value shapes;
- allocation ownership does not intersect; and
- named-container, non-primitive nominal, benchmark-specific, broad
  execution-context, interpreter-ballast, and WASM routes remain excluded.

The correct retained result is documentation and refreshed evidence only. The
checked external scoreboard now uses one current 66-row compiled source and
one current 66-row bytecode source.

## Next recommendation

Run a release-disabled opcode-transition and statically closed-basic-block
census across these six sustained applications before reopening quickening or
a native hot tier.

Why: conventional profiles now stop at aggregate dispatcher and closed
carrier parents. The next evidence must resolve that aggregate into repeated
instruction transitions rather than guess at another representation change.

What it entails: count dynamic opcode pairs and statically typed closed
blocks, correlate their reach with sampled dispatcher CPU and target excess,
and admit one general VM mechanism only if the same transition or block shape
is material in at least three unlike applications. The instrumentation must
be opt-in and absent from normal execution.

Why it matters: bytecode remains the sole unmet performance mission, but its
large gaps will not be closed by another one-percent helper tweak. This census
is the narrowest evidence needed to decide whether a general dispatch-region
mechanism can remove meaningful work without crossing compiled/interpreted
boundaries, overfitting a benchmark, or reopening a rejected broad VM rewrite.
Do not begin WASM work.
