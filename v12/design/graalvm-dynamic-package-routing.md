# Dynamic namespace routing and retained primitive globals

Checkpoint: 2026-11-04. This implements the unambiguous single-segment dynamic
package routing in §6.10. Full v12 conformance and universal warmed performance
remain unestablished. It follows [completion APIs](completion-api-void.md).

## Routing and publication

Previously, `p.def("package Child; ...")` published into `p` on the JVM. The
canonical parser now selects the destination before the runtime locks or reads
its retained declaration/import/global snapshot. `def` and `eval` share this
path. Child namespaces retain their own state across parent-routed and direct
definitions, and aliases observe the same storage. Imports from a parent do not
implicitly become imports of a child. Concurrent sibling definitions have
independent locks and snapshots.

The compiler's parser-only `-dynamic-route` operation emits versioned namespace
metadata. It parses the original source, preserving canonical ParseError/Span,
UTF-8 offsets and incomplete-input diagnostics; Java does not scan headers.
The namespace resolver was extracted from the existing Go interpreter without
changing its behavior. No new grammar or AST form was introduced. Source still
passes through the ordinary compiler; no generated dotted declaration is used.
Malformed source neither publishes definitions nor creates its target child.

Retained stateful functions are available to later definitions and initializers,
as well as eval. They retain their producing loader and private nominal types.
Existing generic declarations take precedence over the retained callable seed.
An initializer can call an already published function without declaring a new
copy. A driver pre-scan bug also needed correction: a semicolon ends the package
header, so field access later on that line cannot be mistaken for a dotted
package declaration.

Initializer invocation previously wrapped a raised Able Error in reflection and
lost its payload at `def`'s returned-error boundary. The loader now unwraps the
cause, and definition failure encoding preserves the original native Error.
The shared fixture checks payload mutation through an alias (77 then 79), failed
binding publication, and eval's raised-error behavior. This closes a regression
found after the preceding completion-API checkpoint; it does not change the
returned-versus-raised distinction of `or` and `rescue`.

## Primitive global optimization

Profiling the actual compiled guest body showed primitive global reads on the
new namespace workload. Primitive slots now use typed constant call sites until
the first reassignment, following the existing reference-slot mechanism. That
write invalidates optimized readers and changes the target once to an ordinary
typed field getter. Subsequent writes retain that getter. Stores still enforce
the declared contract before changing storage; no per-container rule was added.

Tests warm each primitive reader, rebind it repeatedly, check failed narrowing,
and preserve negative-zero bits in both float widths. Publication, aliasing and
the data-race-free synchronization contract remain applicable. Routing adds a
cold parser subprocess; published hot calls bypass routing and compilation.

## Validation and measurements

Final compiler SHA-256:
`d5786f7d73f34c911beedbfaf47b95ad553e82178a03abc607f8ceaa8d83aa0d`.
An independent cold rebuild is byte-identical. All 5501 frozen input hashes match
their live and retained source copies. Scoped vet passes.

- Full JVM: 1269 roots, 2874 passing leaves, two skips; maximum leaf 24.67s.
- Full strict Go tree-walker and explicit bytecode runs: 3208 passing leaves
  each, three skips. The initializer fixture was added afterward and passes both
  Go fixture harnesses in each mode as focused replays.
- Parser: 309 passing leaves and one skip; driver: 39; checker: 473; shared
  namespace resolver: seven. No individual leaf exceeds one minute.
- Exec corpus: 477/496 after two unchanged timeout replays with a 55s limit.
  Nine compilation cases and ten unverified diagnostic cases remain. All 227
  numbered section reviews remain unverified; a corpus count is not full spec
  proof. Some legacy examples demand behavior contradicted by the spec, so their
  acceptance must not replace positive/negative normative controls.
- All preceding 122 short checksum workloads pass (244 warmup and 1220 sample
  checksums); all 318 preceding benchmark inputs are unchanged. These timings
  remain unranked. The new namespace workload has a separate native Go oracle.
- Four native Go compiler failures and three historical root-wrapper fingerprint
  failures remain reproducible. They are reported separately from JVM results.

Two older test expectations were corrected: child namespaces must not inherit
parent imports, and parser routing is a separate invocation from code compilation.
Both retain the original failed attempts and now assert those distinctions.
An initializer fixture syntax typo, an untyped retained-result draft, a minified
benchmark syntax failure and an interrupted validation attempt are retained;
none is counted as a pass.

On this final compiler the namespace workload measures 0.701824× native Go and
the unchanged immediately joined kernel workload 0.041997×. All five cohorts
and the upper descriptive paired interval meet 1.02 for each, with clean timed
JIT phases. Initial compilation and warmup are excluded and recorded separately.
The initial namespace baseline missed at 1.070216×; intermediate trials and
misses remain in the evidence. Previous 13/18 campaign qualifications do not
transfer to this compiler. Representative applications and most workloads still
need current timing qualification.

## Remaining decisions and next work

§6.10 allows a qualified absolute dynamic header such as `package root.tools`,
but §13.2 requires every package header to have exactly one segment. The parser
currently enforces §13.2. A maintainer question proposes allowing qualified
headers only for def/eval while preserving static rejection; no answer has been
received. This checkpoint does not choose that broader grammar rule. Preserve
both clauses and the rejection controls until it is decided.

An unannotated global initialized by an open retained call still lacks the
receiver evidence needed for later field mutation (`fresh := helper()` then
`fresh.value += 1`). The typed form `fresh: Box := helper()` works and is tested.
Complete that general value/receiver flow, generic dynamic exports, repeated-eval
compilation reuse and remaining Value interchange. Do not add nominal-name
special cases. General coercion into unions containing void, inferred/top-level
propagation, and user Error implementations for nil/void remain explicitly open.
General tasks continue to use virtual threads; broader channel/IO/application
performance and arbitrary blocking native-host boundaries remain unqualified.

Validation: [machine-readable checkpoint](../docs/graal-dynamic-package-routing-2026-11-04.json).
Timing: [dated measurements](../docs/perf-baselines/2026-11-04-graal-dynamic-package-routing.md).
Raw workspace: `/var/tmp/able-graal-package-routing-ibpy6kpk`.
Use a fresh workspace and caches for subsequent changes.
