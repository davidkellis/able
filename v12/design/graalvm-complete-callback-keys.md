# Complete callback specialization and semantic keys

Two callbacks can share a JVM interface while having different Able signatures.
For example, `(?i32)->i64`, `(?i64)->i64` and `(!i64)->i64` all use an erased
outcome parameter. The preceding compiler keyed generic instantiations from the
interface and return type, so `identity(a)` followed by `identity(b)` reused the
wrong specialization. Generic record fields could then report that their
carrier had changed. Both Go runtimes execute these programs successfully.

## Implementation

`callableSpecializationKey` combines the physical interface prefix with the
existing framed logical function identity, which includes every parameter and
the result recursively. `typeKey` uses it for generic specialization and nominal
instantiation; `typeIdentity` uses the same rule for inferred unions, semantic
packers/projectors and typed leaf matching. Private proof selection retains its
existing separate evidence key. No nominal type name receives a special branch.

The physical prefix is deliberate: logical equivalence alone does not establish
that two generated class layouts can share a field ABI. Distinct callback
representations inside equivalent nominal arguments still need general
conversion. The retained `equivalent_record` probe remains rejected; its logical
signature digests agree, but its physical function and record classes differ.
This change does not claim to solve that separate representation problem.

The semantic key correction also fixes a wrong-result case. Send a fully typed
`(?i32)->i64` callback and then a `(?i64)->i64` callback through a channel, and
match their types. The preceding JVM and both Go runtimes classify both as the
first signature. The selected JVM distinguishes them and also separates nullable
from Error-result inputs. Spec §4.1.7 requires equivalent complete signatures;
matching two runtimes' erased-parameter bug would not meet that rule. No spec
change or new language decision is needed.

## Validation

Fresh full JVM short passes (600.382s, 1986 pass events). Both fresh full
strict Go suites pass (274.649s treewalker, 262.276s bytecode; 3214 events
each).
Scoped vet and a byte-identical closed rebuild pass. The shared eleven-case
fixture runs statically and dynamically, producing 76 common output lines.
All 28 JVM probes pass; both Go modes pass 24. The retained differences are:

- Static nested-record callable inference reports non-callable generic `A`.
- A static contextual nil-only Array argument is rejected by the Go checker.
- Static and dynamic Go function-type patterns conflate distinct parameter types.

The common fixture does not replace or relabel these failed exact probes.
Six negative tests retain invariant parameter/result widths, nullable/result
input distinctions, generic nominal arguments and arity. Imported generic
identity/factory paths pass statically and through runtime package definitions.
Both targeted mutations fail without build failures: reverting the generic key
breaks specialization, and reverting the semantic key breaks typed matching.
An initial imported-package test draft used a semicolon after its package
header and failed discovery; the corrected newline form passes, with both draft
and raw failure retained.

Compatibility is 425/458. All preceding 457 fixture sources, oracles and statuses
remain unchanged. Nine compile errors, three output mismatches, ten diagnostic-
unverified and eleven setup-unverified cases remain. All 227 normative heading
reviews remain unverified; this compatibility count is not a completeness score.

All 83 checksum smokes pass: 166 warmup and 830 timed checksums, with 199 pinned
inputs including all preceding 197 unchanged. Short timings remain unranked.
No AST, parser, Go interpreter, Java runtime or canonical stdlib source changes.

## Matched native workload

The new runtime-defined `dynamic_callback_keys` kernel creates two generic
callback records through generic identity functions, with nullable i32 and i64
inputs. Each loop iteration invokes a present-value callback and both nil cases.
The native Go program uses generic records/identity functions and value-based
optional structs, avoiding artificial pointer allocation or interface boxing.
Both programs bound the count to one million before converting an index to i32.
The independent oracle is `n*(n-1)/2 + 8*n`, or `500007500000` at one million.
The preceding compiler raises before a valid warmup checksum; that unsupported
program has no speed score and is not a slower baseline.

The new runtime-defined callback-record workload measures 0.171212x native Go,
with a descriptive paired 95% interval of 0.169677–0.172759. All five cohorts
and the upper interval meet 1.02 on this compiler.

All 100,000 excluded warmup and 1,000 timed checksums match. Mean times are
3,368,917ns native Go and 576,797ns JVM. Selected/Go cohort ratios range from
0.169810 to 0.172621. No build/test interference or JVM compilation/invalidation
is observed in timed phases. The native reference records zero allocated bytes
per timed step.

The primary plan uses five alternating native/current cohorts, 10,000 excluded
warmups and 100 timed samples per process, CPU 0 and one logical worker. It waits
for validation and checksum work to finish, requires sixty seconds of quiet
admission, monitors the entire window and checks JVM compilation/invalidation
and spanning tasks in every timed phase with a two millisecond clock margin.
Cold compilation, installation and warmup remain separate raw records. Only the
new row can qualify on this compiler; no score transfers to the preceding 82
workloads. This microbenchmark is not an application-wide performance proof.

## Remaining work and evidence

Complete general representation conversion for equivalent callable types inside
nominal/container arguments, generic/overloaded contexts and runtime publication.
Keep private-proof joins, storage growth, typed-pattern reference gaps, the full
normative review and all earlier performance misses open. The root runner still
reports three historical native-hot-tier spec-fingerprint failures; historical
artifacts have not been refreshed. Full v12 and universal warmed 1.02 remain unmet.

The [dated evidence](../docs/perf-baselines/2026-10-31-graal-complete-callback-keys.md)
and source manifest extend the immutable equivalent-callable checkpoint. Preserve
all failed probes and compiler identities. Complete logical signatures belong
in cache keys even when the runtime carrier or JVM descriptor erases details.
