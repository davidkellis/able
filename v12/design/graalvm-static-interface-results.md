# Static interface result contexts and captured views

Status: implemented and qualified for the two measured interface-return rows.
The preceding checkpoint remains sealed in `/var/tmp/able-graal-index-ranges1`.

The v12 rules are §5.3 (staged typed bindings), §10.3.4 (interface values),
§12.3 (Future handle/value contexts), and §13.5 (carried implementation dictionaries).

Declaration scanning omitted ordinary interface annotations from its expected
result context. Source-backed `dynimport` calls consequently requested i64
results, even for explicitly annotated interface destinations. Preserve that
context through scanning and the existing producer-owned result transport.
Arguments retain their own contexts and evaluation order.

A returned private dictionary must remain usable when the consumer has no
visible implementation for its payload. Before a known-payload nonconformance
shortcut, consult captured dictionary evidence. This also permits a producer's
larger interface carrier to satisfy a consumer requesting its available slots.
The shared kernel Error interface retains its separate native handling.

A typed interface destination probes the handle before requesting a value view.
An intrinsic Future is not a foreign nominal object missing proof metadata.
After a miss, observe one memoized layer and retry. The probe returns the selected
interface view in an optional result; matching and publication use that same
view. Do not resolve a dictionary twice across dynamic replacement. Explicit
Future destinations keep their handle. Tests include nested layers, blocking
handles, raised failures, unchanged existing destinations and one evaluation of
each task body. Existing primitive probe identities remain unchanged.

The source corpus now executes legacy `setup` manifests through normal imports,
matching Go's `exec_fixtures_test.go`. The AST/module.json harness has a separate
explicit setup contract. This does not implement an AST fixture runner on the
JVM. Five Python harness tests ensure source fixtures execute and check output;
compilation alone cannot pass. All eleven formerly skipped source fixtures are
freshly executed against their unchanged expectations.

Two new benchmarks compare an interface factory called once before a loop and
on each iteration against ordinary, optimizable native Go factories. They use
unchanged arithmetic-series oracles; no named nominal lowering is introduced.
The initial warmed diagnostic is unqualified. Final selection passes frozen
compiler checks, quiet admission, whole-host build/test monitoring, independent
cohorts and JIT-phase inspection. The first compiler's timing attempt was
interrupted for the subsequent Future correctness work; it is unselected.

Retain these unresolved probes:

- A consumer-only generic method specialization is unavailable in the producer's
  captured dictionary. The exact original test and failure remain in
  `generic-captured-slot-unimplemented1` under the working evidence directory.
- The Go treewalker reports an uncaught undefined binding after a failed typed
  match; bytecode can panic on its nil receiver. The shared fixture explicitly
  handles the returned mismatch. The original program and both failures remain
  in `reference-undefined-mismatch1`.
- Source-backed Go `p.def` does not preserve the checked import context in the
  retained program. The shared program supplies an explicit import; the JVM
  probe also exercises the retained-context form.
- The early Future draft returned Future Item as Future Lens. §4.1 makes those
  type arguments invariant, so its rejection is required. Valid observation
  probes first construct a Lens inside the task. Preserve both controls.

The selected candidate and transitive inputs are under
`/var/tmp/able-graal-static-results1`. Full v12 conformance, the 227-heading
normative review and universal warmed <=1.02 native Go remain open.

Static interface annotations now preserve the full result context at dynamic
calls. Captured private dictionaries take priority over known-payload misses,
including compatible carriers with different instantiated slots. Required
interface contexts observe memoized Future layers after a handle miss; explicit
Future contexts keep their handle. The pattern probe retains the selected view
through publication, preserving aliases, failed bindings and task failures.

The final JVM short suite passes (788.615s,
2237 pass events). Both strict Go interpreter suites pass
(241.058s treewalker, 230.057s bytecode;
3255 pass events each); their runtime and fixture inputs
are unchanged by the final Future correction. All 103 checksum smokes pass with
256 benchmark inputs, retaining all preceding 250. The six-line shared fixture,
ten-line Future protocol test, five harness tests, 32 new count controls, old
compiler negative controls, scoped vet and a byte-identical frozen rebuild pass.
Short diagnostic timings remain unranked.

Conservative compatibility is 454/476. All 475 earlier fixture sources and
expectations are unchanged. Eleven legacy setup-marked source fixtures now run
through normal imports, matching Go's source harness; explicit setup evaluation
belongs to its AST/module.json lane. The initial full corpus observes 455 passes,
but its cancellation match misses in five immediate repeats and is retained as
an open mismatch. No cancellation fix is claimed. The reviewed remainder is
nine compile failures, three output mismatches and ten unverified diagnostics.
All 227 normative heading reviews remain unverified.

The returned-view and repeated-factory workloads qualify at
0.579698x and 0.077874x native Go after
warmup. Indexed updates qualify at 0.478661x. The live-helper,
omitted-argument, named-partial and named-argument controls qualify at
0.078381x, 0.630778x, 0.629240x and
0.619033x. Every selected cohort and upper descriptive interval
meets 1.02. Other workloads inherit no performance qualification.

Full v12 conformance and universal warmed <=1.02 native Go remain unmet.
Consumer-only generic interface slots, general runtime overload/generic dispatch,
live references, broad dynamic typing and remaining nominal/return contexts
stay open. The retained Go undefined-binding/nil-receiver and source-import
recovery differences remain visible. The root runner still fails three historical
spec-fingerprint checks. The specification is unchanged.

Evidence: [dated record](../docs/perf-baselines/2026-11-01-graal-static-interface-results.md).
