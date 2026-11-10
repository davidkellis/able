# Converted assignment values

The maintainer selected the value after required assignment conversions. In
`x: i64 := 0; r := (x = 13_i32)`, both x and r are i64. The source literal
remains explicitly i32. Sections 5.3, 6.1.1 and 14.1.1 now state this rule.
Destructuring still returns the original aggregate; each destination may convert
its own bound value. Indexed setter failures preserve the original Error.

This supersedes the numeric question in the shared-storage and location-value
notes. Earlier checks under spec `6c9e40e3fabd3f5e6fdc568039c8e8c7dada99f7551792645c6765f6451dbe41`
remain historical. Current spec is
`ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.

## Runtime and lowering

Go environments retain resolved annotations on explicitly typed lexical
bindings. Lookup follows the actual binding owner, so an unannotated shadow
hides its parent's annotation. Environment reuse clears those annotations.
Declarations, plain reassignment, parameters, typed loop patterns and captured
writes use the shared semantic coercer. Generic type arguments are resolved in
the call environment before retaining the annotation.

Assignment conversion expands nullable, Result and nominal union alternatives,
prefers an exact alternative, and applies an unambiguous widening or interface
view conversion. Runtime values retain their concrete payloads. Merely matching
a wider numeric guard does not establish the stored width.

Bytecode lowering retains annotations by lexical slot. Proven identity
primitive stores keep their existing specialized instructions; other writes
perform the conversion and return its result. Checked field/index conversions
use ConvertAssignment before receiver/key evaluation. Runtime field and method
signatures also guard unchecked writes. The same nominal rules handle generic
fields and IndexMut arguments; no named-container fast path is added.

The JVM returns the converted logical payload and retains captured interface
views. Composite sources convert their possible payloads before returning.
Destructuring commits convert into existing bindings while the expression keeps
its original subject. Refutable simple typed assignments return the converted
binding on success and their mismatch Error on failure. The checker retains
declared assignment contracts separately from flow facts, so a serial write
from an integer back to a String still uses the original union annotation.
Clones, shadows, parameters and captured writes follow the actual binding owner.

## Verification

The selected compiler is
`b03b26486a04a41565796af89aa3b7b7d4bf278bb78b8b5cde79d84db227953b`;
the reference is
`6f1f1ef32a1eb0994e6bf77f504c0f4a41e74a26757084b1f66dfc838aa4f71c`.
Both reproduce from closed overlays. The preceding location compiler and
reference also reproduce after masking 25 later Go files in their replay
layout. No historical score transfers to the selected compiler.

Both full strict Go interpreter suites pass (209.952s/208.642s), full JVM short
passes (483.380s), and the complete runtime/checker/parser/AST packages and
scoped vet pass. Focused short AOT Result/destructuring controls pass (2.410s).
The existing runtime annotation race check passes (1.020s); its runtime inputs
are unchanged. All changed Go files remain below 1,000 lines.

Fresh compatibility is 412/445: nine compilation errors, three output
mismatches, ten diagnostic cases and eleven setup cases remain. Every one of
the preceding Result checkpoint's 442 source inventories, expected outputs and
statuses is unchanged. The three added shared-storage, location-value and
conversion fixtures pass. All 227 normative headings still require complete
review; this matrix is compatibility evidence, not full specification proof.

Fourteen isolated programs pass all three runtimes (14 JVM and 28 strict Go
executions). They distinguish actual numeric widths with narrow-first guards,
exercise an arithmetic boundary, preserve interface views and identity, and
cover typed guards separately from destination conversions. Direct Go tests
also inspect integer suffixes. The shared conversion fixture has 41 output
lines. Destructuring controls retain the original aggregate.

All 73 checksum workloads pass with 179 unchanged benchmark inputs: 146
excluded warmup and 730 sample checksums. These small smoke windows establish
neither steady execution nor the 1.02 performance limit. A copied plan retained
an old compiler digest; the original and correction audit are retained. Every
smoke report independently identifies the actual selected compiler.

The root wrapper still fails the historical native hot-tier design spec
fingerprint. ConvertAssignment is classified as required semantic binding work;
the inventory has 146 operations, including six transport operations. The
performance evidence ledger retains 23 invalidated closures and zero current
closures. Do not refresh historical fingerprints to admit current source.

The retained library snapshot includes 543 source/configuration files from all
five benchmark homes, their stdlib overrides and kernel caches. The canonical
external stdlib working tree is captured by content as well as its revision;
no external library source is changed. Keep these runtime inputs alongside the
compiler source closure and raw reports when replaying results.

## Corrections exposed by validation

Candidate 1 exposed incomplete generic callable hints and interface Apply
receiver binding failures. Unknown type evidence must remain conservative;
checked interface views must retain their captured dictionary, and concrete
implementation methods receive the underlying receiver. Candidate 2 fixes
those regressions. Its clean broad run passes, while additional exact probes
expose missing floating widening and expected-context interface conversion.
Candidate 3 corrects those boundaries but still lets a typed LHS guard replace
the bytecode destination annotation.

Candidate 4 retains the destination annotation separately. Broad checks then
catch two errors: synthetic integer unboxing must not consult a default slot as
an assignment destination, and an incompatible new guard must still fail
compilation under §5.1.1. Candidate 5 corrects both and passes broad tests.

The final checker review finds missing Error alternatives and stale destination
facts after typed guards. The checker now checks every possible RHS alternative,
retains the existing destination type, and publishes the converted type after
plain writes. Incompatible annotations remain diagnostics. Floating primitive
widening admits f32 to f64 without admitting the reverse direction or Array
covariance. Candidate 6 is unselected: its exact floating guard fails strict Go
checking, and only its own pending runs are stopped. Candidate 7 passes its broad checks and supplies the retained timing window.
A further valid serial-union program exposes a lost annotation in the checker:
after widening to i64, a later String write must still use the declared union.
Candidate 9 separates declaration contracts from flow facts and adds local,
parameter and captured regression cases. Its selected checks appear above.
The shared fixture has 41 output lines. All intermediate records remain.

The first candidate's corpus environment also printed JAVA_TOOL_OPTIONS into
explicit-empty stderr oracles. Its raw report and environment audit remain;
clean reruns use a Java wrapper with a disk-backed temporary directory. No
output oracle was filtered to obtain the final result.

## Performance and continuation

The finite-input cast prototype remains unselected. Boundary/randomized golden
checks and disassembly validate its conservative path, but its concurrent
floating diagnostic is slower. Keep its source, generated classes, failed
method-name assertion and interference record. Fewer generated branches do
not establish faster machine code.

The preceding candidate 7 completes a quiet 73-row window, with all 730,000
excluded warmup and 122,000 timed checksums valid. Sixty-six mean ratios are
within 1.02. Seven miss: float arithmetic 1.056823, large boolean arrays
1.072412, task handoff 1.220933, recursive quicksort 1.210848, canonical ratio
arithmetic 1.022363, nullable dynamic fields 1.477705 and dynamic interface
adapters 1.069450. No build/test interference is observed during measurement.

This remains unqualified: distribution review flags movement in interface
values, module re-exports and large boolean arrays, and the primary window has
no JIT phase diagnostic. A fixed warmup count is insufficient proof. The final
candidate 9 corrects the checker after that run; its retained JAR image sets do
not establish equivalence across the different generated paths/cohort counts.
No timing score transfers. Fresh final-compiler qualification, complete normative
conformance and universal warmed native-Go speed remain open. Continue arbitrary captured/control-flow writes, constructor and
first-use generic proofs, distinct nominal representations, namespace lifetime
and atomic publication. Preserve every earlier native miss and benchmark input.

See [location values](graalvm-assignment-location-values.md),
[shared storage](graalvm-shared-local-storage.md),
[Result contexts](graalvm-result-value-contexts.md), and the
[dated evidence](../docs/perf-baselines/2026-10-30-graal-assignment-conversions.md).
