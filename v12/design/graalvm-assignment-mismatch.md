# Returned open-field assignment mismatches

Date: 2026-11-04
Status: selected for open fields; full v12 and universal 1.02x remain open

The v12 §5.3 assignment contract distinguishes a returned mismatch Error from an
exception raised while evaluating an operand. Open nominal field setters now
return a diagnostic Error when the value cannot satisfy the actual field type.
They stage conversion before the native store, so aliases retain the previous
value after failure. Successful writes still return the converted assigned
value, including nil, false and an Error accepted by the field contract.

The semantic projector has separate ordinary and assignment entry contracts.
Ordinary argument/return/use projections retain raised errors. The assignment
projector throws an internal, stackless AssignmentMismatch marker only for its
own failed type test. The producer-owned field setter catches that marker and
packs a falsy Able Error with the original diagnostic. Contextual integer
adoption has a similarly narrow adapter: its pure constant range check has no
guest calls. No general Raised or KernelFailure catch was added around operands.
RHS/receiver evaluation and implicit Future observation keep their raised Error,
identity and payload. Missing fields and invalid receivers keep their existing
location errors. !void field conversions retain accepted Error values.

Both Go interpreter field-write paths now convert only their existing
patternMismatchError into a returned ErrorValue. The bytecode positional member
cache follows the same rule. Future or operator exceptions still escape through
the original exception channel. Shared nominal translation handles private,
generic and positional fields; there is no named-container specialization or
interpreter bridge in the JVM path.

## Verification

The new shared fixture 05_03_dynamic_field_assignment_failures exercises returned
mismatch handling, unchanged aliases, RHS-before-receiver effects and converted
success values. JVM controls additionally cover numeric range/narrowing, actual
RHS and receiver exceptions, original task Errors and mutable payload identity,
invocation-boundary errors, generic/positional fields and existing completion
contracts. Direct Go tests exercise named/generic/positional storage and repeated
bytecode member-cache use. The preceding compiler fails the exact shared source
with a raised open-value conversion error; the selected compiler completes.

Full JVM: 1282 roots, 2900 passing terminal tests and two skips, maximum 26.68s.
Both full strict Go modes: 3226 passing terminal tests and three skips each;
maxima 43.00s / 28.21s. Frontends pass all 828 terminal tests, including 473
checker tests. Fifty affected native Go compiler tests pass; the full prior
compiler audit and its four known failures were not repeated. Vet passes.

Corpus: 481/500; the same nine compilation failures and ten diagnostic cases
remain. All 227 numbered normative reviews remain incomplete. All 125 short
checksum workloads pass, preserving all 326 preceding input hashes; four new
mismatch-benchmark inputs bring that scope to 330. Short timings are unranked.
The root wrapper still fails three historical spec fingerprints. No historical
measurement/source snapshot was rebased, and no spec/parser/AST, canonical stdlib
or frozen workspace source was changed.

Compiler dd21dc7fbabfb0d78b4eeda6b14b58c684acc37bd721cd0974d0cbd72eee8562
reproduces byte-for-byte from cold frozen sources. The 5543-file source scope now
also retains module manifests, embedded kernel, interpreter testdata and parser
C/header inputs omitted from the preceding inventory. All live/frozen hashes,
formatting and changed-code size checks pass. Original driver mistakes, invalid
local-struct test drafts and the corrected runs remain separately recorded.
Two parent-group durations were initially mistaken for leaf overruns; correcting
ancestry shows every individual test below a minute. Their unnecessary replays
also pass and remain separate from the full-suite count.

## Measurements and limits

On the selected compiler, open pending-Future polling qualifies at 0.280802x
native Go, and repeated failed field assignments plus successful increments
qualify at 0.203691x. All five cohort ratios and descriptive upper intervals meet
1.02 for those two rows, with compiled guest methods before timing and no JIT
activity crossing their phases. The independent Go mismatch control implements
the same checked field conversion, returned failure and unchanged counter.

Three other windows remain unqualified: field writes average 0.145923x but two
phases overlap ForkJoinPool.runWorker compilation; result propagation averages
0.705780x but has 6.556996x and 1.126546x cohort misses and a 5.130440x interval
upper bound; wrapped await averages 0.605655x but one phase contains harness
PrintStream/ByteBuffer/BufferedWriter compilation and invalidation. All five
valid windows and all cohorts remain, with 22/25 clean phases. Every one of the
2452500 excluded warmup and 203000 sample payloads matches. Normal host activity
is permitted; no quiet-host admission or resampling was used. No causal speedup
is claimed from variation between checkpoints. Earlier qualifications do not
transfer to this compiler.

## Remaining assignment work

Known-layout field writes inside runtime source still use ordinary checked
projection in some refutable cases. The retained known-field program prints
raised and 7 on the selected JVM, while both Go modes print returned and 7.
Returning an Error from the open field boundary does not resolve every checked
assignment context or change ordinary invocation/cast failures.

An isolated broad variant routes all dynamic known-field writes through the
open boundary. It fixes the mismatch but regresses a valid empty-array field
assignment; the unchanged control also checks a context-inferred lambda and
passes. A refined variant retains direct stores for provably compatible values
and passes its focused tests. Neither variant is selected. Known-layout
conversion order, preserved operand prefixes, Future observation and contextual
inference need dedicated staged lowering and complete validation before a
broader change is safe. Keep this concrete semantic gap separate from the still
unresolved language questions about qualified dynamic package headers, wider
void unions, inferred/top-level propagation and nil/void implementing Error.

Next work also includes contextual/open/generic inference, the unresolved corpus
and normative review, repeated-eval ownership/reuse, and qualified native
concurrent/IO/application workloads. Full v12 conformance and universal 1.02x
remain unestablished.

After all checkpoint processes stopped, removed 2.68 GiB apparent (2.74 GiB
allocated) of private rebuildable Go/cold/extern/temp files. The observed filesystem
free delta was 0.41 GiB amid unrelated activity; it is not a direct reclaim
estimate. Sources, compilers, testmains, failed drafts, runtime classes and raw
measurement evidence remain. The hashed cleanup inventory is retained.

Validation: ../docs/graal-assignment-mismatch-2026-11-04.json.
Measurements: ../docs/perf-baselines/2026-11-04-graal-assignment-mismatch.md.
Raw evidence: /var/tmp/able-graal-assignment-failures-eu0ymqjo.
Use fresh scratch and caches for the next checkpoint; keep this evidence sealed.
