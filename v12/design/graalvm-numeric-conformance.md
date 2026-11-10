# JVM numeric lowering and conformance inventory

Date: 2026-10-23
Status: partial v12 implementation; completion gates remain open

The maintainer requires full v12 behavior and warmed execution time at most
1.02 times equivalent native Go time for every representative workload.
Neither requirement is established by this tranche.

## Primitive representation

The JVM assembler now supports native float and double constants, descriptors,
operand stacks, locals, loads/stores, returns, arithmetic, conversions, and
verification frames. Fields, primitive backing arrays, scalarized local arrays,
capture cells, function interfaces, outcomes, and union boxing preserve these
carriers. Floating operations use JVM instructions; IEEE comparisons explicitly
select the NaN result required by the source operator. Division checks positive
and negative zero and raises Able DivisionByZeroError. Integer `/` produces
f64, as required by section 6.3.2. Checked float-to-integer casts truncate toward
zero and reject non-finite/out-of-range values.

Fixed integers through 64 bits retain their width and signedness separately
from the primitive long carrier. Unsuffixed literals default to i32. Explicit
annotations, arguments, returns, and array literals provide literal context;
locked suffixes retain their type. Arithmetic checks the resulting width,
comparison preserves unsigned ordering, and shifts check the left operand's
width. Wrapping, saturating, and checked methods preserve the concrete integer
type and require matching argument types. Integer-to-integer `as` follows the
specified bit-pattern wrapping/truncation rule; it is distinct from checked
float-to-integer conversion. Large unsigned values preserve all carrier bits.

Numerics.java contains general primitive helpers. It is embedded in generated
artifacts and participates in the existing runtime-helper source/toolchain
cache key and integrity checks. No named container or benchmark receives a
special lowering rule. Float display uses the shortest JVM decimal converted
to plain notation; exact cross-host shortest-decimal agreement for every IEEE
value remains unverified.

## Correctness repairs exposed by the work

- Boolean comparison branch diamonds retain outer operand-stack entries.
- Arithmetic scratch locals initialize at function entry. Initializing them
  inside a branch produced invalid loop/join stack maps in the shared FizzBuzz
  fixture. The same planning covers float compound-assignment scratch slots.
- Rescue translates JVM ArithmeticException from exact primitive operations
  into the Able OverflowError payload. This includes arithmetic performed in
  called functions. Source-aware uncaught diagnostics remain incomplete.
- Prototype fixtures which intended i64 counters/arrays now state that type;
  they no longer depend on the prototype's incorrect i64 literal default.

Dynamic publication now reads an explicit Able ABI table from the generated
JAR. An i8/u64 method cannot masquerade as i64 merely because all use the JVM
long descriptor. Incompatible redefinitions invalidate existing call sites
with a recoverable error; a later compatible definition restores them. Only
public entry-package functions are published, excluding generated helpers.
Metadata checks occur during publication, so stable hot calls keep their exact
direct targets. The current future/spawn ABI similarly rejects unsupported
non-i64 integer signatures instead of silently reinterpreting their values.

Local-array selection now uses comparisons for small arrays, switch dispatch
for wider arrays, and packed bits for 16–64 booleans. See
`graalvm-local-array-scalar-replacement.md` and the separate rejected/pilot/final
records. Wider numeric, boolean, and reference kernels exercise these general
rules; improvements do not satisfy the 1.02 native Go limit.

## Executable inventory

`v12/graal/check_conformance.py` runs every existing exec fixture and compares
stdout, stderr, and exit status. It retains compile failures, verifier/runtime
failures, unavailable diagnostic verification, and unverified multi-module
setup separately. An unsupported compiler rejection never satisfies a negative
typechecking fixture. A compile-only run never satisfies execution coverage.

The report inventories all 227 numbered headings in the current full spec and
links the existing coverage index's related fixtures. Every heading remains
unreviewed: passing some related examples does not prove the whole section.
The full-spec gate is explicitly false. Compiler/spec/source hashes and raw
outputs make the report reproducible. Existing corpus coverage is itself a
necessary subset of full v12, not a sufficient completion criterion.

The initial inventory passed 13/286 fixtures. After the numeric and verifier
changes it passes 40/286; remaining rows include 223 compile failures, 12
observable-output/diagnostic mismatches, 10 unverified diagnostic cases, and
one unverified setup case. These are completion failures, not exclusions.
Raw evidence lives under `v12/docs/perf-baselines/` with the numeric-conformance
prefix. No shared fixture expectation was weakened.

## Known limits and next work

Primitive coverage still lacks i128/u128, full integer promotion into 128 bits,
typed non-i64 DivMod results, unsigned-64 Euclidean division/exponentiation,
general numeric widening/context propagation, primitive interface dictionaries,
and complete display/diagnostic parity. Unsupported typed DivMod operations
are rejected rather than silently returning fields with i64 semantics.
Collection/string/range APIs still expose some prototype i64 widths where
the spec requires other types; adding primitive widths does not fix those APIs.

Truthiness and operand-returning logic, assignment values, broader control-flow
joins, dynamic values and non-i64 import shapes, nominal interchange across
loaders, full concurrency, canonical stdlib/kernel/IO, host interop, and test
tooling remain incomplete. Rescues nested below outer operand-stack values
also need a general spill/restoration audit; a JVM handler discards that stack.

The Go compiler comparison for the Error-interface source is explicitly skipped:
the current native compiler omits the Euclidean-division error message. The
Graal expected-output case still runs, and division/overflow behavior has
additional independent numeric tests. Do not interpret this unavailable oracle
as passing parity. The repository wrapper still fails its inherited historical
static-boundary frontier hash check; do not rewrite evidence to clear it.

Next select reproduced failures from the corpus and build a typed/contextual
lowering pass rather than scattering ad hoc widening through emitters. Numeric
range, bit-pattern casts, and alternative arithmetic are separate contracts;
read their full normative sections and assert each independently. Keep cold
compiler/JIT costs and warmed throughput separate, and retain all missed
performance rows when expanding the workload corpus.
