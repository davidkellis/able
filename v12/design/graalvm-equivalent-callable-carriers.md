# Equivalent callable carriers

An escaping closure can infer `void | i64` from captured mutable storage while
its containing function declares `() -> (i64 | void)`. The alternatives are the
same, but inferred and declared unions have different JVM classes. The previous
compiler rejected the containing function. The original retained reproducer now
prints `71`, `73`, `71`, matching both Go runtimes.

## Semantics and implementation

Spec §4.1.7 requires equivalent complete function signatures and provides no
parameter contravariance or result covariance. A representation bridge therefore
accepts only equivalent types. Numeric widening, dropping/adding alternatives,
discarding a non-unit result, mismatched arity and different named unions remain
invalid callable conversions. The change does not alter the spec or AST contract.

`function_carrier_equivalence.go` compares complete inputs/results, recursively
matching anonymous union alternatives, options/results and nested callables.
Primitive widths and nominal identities must agree. Existing dictionary and
opaque-proof guards remain enforced; the bridge cannot invent a private proof.
Mutable nominal/container representations are not recursively copied or given
structure-specific conversion rules.

`function_carrier_adapter.go` wraps the already evaluated function and invokes
that same closure, retaining its cells and effects. The shared coercion machinery
converts incoming arguments and outgoing results between equivalent carriers.
Every parameter's full JVM slot width is reserved before scratch locals; outcome
conversion scratch is initialized on all edges before stack-map joins. Nested
callbacks receive the same bridge recursively. Unchanged function carriers take
the existing direct path.

A second reproduced failure involved optional callback parameters. Different
logical parameter types could share an erased JVM interface name. `valType.same`
previously compared the interface name and return element, omitting inputs. That
skipped a needed union-layout conversion and caused a `ClassCastException`.
Function equality now checks the complete parameter list. The same correction
rejects `(?i32)->i64` where `(?i64)->i64` is required, and the analogous result
parameter mismatch. This is invariant signature checking, not a variance rule.

## Validation

- Full JVM short: 656.130s, 1952 pass events. Both fresh full strict
  Go suites pass: 282.211s treewalker and 271.016s bytecode,
  3212 events each. Scoped vet and a byte-identical closed rebuild pass.
- Thirteen positive cases run statically and through runtime package definitions:
  escaping aliases, function arguments/fields/array elements, union order,
  category-two arguments, nested inputs/results, nullable/error results,
  optional parameters, primitive payloads, one-time evaluation and raised errors.
  All 26 JVM runs pass with bytecode verification. Thirteen static invariance
  cases reject, including numeric widths, unit discard, added alternatives,
  named union identity, nominal arguments, arity and erased parameter collisions.
- Both Go modes pass 25/26 exact probes. The static mixed-integer/float captured
  binding is rejected by the Go checker with an i64-versus-f32 literal diagnostic;
  its dynamic counterpart passes. That exact failed source is retained. The
  common fixture uses the twelve agreeing cases and checks 70 output lines
  across all runtimes. No checker failure is relabeled as formatting noise.
- Compatibility is 424/457. All preceding 456 fixture sources, oracles and
  statuses remain unchanged. Nine compile errors, three output mismatches,
  ten diagnostic-unverified and eleven setup-unverified cases remain. All 227
  normative heading reviews remain unverified. These legacy counts do not
  establish normative completeness. The raw corpus run retained one 20-second
  regex compilation timeout; an exact focused replay passed in 6.24 seconds
  under the same limit, without changing its source, oracle or compiler.
- All 82 checksum smokes pass, with 164 warmup and 820 timed checksums and all 197
  preceding source/reference/harness inputs unchanged. Short timings are unranked.
- Four targeted mutations fail without build failures: removing complete
  parameter equality, permitting arbitrary function signatures, omitting the
  bridge, and omitting outcome scratch initialization. Initial failed focus
  runs, rejected compiler images and the test draft missing `Error.cause` remain
  available. One wrong-directory test invocation is retained as an environment
  error and receives no validation credit.

## Performance scope and remaining work

The unchanged dynamic unit-storage workload requalifies on this compiler at
1.006429x native Go, with a descriptive paired 95% interval of
0.996328–1.016907. The other workloads do not inherit that qualification.

Across all ten cohorts, 300,000 excluded warmup and 3,000 timed checksums match.
Mean times are 502,933ns native Go, 507,804ns preceding compiler and 506,166ns
selected compiler. Every selected/Go cohort ratio is at most 1.018704; neither
run observes build/test interference or timed JVM compilation/invalidation.

The primary assessment includes two fixed sets of five alternating native/preceding/current cohorts,
10,000 excluded warmups and 100 samples per process. It waits for all validation
and checksum runs to finish, requires quiet admission, monitors the full window
and checks JVM compilation/invalidation events and spanning tasks in each timed
phase with a two millisecond clock margin. Runtime source, native reference,
oracle, harness and source settings remain pinned. All initial five and all five
precision-extension cohorts are included, with no data removed. The extension
followed inspection of the initial 1.023766 upper interval; the combined interval
is descriptive, not a formal sequential confidence guarantee. The callable bridge probes
have no independent native-speed qualification; a unit-storage qualification
cannot establish their performance or the goal across all workloads.

Complete general equivalent callable types beneath nominal/container arguments,
generic/overloaded contexts, private-proof joins and runtime publication. Keep
remaining storage cycles and heterogeneous callable contexts open. The root
runner still reports its three historical native-hot-tier spec-fingerprint
failures. Full v12 conformance and universal warmed execution within 1.02x native
Go remain unmet. No historical artifact has been refreshed to hide these gaps.

The source manifest extends the immutable unit-storage/inferred-payload layer.
See [dated evidence](../docs/perf-baselines/2026-10-31-graal-equivalent-callable-carriers.md).
Keep failed probes and negative signature checks when changing carrier equality;
JVM descriptor equality alone is insufficient for Able function type equality.
