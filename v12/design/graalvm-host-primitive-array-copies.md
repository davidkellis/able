# Primitive host-array copies and byte-result ownership

The v12 host contract (§16.2) requires independent copies in both directions,
including nested arrays. The pipe profile from the preceding checkpoint names
unsigned host-array conversion as one substantial sampled location. Primitive
Array storage already uses the appropriate native JVM widths; widening storage
is not the problem. This work tests copy lowering and fixes a concrete Go
reference-runtime ownership defect exposed by the same shared regression.

## JVM candidate and proof

The candidate derives storage from the existing arrayLayout kernel contract.
Signed integers, bool and floating-point arrays have identical host/storage
representations and can use Arrays.copyOf. Copy-in uses the live size, excluding
spare capacity. Copy-out constructs the ordinary Array around a freshly copied
backing buffer. It never adopts the host's retained array.

Unsigned u8/u16/u32 have wider signed Java carriers. Copy-in restores the unsigned
value using the same width/mask rule as ordinary kernel loads. Copy-out reads
each host element once, writes a narrowed value into a fresh private buffer and
OR-reduces invalid high bits. An invalid aggregate throws the existing range
error before publishing an Array. This is equivalent to the per-element range
check: no user code, observable callbacks or allocations occur between reads,
the rejected partial result never escapes, and the diagnostic contains the type,
not an element index. Character arrays keep the scalar Unicode validator;
u64/128-bit, optional and nominal elements retain their existing conversion
machinery. Nested arrays continue recursive copying.

This is the language's strict core Array/host boundary and primitive storage
translation, not a nominal-container or benchmark-name rule. No Array growth,
capacity, indexing, native ABI, scheduler or user method selection changes.
No buffers are borrowed. General tasks continue to use virtual threads.

## Go result ownership defect

TestExecFixtures exposed that a host function could retain a returned []byte,
then mutate an Able Array after the return. An old fast path adopted that host
slice as owned storage. Reflected, typed and union-return fast paths had the same
assumption, including calls without an Interpreter tracking instance. Those
boundaries must use the existing copying U8-array constructor instead.

The regression mutates the host's slice after conversion and then mutates the
Able result, verifying isolation in both directions. The shared source exercises
width boundaries, unsigned upper halves, spare capacity, independently retained
results and nested copies in both Go modes/harnesses and the JVM. Ordinary
String/f64 slice paths already materialize copied element values. The existing
legacy able_borrowed_bytes input opt-in is unchanged by this result-copy fix;
it still needs review/removal or a real non-escape/read-only proof under §16.2.
A marker alone is not general ownership evidence.

## Evidence and rejected probes

All raw inputs, initial failures, compilers and results are retained under
/var/tmp/able-graal-host-array-p1qjry3t. The preceding sealed workspace is
able-graal-spawn-context-56acgjn4. Source5 corrects one missing closing bracket in
the new fixture oracle; every production and unit-test input matches source4.
The selected candidate is compiler4. The source4 unit runs remain scoped to their
identical production/test inputs; final fixture/corpus runs read source5.

The first internal candidate mistakenly treated char as only an unsigned 32-bit
integer. The corrected candidate explicitly preserves Unicode scalar validation.
The initial shared fixture had both the real byte-slice alias leak and an unrelated
missing closing bracket in its expected nested-Array output. Fixing the leak
exposed the oracle typo. The oracle is corrected to the specified nested format;
it is never weakened to accept the leaked byte value. All initial logs remain.

Fresh artifact comparison must show actual imported kernel reach before timing.
The channel application class graphs are unchanged; only the generated Host class
changes in the complete pipe application. The full input construction, OS pipe,
producer spawn/join, EOF drain, resource closure and checksum are still timed.
The comparator is independently written native Go, never Able-to-Go output.

The published validation/performance records state final selection, counts,
cohort/JIT review and memory/cleanup scopes. A compatibility tally is not full
normative v12 coverage. Retain the nine raw compile errors and ten default
unverified diagnostic cases separately, alongside the ten exact strict checks.
Some raw errors are correct rejections of legacy expectations; accepting duplicate
interface methods or unchecked ambiguous calls would contradict v12.

## Remaining work

Full v12 and the <=1.02 elapsed-time/native-Go gate remain open unless every
required acceptance condition is actually demonstrated. Continue normative
phase/oracle coverage, open/interface/native-free and consumer selection,
redefinition/foreign graphs and representative concurrent/IO applications.
Separate private construction/growth, validated host conversion, checksum-loop
and bounded-polling costs using the actual argument-specialized body. Preserve
withdrawn private Array/counter experiments and all normal-host cohorts.
General void-union coercion, inferred/top-level propagation and nil/void Error
implementation questions remain unchosen.

The candidate is selected after all five paired cohorts improve and all ten JVM
timed windows are JIT-clean. Final counts and timing values are in the published
records. This is a measured improvement, not completion of either acceptance gate.
