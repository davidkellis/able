# Indexed assignments and returned projection outcomes

Date: 2026-11-04
Status: selected; full v12 and universal warmed 1.02x remain open

Simple assignment through an open indexed receiver now compiles. Previously,
runtime source containing values[0] = value could fail during compilation because
the consumer had no static Index implementation. The compiler now invokes the
producer-owned indexed capability, using the same checked nominal translation
as existing open reads and updates. No named container or benchmark branch was
added. Native arrays remain a language/kernel boundary.

Known native arrays, scalar-replaced arrays and source IndexMut implementations
also stage refutable RHS conversion before evaluating the address or storing.
A mismatch returns a diagnostic Error and leaves the destination unchanged.
Successful assignment returns the converted value; a setter failure returns the
original Error, preserving payload identity. Array.set still returns actual void
on success. Ordinary argument, key, cast and return failures keep their existing
raised channel. RHS, receiver, key, task and setter exceptions are not caught as
assignment mismatches.

The open path evaluates RHS, receiver and key once in order. It retains a raw
Future RHS until the actual destination contract is known, allowing receiver
evaluation to release that task. Required value observation then occurs at the
producer boundary. Assignment results use the existing outcome marker, so ! and
or inspect the assignment result without observing a successfully stored Future.
Known destinations keep conversion-before-address order. Operand returns keep
their control transfer without emitting unreachable JVM instructions.

Array RHS scanning now supplies the element context to empty arrays and
unannotated lambdas. Checked storage and logical results share the staged value;
the success path retains setter failures instead of replacing them with the RHS.
Dynamic protocol selection uses the declared value contract to find IndexMut,
then checks the actual value at execution time. Getter/setter agreement and the
required !void setter return remain enforced.

Both Go modes return their existing setter-conversion mismatch as an Error.
Bytecode pre-location conversion now has a forward failure target: it leaves
the diagnostic on the operand stack and skips address evaluation and the store.
Full strict fixture runs exercise the new shared source. Remaining direct array
reference fallbacks, compound binding/nominal operators and declaration/inference
contexts still need broader coverage; this is not complete assignment parity.

## Avoiding internal exception construction

Checked conversion now requests an Outcome-returning semantic projector.
Structural mismatch constructs the returned diagnostic directly. Ordinary raised
projection and the existing nominal marker path remain separate. Contextual
integer adoption retains its narrow internal marker adapter; conversions into
void-containing unions retain their pre-existing policy. No broad exception
catch was added around a source operand or Future observation.

Accepted widths and alternatives share one success-packing block. The i64 checked
projector decreases from 437 to 293 bytecode bytes. This is a code-size result,
not proof of a normal execution speedup. The repeated-exception path is absent
from checked structural projection; literal adoption and existing open nominal
field setters can still use internal exceptions.

Default JFR profiling records more than 409 million Throwable constructions on
the intermediate marker-based indexed workload, versus at most 78 recorded
startup/installation exceptions with direct outcomes. Its 1000 diagnostic sample
checksums all match on each build. The selected build averages about 24.7us in
that separate recording, versus 1000.7us with the marker version. Instrumentation
changes execution materially; these runs do not qualify native-Go performance.
Allocation samples are estimates and virtual ThreadMXBean counters are -1.
The selected recording still contains an allocation sample; no zero-allocation
claim is made.

## Validation

Compiler dd6f4df6c01f8701f19dc7a9314cfbb7dd2f49322cb41f72695cf916c06af3af
matches its cold frozen rebuild byte-for-byte. All 5570 live/frozen inputs match.
Full JVM: 1293 passing roots, 2951 terminal passes and two skips; maximum terminal
duration 25.02s. Both full strict Go modes pass 3244 terminal tests with three
skips each; maxima 46.88s and 47.34s. Frontend/driver/dynamic-package tests pass
835 terminal tests, including all 473 checker tests, with one skip. Fifty affected
native Go compiler tests and scoped vet pass. Individual tests remain below a
minute; terminal counting excludes every ancestor of nested tests.

Corpus: 483/502. All preceding 501 sources, oracles and statuses are unchanged;
nine compile failures and ten diagnostic cases remain. The 227 numbered normative
reviews remain incomplete. All 128 checksum workloads pass. The preceding 334
benchmark inputs are unchanged; four new indexed inputs and three unchanged
propagation inputs bring the common inventory to 341. The latter already had
hashes in earlier timing plans but were missing from the common source/checksum
inventory. They are now frozen and receive a short checksum row. Earlier evidence
was not rebased. Short timings remain unranked.

Two old JVM test oracles expected compound storage-conversion failures to reach
rescue. They now use or, matching §§5.3 and 14.1.1; arithmetic overflow still
raises. A separate ignored-error case verifies that leaving a returned mismatch
unhandled does not invoke rescue or change storage. Original failing runs and
sources remain. Intermediate compiler validation stopped when superseded; its
partial logs do not count as a completed passing suite.

The root wrapper retains three historical spec fingerprint failures. The prior
full native Go compiler audit and its four known failures were not repeated;
the affected tests pass. No spec, AST, parser, canonical stdlib, archived stdlib
or frozen v10/v11 source changed. Superseded builds, failed setup/test outputs,
profiles and all timing windows remain.

## Performance and remaining work

Four of seven primary windows qualify on the selected compiler: open field
writes 0.233813x Go, open returned mismatches 0.255121x, Future polling 0.460810x
and wrapped await 0.768577x. All five cohorts and descriptive upper intervals meet
1.02 for those rows. Checked field/local stores average 0.674318x but retain a
cohort/interval miss. Result propagation averages 1.873948x and misses the target.
The indexed window averages 2.003981x and all five cohorts miss. All 35 selected
primary sample phases have earlier Graal-compiled guest methods and are JIT-clean.

An additional matched indexed comparison measures this same compiler at
1.019409x Go, but retains a 1.073880x cohort and a 1.060672 interval upper bound.
The earlier 2.003981x window remains. The isolated primitive-kind guard averages
1.010778x Go and 0.991534x the selected compiler, but its paired interval crosses
1 and it also misses the native cohort/interval gates. Focused controls pass;
the guard is deliberately unselected. No normal compiler speedup is established.

The initial indexed Go control returned a generic boxed success value and was
not used as the final native baseline. The corrected control returns i64 and
builds bounds diagnostics lazily; Go can inline its checked assignment. Both
controls and all samples remain. This strengthens the native reference rather
than changing the Able workload. Normal host activity is allowed without a
quiet-host admission gate. Different campaign affinities are explicit; ratios
between campaigns do not establish a causal compiler improvement.

Next work is to profile the remaining indexed transport and short propagation
costs against matched native callers, then extend current-compiler qualification
to the other workloads and concurrent/IO applications. Complete remaining
compound/declaration contexts, contextual spawn/Apply/generic inference, dynamic
generic exports, repeated-eval ownership/reuse and normative review. General
union-with-void coercion, inferred/top-level propagation, nil/void implementing
Error and qualified dynamic headers remain open language questions.

Validation: ../docs/graal-indexed-assignment-stores-2026-11-04.json.
Measurements: ../docs/perf-baselines/2026-11-04-graal-indexed-assignment-stores.md.
Raw evidence: /var/tmp/able-graal-indexed-stores-d_rzs3t6.

After all checkpoint jobs stopped, removed 4.79 GiB apparent (4.93 GiB
allocated) of private Go/cold/extern caches and scratch. The observed filesystem
free delta was 0.78 GiB amid other activity; that delta is not the reclaim
estimate. Sources, compilers, testmains, retained failure outputs, profiles,
runtime classes and every timing window remain. The hashed cleanup inventory
is retained. Use fresh scratch/caches next time and leave this evidence sealed.
