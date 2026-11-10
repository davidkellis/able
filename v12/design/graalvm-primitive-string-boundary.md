# Primitive String identity and stable non-nil guards

Date: 2026-10-26
Status: partial v12; full conformance and the native Go performance requirement remain open.

## Primitive representation boundary

Spec 4.2 and 6.12.1 define one primitive String identity for literals, canonical
text methods and the UTF-8 kernel bridges. The declaration named String in the
canonical able.text.string package now uses that identity. Its registered source
representation must have exactly bytes: Array u8 and len_bytes: i32. An imported
alias preserves the same primitive type. The historical spelling string is an
alias for String, as specified in 4.2. An unrelated user struct named String
retains normal nominal layout and cannot use primitive kernel bridges.

Construction stages fields through the common nominal initializer machinery,
then crosses this primitive boundary. Each initializer runs once in source order.
The declared byte count must match the array length, and the existing kernel
decoder validates UTF-8 and constructs an immutable native JVM String snapshot.
Invalid bytes or lengths produce catchable Able Errors. Earlier operands remain
valid across the validation branches and exception frames. Functional updates
evaluate explicit fields before spread sources, matching ordinary struct updates;
the final spread supplies missing fields. They construct another validated
snapshot. Reading the representation's bytes field returns a copy. Field
len_bytes has the canonical i32 type; existing no-import intrinsic count methods
still differ from the canonical methods' u64 signatures and need alignment.

This is a primitive String translation rule required by the language/kernel
boundary. Other nominal types, including user String structs and stdlib
containers, continue through the shared nominal translation rules.

## Conservative non-nil facts

Stable local/parameter reads narrow ?T to T after explicit identifier comparisons
with nil. Both operand orders, ==/!=, unary !, elsif conditions, else branches and
nested conditions are covered. Earlier arms contribute false conditions. Facts
are scoped during both scanning and emission; storage retains its original
carrier, and a proven read unboxes the current value. Lexical identities have
already been resolved before this analysis.

Any write discovered anywhere in the function, including nested closure writes
and destructuring, disables that binding's refinement. Captures and globals are
excluded. This intentionally leaves written bindings, general Boolean/truthiness,
short-circuit and loop flow analysis for later work. The canonical substring
implementation can now use its guarded optional length in arithmetic.

## Cross-runtime evidence and remaining gaps

Shared 06_12_31_stdlib_string_representation covers source constructors, imported
aliases, literal identity and the UTF-8 bridges. 08_12_non_nil_guards covers direct,
reversed, nested, elsif and negated guards, plus safe mutation/closure fallbacks.
Both pass strict checks in both Go interpreters. JVM tests additionally cover
source initializer effects, immutable bytes, functional updates, invalid
representations, lowercase string, unrelated nominal structs and rejection of
unsafe non-nil reads.

The exact immutable-byte probe exposes a Go reference defect: after constructing
a canonical String, mutating the input bytes and then its exposed bytes prints
z and q in both Go modes. The JVM prints a and a, matching explicit String
immutability. This stronger test is retained separately, not weakened into a
shared parity claim. A selective-import probe also records the existing String
method-visibility difference; the shared fixture imports the method names.
Exact sources and all reference results are retained under
/var/tmp/able-graal-string-boundary-reference-probe. The parser still rejects
an unspaced `elsif value<0` probe; its original source and diagnostic remain.

Selected-cache repeated corpus: 206/332 (100 compile errors, six output
mismatches, ten diagnostic and ten setup cases unverified). Frozen canonical
corpus: 214/332 (93 compile errors, five mismatches, ten diagnostic and ten setup
cases unverified). All 330 previous fixture inputs and every previous pass remain.
Canonical new passes include string/char escapes, interpolation, string helpers,
package resolution and both new fixtures. No spec text changed; SHA-256 remains
d0b3be60690c8cbacde3ee00cb7707bdb0110f468efa968e418aee737c3e1b67. All 227 numbered
headings still need complete normative coverage review. Indexed assignment's
5.3/14.1.1 result-policy decision remains pending; this work does not decide it.

No canonical stdlib files, selected-cache files or frozen dependency snapshots
changed. The new source-backed benchmark explicitly uses the existing frozen
canonical UTF-8 input and isolated ABLE_HOME; old rows retain their dependency
inputs. All earlier checkpoints and evidence remain immutable.

## Validation, reproducibility and process lessons

JVM short suite: 42.763s; disabled-remainder control: 46.399s. Full Go tree and
bytecode commands pass in 89.089s and 95.926s. Both strict
shared-fixture checks and vet pass. The root wrapper validates 332 seeded entries
and then stops at its existing evidence-ledger assertion before the Go suites.
No gate was weakened. Implementation and test modules remain below 1,000 lines.

The first default-cache build linked stale parser objects and failed the full
JVM suite. Its binary, failures and corpus regressions are preserved. Refreshing
the default parser cache with go test -a ./pkg/parser produces exactly the same
compiler hash as the project-cache build. Use the instructed project GOCACHE and
force parser relinking after generated grammar changes. Independent production
and control rebuilds match. Five compilations of seven selected programs each
produce one Program.class image. All 34 preceding benchmark Program.class images
match the preceding compiler.

The first code-comparison workspace put programs with imports beside unrelated
sources, causing duplicate-interface diagnostics. Those inputs/results remain;
final comparison/profile programs use one directory each and source-root-only
loading. Every current/control row must compile; only the new row's preceding
compiler is unsupported. Build controls before comparison. Inspect real paths
with rg --files and bound tool output instead of guessing filenames or dumping
large reports.

An outcome experiment initially used the method-context native source directory
instead of that row's exact frozen outcome-bootstrap control. Both raw experiments
remain. Only that input was corrected and rerun, without concurrent checks or
sample filtering. All final 34 preceding native source hash sets match the previous
checkpoint. The original executed driver and corrected replay driver are retained.

Compiler: /var/tmp/ablegraal-v12-string-boundary-final-verified.
SHA-256: c2696288c1636f3a1d484d6906f44883f3ca37185d94d6902be7531246520315.
Snapshot: /var/tmp/able-graal-string-boundary-final-source.
Evidence prefix: v12/docs/perf-baselines/2026-10-26-graal-string-boundary-.

## Warmed performance and next work

Five alternating cohorts retain fifty warmups and ten samples each. All 34,750
warmup and 6,950 timed checksums match. The new primitive_string_source row runs
the actual canonical constructor, mutates its original byte array and round-trips
the immutable String through the UTF-8 bridge. Seven counts pass independently
on JVM and native Go. The native helper, string/byte conversions inline without
heap escapes. The preceding JVM cannot compile this row; unsupported is not a pass.

15/35 meet 1.02; 20 miss. The new String row is 3.580245x Go. The complete
scorecard retains every miss. Current/preceding JVM ratios above 1.02:
spawn_yield 1.067299x, method_result_context 1.033023x. Their Program.class
images are unchanged; the measured regressions remain in the record. Sixteen
diagnostic traces show no timed Able compilation/inlining events. First-sample
jumps above 3x: 0. JVM allocation counters are unavailable, so no JVM
zero-allocation claim is made.

Profile UTF-8 validation/copying and checked primitive arithmetic/carriers against
native controls. Complete non-nil flow, method visibility/count types, immutable
String reference parity, remaining generic/protocol contexts, outcomes, full
concurrency, dynamic ABI, host/IO and tooling. The canonical numeric and collection
fixtures still expose general operator/receiver contexts; IO needs its kernel
handle representation. Do not introduce named-container lowering shortcuts.
Full v12 and every-row <=1.02 remain joint completion requirements. Neither is met.
