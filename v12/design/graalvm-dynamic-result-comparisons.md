# Actual dynamic results in comparisons

> **2026-12-31:** A task is an ordinary value now: nothing but `value()` (and `await`) turns it into its
> result (spec 12.3). What this document says about implicit evaluation or a "value view" is history.

A dynamically imported function has no statically known result type. The previous
compiler guessed an integer carrier for `read() != "changed"`, then rejected the
comparison even when the installed read returned String. Both Go interpreters
execute that source. A local String annotation worked but made one ordinary
consumer depend on a workaround. Section 6.10 permits definitions to change at
runtime; the consuming comparison must use the actual installed result.

## Declaration-owned result encoding

The producer emits META-INF/able-jvm-results, version 1, for public monomorphic
functions in a dynamic source unit. Each row names the export, a generated
semantic packer, whether the Future value view is needed and the original
optional scalar ABI declaration. Packers use the existing general semantic
encoding machinery, including integer width/signedness and nominal ownership.
No named container receives special lowering. Ordinary static functions do not
acquire dynamic result metadata or packing overhead.

An operand invokedynamic site requests an encoded comparison operand. On cold
linkage, DynResults reads metadata from the actual producer artifact and selects
the helper in that producer's loader. It requires the saved original declaration
to equal the actual ABI declaration and the packer's exact physical payload type
to equal the target return carrier. Future results use the existing observer
before packing; void supplies the canonical unit instance. Only then does it
replace the return tag with encoded and invoke the existing argument/carrier
adapter. Parameter tags, nominal class identity and private export checks remain
in place. Metadata from a caller or delegated resource cannot choose the codec.

The steady target is a MethodHandle return filter behind the existing mutable
call site. Reflection and JAR lookup occur at linkage. Stable targets and packers
inline so Graal can eliminate transient semantic values where possible. A new
definition replaces the complete target and encoder together through ordinary
symbol invalidation. A failed/private/incompatible definition leaves an
unavailable site, and a later valid definition can repair it. Broader atomic
publication across symbols remains a separate task.

## Comparison behavior

A comparison with at least one direct dynamically imported call evaluates each
operand exactly once, left before right. Other operands use existing semantic
packing. Native integer comparison retains signedness across 8–128 bit values;
float promotion respects f32/f64 and IEEE NaN and signed zero behavior. String,
char, bool, unit and nil use their specified comparisons. Incompatible operators
return an Able comparison Error through the kernel boundary. General nominal
comparison methods are not yet dynamically dispatched by this consumer.

Both ordinary and dynamic String ordering use Unicode scalar order. Java's UTF16
comparison reverses supplementary characters versus BMP code points from U+E000.
The helper keeps the allocation-free compareTo result except where a surrogate
could reverse that order, then compares the first differing scalar. U+10000,
U+E000 and U+FFFF probes agree with both Go runtimes.

An unannotated local such as value := read() still uses the older inference path;
arithmetic, indirect calls and arbitrary dynamically typed expressions are not
completed by this direct comparison boundary. Do not describe this change as
full dynamic type inference or full v12 implementation.

## Validation and performance

Direct comparisons can now consume the actual result of a dynamically imported
call without a local type annotation. Declaration-owned semantic encoders keep
String, numeric, bool, nil and void results correct across replacement. Arguments
and ordinary ABI validation remain checked. Unicode String ordering now follows
scalar order, including supplementary characters versus high BMP characters.

Full JVM short passes (672.427s, 2087 pass events).
Both full strict Go suites pass (276.952s treewalker,
264.967s bytecode; 3231 events each). The new common fixture checks
39 output lines; four exact programs agree across three runtimes. Eight accepted
mutation controls build and fail. A separate malformed-return ABI oracle passes.
Scoped vet and identical closed rebuilds pass. Compatibility is 431/464, with all
preceding 463 sources, expectations and statuses unchanged. All 89 checksum smokes
pass with 214 pinned inputs, preserving all preceding 211; short timings are unranked.

The dynamic String-result comparison workload measures 0.551605x native Go,
with a descriptive paired 95% interval of 0.458059–0.663136; it meets 1.02 in every cohort and the upper descriptive interval.
Quiet admission, whole-window monitoring and the nested JVM phase audit pass. Each of five cohorts excludes 20000 JVM and 100 Go warmups.
All 100500 warmup and 1000 measured checksums pass. No timing qualification
transfers to the preceding 88 workloads. The preceding compiler cannot compile
this workload and receives no speed score.

This closes direct comparison consumers only. Unannotated locals, other operators,
general dynamic values and nominal comparison protocol dispatch still need work.
Retired nominal generations, relative namespaces, generic exports and broader
publication remain open. A separate JVM Future comparison probe follows §12.3's
implicit value view; both Go runtimes currently disagree, so it is outside the
common fixture. All 227 normative heading reviews remain unverified. The root
runner retains three historical spec-fingerprint failures. Full v12 and universal
warmed runtime <=1.02x equivalent native Go remain unmet.

The four common exact probes cover result replacement, source-order side effects,
IEEE/wide numeric comparisons and Unicode ordering. Typed relinking additionally
checks u8 versus char, private replacement and repair. A Java invariant oracle
modifies only a producer's ABI return declaration while leaving its codec and
actual String carrier intact. That inconsistent artifact must be rejected, then
a valid artifact must repair the same call site. Removing the original ABI
binding makes the oracle fail, proving encoding cannot hide malformed metadata.

Eight accepted controls remove operand bootstrap recognition, codec selection,
parameter metadata, producer ownership, the original ABI binding, unsigned sign
handling, IEEE NaN equality or Unicode scalar ordering. Each compiler builds and
fails its bounded intended probe; none counts a mutant build failure as success.
The Future-specific Go discrepancy and initial parser/debug failures are retained
separately, without weakening shared expectations. Keep each ad hoc probe in its
own directory: the Go loader scans sibling sources, so a malformed debug source
can contaminate an otherwise valid entry. Discover paths before reading them and
use spaced comparison operators to avoid generic-argument parsing ambiguity. Every leaf test is under one
minute. The root runner's three fingerprint failures are retained as failures.

The new benchmark installs and replaces a String-returning function before
warmup. A million iterations compare its result to "selected" and add index+7
for even indices. Native Go uses the same ordinary inlinable function and loop,
without artificial boxing, dispatch or synchronization. With m=(n+1)//2, the
independent checksum is m*(m+6), or 250003000000 at one million. Eight boundary
counts match on both implementations. No failing prior program receives a speed
score. The early 1000-warmup concurrent pilot is unranked.

The selected timing alternates five independent JVM/native process cohorts on
CPU 0 with 100 measured calls per implementation. Startup, dynamic compilation,
installation and all warmup are recorded separately. A 60-second quiet admission
and whole-host work monitor precede the samples. The JIT review scans all nested
XML events, including tty, plus compilation spans and invalidation with a 2ms
clock margin. Excluded 20ms pauses separate setup/teardown from that margin.
Qualification applies only to this compiler and workload.

## Source and next work

Raw evidence is in /var/tmp/able-graal-dynamic-results1. Twenty-one selected source
inputs and eight documents link to the immutable shared-global checkpoint
(manifest SHA256 546ea5a7d634603147f69e80bdea3e8225508d0268de6b4a135cb68196f475e4).
The closure contains 7202 inputs, including all 1005 Go package inputs; all 543
external runtime/stdlib inputs are unchanged. Selected compiler SHA256 is
3a04a158628ab344c7951963707bf5b19cf478f891cc60d2be3335eaec8d8706.
The canonical spec, parser/AST and Go runtime implementations are unchanged.
Source files stay below 1000 lines.

Continue with producer-owned values in local bindings and general operators,
using runtime values rather than guessed static return carriers. Preserve
parameter validation, result ownership, single evaluation and invalidation.
Restore retired nominal declarations through general nominal translation, then
finish the remaining namespace/generic/publication paths and the normative
coverage review. Requalify representative application workloads on the final
compiler before asserting the universal 1.02 target.
