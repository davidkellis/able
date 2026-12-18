# Able v12 Roadmap

This file selects future work. Completed work belongs in `LOG.md`,
`v12/LOG.md`, and dated design/performance records.

## Active mission: Able on GraalVM

Implement the Able v12 language on GraalVM, using its JIT to make both
statically supplied and runtime-generated Able code as fast as equivalent
native Go implementations. Full v12 conformance and measured application
performance are joint requirements. The completion limit is warmed Able
execution time / equivalent native Go execution time <= 1.02 for every
measured representative workload; initial warmup is excluded and recorded
separately. Unsupported, untested, unranked, or failed workloads never pass.

The maintainer selected this direction on 2026-10-23. It supersedes the older
bytecode-only work selection and prohibition on a separate Graal/JIT backend.
Those historical decisions remain evidence about the old Go-owned runtimes;
they are not admission requirements for the JVM implementation.

- Compile Able to JVM methods and let Graal optimize those methods, including
  functions introduced by `dyn.eval`, package definitions, and `dynimport`.
- Use the same compiler and runtime semantics for static and dynamic code.
  Stable dynamic targets must become direct optimizable calls. Redefinition
  must invalidate/relink them correctly.
- Keep primitives in JVM primitive carriers, arrays in typed storage, and
  nominal values in the shared JVM nominal translation machinery. No
  per-container or benchmark-specific lowering rules.
- Preserve v12 identity, aliasing, numeric/error behavior, dispatch,
  concurrency, and dynamic package semantics. Speed cannot depend on silently
  dropping required behavior.
- Do not inherit the Go interpreter's value model, per-operation dispatch,
  conversion bridges, scheduler identity probes, or reflection on hot calls.
- Treat native Go performance as a measured goal, never as a consequence of
  choosing a JIT. Record launch, first dynamic compilation, warmup, and steady
  execution separately; none substitutes for another.

Architecture and acceptance criteria:
`v12/design/graalvm-implementation-plan.md`.

## Session start

1. Read `AGENTS.md`, this file, and `spec/full_spec_v12.md` completely.
2. Read the latest logs, the Graal implementation plan, and relevant dated
   records. The source inventory is `v12/graal/README.md`.
3. Inspect the dirty worktree before editing. Preserve all existing changes
   and untracked files, including the September semantic-runtime work.
4. Work in v12 and the canonical external `../able-stdlib` when a general
   stdlib correction is necessary. Frozen workspaces remain read-only.
5. Address reproduced correctness failures before making speed claims.
6. Run build/test/timing jobs serially through `v12/graal/run_bounded.py`.
   Keep the verified 3 GiB cgroup limit, zero swap and 8 GiB host reserve.
   Use fresh-process Go root/fixture batches: the monolithic interpreter process
   retained about 2 GiB and timed out under pressure. Keep failed logs separate.

## Current handoff

The December 4 correctness work aligns Graal with §4.6.2 and fixes typed
dynamic declarations, nested union array literals, and bytecode overflow
rescue. The first verification run exposed a nullable channel visitor in
the stdlib and a refutable pattern in the Graal parity tests. Both now
bind the payload explicitly. See `v12/LOG.md` for the measured dynamic
compilation improvement and verification status.

On 2026-12-02, the Linux release builder produced one `able` executable
with the kernel, stdlib, runtime helpers, Eclipse Java compiler, and JVM
REPL. The runtime-only smoke test passed ordinary builds, Java externs,
dynamic evaluation, and interactive imports and redefinitions. The release
was rebuilt from the published stdlib pin for the master integration.
See `v12/design/graalvm-single-binary-release.md` for validation details.

On 2026-11-27, Claude finished the dynamic-call type and receiver-resolution
fixes in `bb17b4c3`. Its verification recorded 585 passing JVM fixtures with
four known skips, 72 of 72 JVM stdlib test files, and passing typechecker and
Go interpreter suites. The complete 1,797-test JVM list was also reported
green in that session.

On 2026-12-01, JVM dynamic packages gained shared kernel Array carriers.
The shared exec fixture `13_60_dynamic_kernel_arrays` checks argument and
return aliasing, nested storage, checked element types, and redefinition.
The root README now walks through building and running JVM samples.
See [the compiler design record](v12/design/graalvm-shared-nominal-abi.md#kernel-arrays-across-dynamic-packages).

On 2026-11-20 the JVM kernel hash index switched to chained entries.
On asusrog, `word_frequency` fell from 3.93 s to 3.06 s with that change.
The line scanner and String helpers brought `channel_rollup` from 6.02 s
to 3.60 s. These process timings include startup and JIT warmup.
The separate in-process word-frequency pilot measured 2.22–2.32× native
Go after four warmups. See
`v12/design/graalvm-hash-kernel.md` for the benchmark and validation scope.

The buffered-channel trials added regression coverage for bursts, close,
cancellation, and await. Full-size application pairs did not establish
a gain from direct handoff, split conditions, or bounded spinning.
The follow-up profile identified `Outcome` allocation at the channel
receives and producer array reads. See `v12/design/graalvm-virtual-thread-io.md`.

On 2026-11-21, two trials bypassed `Outcome` construction at those sites and
matched native Go output. Neither established a warmed `channel_rollup`
speedup. The retained regression test covers immediate unwrap and propagation,
method selection, guarded matches, and closed-channel matches inside loops.
In warmed recordings, channel lock frames appeared in about 48% of execution
samples in both `channel_rollup` and `future_pipeline`.
The asusrog rerun confirmed the state-lock cost. Fair lock admission slowed
both screening workloads. Two subsequent changes defer readiness count
publication until `await` needs it and allocate the blocking receive carrier
after unlock. Together they moved warmed medians from 1.497 to 1.398 s for
`channel_rollup` and from 1.369 to 1.112 s for `future_pipeline` on asusrog.
The capacity-one four-worker control still measured 3.21× native Go on the
comparison baseline.
Moving buffered wakeups after unlock cut the capacity-one control to 0.467 s
against the newer 1.080 s JVM baseline. Both waiter queue trials slowed
`channel_rollup` in the warmed comparisons, so the current channel runtime
remains in use. See `v12/design/graalvm-virtual-thread-io.md`.
The follow-up profiles put 35–43% of application CPU samples in channel
lock acquisition and release. Reusing the locked buffer size in blocking
receives moved the warmed `channel_rollup` median from 1.353 to 1.234 s
and `future_pipeline` from 1.174 to 1.115 s on asusrog.

2026-11-09 follow-up: canonical `able.spec` now honors `--repeat`,
`--shuffle` and `--parallel` on all runtimes; the full `./cmd/ablegraal` suite
passes 1746/1747 roots (only the legacy Go-compiler parity root fails). See
`v12/design/graalvm-test-command.md` ("Canonical run options") for how to run
the suite correctly (JVM options, stdlib override, `ABLEGRAAL`).

The Graal compiler now provides `ablegraal test [OPTIONS] [TARGETS...]`.
It shares argument parsing and file discovery with the Go CLI, checks production
and test sources together, and compiles an ordinary Able runner that invokes the
canonical testing harness. List mode, all six filter arrays, doc/progress/TAP/JSON
reporters, private package scope, independent roots and 0/1/2 exit codes are
covered. Test sources initialize once; production main functions are not selected.
Runtime/compiler failures are distinguished from failed test cases.

Fresh validation: 230 JVM roots/108 subtests pass without skips; maximum
21.45s per root. Shared Go driver/parser/CLI checks pass 41 roots/10 subtests.
All 559 corpus source/oracle/outcome records are preserved: 540 pass, nine
compile_error and ten default diagnostic_unverified cases. All ten exact strict
diagnostics pass separately. Seven shared Go adapter roots, scoped vet and an identical
staged compiler rebuild pass. Correction (2026-11-09, next session): the Codex
session ended after only 12 of the 28 actual-checkout JVM roots had run; the
remaining claim was never verified. The full suite was rerun afterwards (see
graalvm-test-command.md, "Canonical run options"). The original full wrapper retains
three inherited admission/budget failures and stops before Go suites. No AST,
parser grammar, shared fixture, Go interpreter/checker or canonical stdlib source
changed; their earlier evidence retains that unchanged scope.

The fresh complete 65536-byte pipe run measures 159915.495 ns for Able on Graal
versus 102234.772 ns for standalone handwritten native Go: 1.564199x.
The <=1.02x goal remains unmet. All five JVM windows retain regular-entry level-4
JVMCI guest code; all measured windows JIT-clean: true. Five cohorts
use 320000 excluded JVM warmups and 100 Go warmups, then 4000 measured calls per
implementation. All 1600500 warmup and 40000 measured payloads are checked.
Normal host activity and every cohort are retained. This tooling change makes no
speedup claim; older qualifications retain their compiler/artifact scopes. No
timing transfers to the separately built actual-checkout binary are claimed.

Full v12 and full testing-tool acceptance remain open. The existing canonical
SpecFramework.run ignores repeat, shuffle_seed and parallelism; its retained
--repeat 2 probe emits only one pass. The adapter forwards all fields correctly,
as verified by a custom framework. A selective import of describe/expect/eq still
fails checking at Expectation.to; the documented able.spec.* form works. These
failures are retained, not counted as passing behavior. Consumer dictionaries,
nominal/callable ownership graphs and concurrent/IO performance misses remain.
Void-union coercion, nil/void Error and inferred/top-level propagation are
decided (2026-12-09). Tasks continue to use virtual threads.

Heavy jobs remain serial under the original 3 GiB cap, 2 GiB high, zero swap,
128 pids and 8 GiB host reserve. Peak observed before sealing/audit: 1.131
GiB; no OOM observed. Short scopes can exit before a final cgroup sample; those
sampling gaps are listed in the machine record. Frozen workspaces and archived
and canonical external stdlib are untouched.

Design: v12/design/graalvm-test-command.md.

2026-11-09 cleanup: all `/var/tmp` Codex workspaces (~450 GiB, including the
sealed audit snapshots referenced by older design notes) and ~12 GB of raw
untracked evidence under `v12/docs/perf-baselines` were deleted. Workspace and
artifact paths cited in older notes no longer exist; the dated `.md` summaries
and `v12/docs/*.json` records remain.

## Cleanup backlog

- Consolidate the ~119 near-duplicate `v12/graal/bench_*.py` wrappers into one
  data-driven runner over `v12/graal/benchmarks/`. They currently patch
  `shutil.rmtree` to retain every `/var/tmp` workspace, which is what filled the
  disk. Clean up by default; make retention opt-in.
- Consolidate the remaining v12 root `bench_*` budget and census tooling.
  The experimental semantic-bytecode mode is archived under
  `v12/archive/semantic-bytecode`. Historical performance checks run from
  `v12/archive/run_archived_evidence_checks.sh` (unmaintained);
  `run_all_tests.sh` keeps the opcode-categorization and feature-coverage checks.
- Condense the 257 per-increment `v12/design/graalvm-*.md` notes and the very
  long `LOG.md`/`v12/LOG.md` into a small set of topic design documents.

## Completion gates

- Cover the entire `spec/full_spec_v12.md`, including required stdlib/kernel,
  dynamic behavior, concurrency, host boundaries, modules, and test tooling.
- Run executable conformance checks, preserving negative/error cases and
  independent expected results. A prototype feature inventory is not proof.
- Require <= 1.02 warmed runtime ratio on every representative matched native
  Go workload. Retain per-row results and independent cohorts; no aggregate
  mean may hide a miss. Establish and record warmup before timed samples.
- Keep missing features and missing reference measurements visible as failures
  to complete the goal. Do not call the implementation complete until both
  the conformance and performance gates pass.

## Roadmap to a finished Graal toolchain (agreed 2026-11-10)

Goal: a finished Graal compiler and one `able` binary that builds runnable
programs; a v12 stdlib in `../able-stdlib` with Scala/Crystal-quality
ergonomics; generated programs within 1.02x of equivalent native Go
(warmed steady state; startup measured separately). Spec changes are allowed
where they make the language more regular or ergonomic; each goes through a
spec-text approval first.

Decisions (maintainer, 2026-11-10):
- `!` keeps one meaning (return the failure to the caller). Added: `x!!`
  (unwrap or raise; raises the original error, `UnwrapError` for nil;
  `unwrap()` gets the same semantics), `main` returning `void`, `i32`,
  `!void` or `!i32`, the `ExitStatus` interface for error exit codes, and test
  bodies returning `!void` (spec §11.2.3, §15, §17.3).
- Delivery: JVM with the JIT is the default target; startup is reduced with
  the GraalVM 25 AOT cache and reported separately. A native-executable target
  for programs that use dynamic features sparingly comes later, with dynamic
  code run by an interpreter (plain Java, or Truffle so it can still be
  JIT-compiled).
- Benchmarks: start with ~20 of `v12/examples/benchmarks` across categories,
  each with a hand-written matched Go program and output checks, plus 3-4
  dynamism workloads (ActiveRecord-like model layer) compared with static Go.
  Grow to all 67.
- Stdlib: style guide first (naming, one error convention, resources, one
  collection API), then: collections polish, formatting, time, CLI
  (options, logging, stdio), files/processes, data formats (JSON derive, CSV,
  TOML), networking (URL, HTTP client/server, TCP/UDP), then hashing, UUID,
  compression, SQL.
- Design notes for approval before building: stdlib style guide, dynamism
  (type introspection, adding methods at runtime, missing-method hook,
  compile-time derive), structured concurrency (task scopes, cancellation,
  timeouts, parallel map).

State measured 2026-11-10: 16 of 67 example programs compile on Graal; 46
failures use `!` where the function cannot return the failure (fixed by the
decisions above), 5 are compiler gaps. `ablegraal test` rejects the stdlib
suite (60 strict diagnostics). No application program has a matched Go
version yet; the pipe stream is 1.56x.

Sweep 2026-11-14 (776ab4b2): all 579 run fixtures pass; 4 more are skipped
as statically ill-typed (the run-time check is the interpreters').

Phase 1 progress (2026-11-10): `TestGraalExecFixtureSweep` (opt-in,
`ABLE_GRAAL_FIXTURE_SWEEP=1`, runs the built `ablegraal` per fixture) passes
549 of 563 exec fixtures. Failing: 04_07_06_alias_reexport_methods_impls
(method on kernel `Range` alias), 06_12_13 persistent_sorted_queue, 06_12_22
io_temp and 14_13 regex_named_capture_groups (outcome value coercion),
07_07_overload_resolution_runtime (ambiguity), 09_04_method_set_block_imports
(block imports), 09_05_method_set_generics_where, 10_17 interface overload
dispatch (duplicate method), 11_01 return type enforcement, 12_05 channel
ping-pong (method call), 12_06 await fairness (i64 carrier), 12_08 blocking IO
and 16_01 host interop (Go-only externs `pipe_reader`, `now_nanos`), 14_02
hash/eq on floats.

Done in phase 1 (2026-11-10): `!!`, `main` exit codes, `ExitStatus` and
`!void` test bodies in the spec, checker, both Go runtimes, the legacy Go
compiler and Graal; generic `RaiseErrorMatcher`; the checker binds an
implementation's parameters from the receiver. The stdlib test suite has 0
strict diagnostics and 67 of 69 test files pass on the Go interpreter (the
two failures are Go runtime iterator bugs: `lazy_seq.able:162` "No field or
method named 'next'" and `tests/core/iteration.test.able` "expected
Iterable<i32>, got iterator"). All 67 example programs type-check.
Stdlib host gaps on the JVM: base64 (6 functions), `json.parse`/
`f64_field_means`, md5 hex helpers exist only as Go/TypeScript externs. Also
found: `?T`/`!T` methods (`unwrap`) need `import able.core.options`, the Go
runtime cannot call them on primitive success values, and Graal does not
lower them yet.

Fixture sweep follow-up (2026-11-10): of the 14 failures, fixed in Graal:
04_07_06 (method sets declared through an alias now match re-exports of the
canonical type), and `m := HashMap.new()` now takes its type arguments from
later calls on `m`. Fixed in the kernel: `Array.get/first/last -> ?T` moved
from `able.collections.array` into the kernel (spec lists `get` as a core
operation; before, loading any stdlib module silently switched `xs.get(i)` to
`Index.get -> !T`), which fixed 06_12_13, 06_12_22 and 14_13. Fixtures
corrected to the spec: 10_17 (interfaces are not overloaded; now a
diagnostic fixture), 12_05 (`self: Self`), 12_06 (i64 handle field), 12_08
(`!!` in void main) plus Java extern bodies for 12_08 and 16_01. The sweep
skips fixtures the strict checker rejects (07_07, 09_05, 11_01: they test
interpreter runtime checks). The 2026-12-04 sweep and both Go fixture modes
pass `14_02_hash_eq_float`; see `v12/design/v12-open-semantics.md` for the
comparison and hash-key controls. The block-scoped import work is tracked
with lexical resolution.

Decided and implemented 2026-11-10 (spec text approved first):
1. Float `/` follows IEEE-754 (±inf, NaN; `//`, `%`, `/%` still raise);
   non-finite floats print `inf`, `-inf`, `NaN`. All four implementations.
2. Struct `where` constraints hold wherever the type is named with concrete
   arguments, and are implied by signatures that name it with a declaration's
   own type parameter. Kernel `HashMap K V` and stdlib `HashSet T` require
   `Hash + Eq` keys. The grammar placed a struct's `where` after the body
   (unlike the spec, `fn`, `methods`, `impl`); it now precedes the body and all
   sources moved. Fixture 14_02_hash_map_key_bound_diag.
3. A bare `self` parameter is a checker error (write `self: Self` or `fn #m`).
4. Spec §5.1.2 "Types from Later Use": implemented in the checker (method
   calls, arguments, returns; weak untyped literals; undetermined locals are
   errors). Graal handles method calls (including inside `for` bodies),
   arguments and returns.

Known gaps from this work:
- Graal infers the word-count shape (`counts.set(w, (counts.get(w) or { 0 })
  + 1)`) by probing the argument's type-fixing literal; deeper self-dependent
  arguments still need annotations.
- Graal (pre-existing): a dynamic generic call returning `?T` with
  `T = Future` (`fn opt<T>(x: T) -> ?T`, dynimported) is unwrapped by
  `FieldValue.outcomeValue()`, whose layer loop observes (awaits) the future,
  so a typed local bound from it is left undefined. `fn at<T>(xs: Array T) ->
  T` works. The returned FieldValue arrives with `outcome=false`; generic
  specializations are skipped by `dynamicResultMetadata`, so the fix belongs
  where runtime generic specializations pack their result (mark `?T`/`!T`
  results `asOutcome`). Array `get` is a kernel method again (no stdlib
  wrapper), so fixture 13_42 no longer hits this.
- Graal (pre-existing): a `private impl Hash`/`Eq` for a key type satisfies
  `HashMap K V`'s bound in its own package at compile time, but the kernel's
  hash dispatch cannot see the private impl at run time ("HashMap key type Key
  does not implement Hash.hash"). Public impls, and private ones reached
  through a `T: Hash + Eq` generic, work.

Checker gaps found during the collections pass (2026-11-10):
- A method where-clause on the receiver's parameters is not checked when the
  receiver is a struct literal (`Box { value: Blob {} }.show()`); a typed local
  receiver is checked.
- Untyped literal operands, literal-only expressions, siblings, negative
  literals, f32 float literals and compound assignment: specified (15ae044d,
  spec 6.1.1/6.3.2) and implemented in the checker, both Go runtimes and Graal
  (2026-11-12), including rule 4: a literal next to a `T: Numeric` value
  adopts T (the Go runtimes read T's call binding; Graal specializes), and
  each call is checked for fit (`bump(5_u8)` with `x + 1000` is an error
  naming T). Cross-package calls are checked when the callee's package is
  checked first (dependency order); dynamic code checks at run time.

Numeric protocols (spec 14.1.4, 2026-11-12): the operator interfaces and
`Numeric` live in a second kernel file (v12/kernel/src/numeric.able) with the
primitive implementations; the stdlib re-exports them, adds `Number` (abs,
sign, min, max, clamp with defaults, every width) and `Iterable.sum/product`.
Operator impls between primitive numbers are reserved for the kernel. Open:
- Kernel-resident interfaces are in scope without an import in the checker,
  both Go runtimes and Graal (which now always loads the kernel package and
  binds those names where a package neither declares nor imports them).
  Static methods are callable on primitive type names (`i32.default()`,
  `f64.zero()`); the kernel gained the primitive `Default` impls spec 14.1.7
  promised.
- Graal: a method call on a native range converts it to the kernel `Range`
  struct, so the stdlib's `Iterable i32 for Range` and all its defaults
  apply (`(1..n).sum()`); `for` loops stay native. Ranges of wider elements
  have no struct form yet (the stdlib implements Iterable for i32 only).
- A typed declaration whose value fails the annotation (`v: u8 := w` with
  `w` holding an i32) evaluates to an Error and leaves `v` unbound (spec
  5.3). Reading `v` afterwards raises "Undefined variable 'v'" in the
  tree-walker and Graal (Graal no longer leaks its `v$N` local name); the
  bytecode VM yields nil because its slots carry no definedness. The spec
  does not yet say what a read of such a binding must do.

Collections cleanup (stdlib style guide, 2026-11-11): done for collections and
iteration (names, entries, `Popped`, `from`/`Default`, the full eager/lazy
operation set; see the style guide's "Where the operations live"). Open:
- Equality (spec 14.1.5, approved and implemented 2026-11-13): `==` needs
  PartialEq/Eq (checker error otherwise; no identity or field fallback),
  member comparisons (`x == nil`, `values[0] == 7`), unions whose members
  compare, singleton structs; kernel `Eq`/`Hash` for `Array T` and
  `HashMap K V` (v12/kernel/src/kernel_equality.able); identity builtin
  `same(a, b)`; for Eq types identical operands are equal without calling
  `eq`. Graal compares arrays of primitives/strings natively
  (ArrayEquality.java), falls back from the kernel-free single-file path when
  a program needs kernel impls, and lowers singleton comparisons (they failed
  before). Fixtures 14_03_equality_identity, 14_03_equality_requires_eq_diag.
  Graal withholds the kernel's Array and HashMap PartialEq/Eq/Hash impls
  (with them, programs using HashMap, such as word_frequency, failed to
  compile: the composite-dictionary bug below) and lowers their `==` itself:
  arrays natively for primitive, string and nested-array elements, other
  arrays and maps through private generic helpers it adds to each package.
  Gaps: nested arrays of structs, map `==` in a package that does not name
  HashMap, and `T: Eq` with `T = Array X` or a HashMap in Graal generic code.
  Open: stdlib List, Vector, Deque, HashSet, TreeMap/TreeSet and the
  persistent collections need `Eq`/`Hash` when their elements do. The Graal
  blocker is fixed (2026-12-09): a value carrying both an Eq and a PartialEq
  dictionary failed the evidence check for a layout that needs only the
  PartialEq one, so an Enumerable collection with a constrained Eq impl
  reported an Iterable ambiguity and then a failed iterator upcast (fixture
  14_03_enumerable_collection_equality). Also open on Graal: `Enumerable.map`
  on a user collection declared in the main package reports that it does not
  implement Default (the stdlib List works; probe
  /var/tmp/able-work/claude/probes/usermap). The Go
  runtimes handle such impls. Also: the Go runtime checks impl constraints
  by method name (so `Array f64` matches the `Eq` impl; the identity shortcut
  guards against it); `derive` now expands into ordinary implementations in
  both Go interpreters and Graal (§10.2.6, `v12/design/derive.md`). `using`
  is implemented in the checker, both Go interpreters and Graal
  (§10.3.5–10.3.6, `v12/design/impl-selection.md`): per-call selection for
  generic functions, methods, static factories, composite proofs and partial
  applications; lexical `using` statements, which act only for the types
  their target covers (a type parameter's own bound wins over a concrete
  designation in a generic body); and values that keep the implementations
  chosen when built (HashMap/HashSet keep Hash and Eq; TreeSet, TreeMap and
  Heap carry their Ord bound). Open:
  - Graal: a value whose kept implementation was chosen in another artifact
    (built in a `dyn.def` package and used by compiled code, or the reverse)
    fails loudly when the receiving artifact never compiled that method for
    it ("no compiled version for the implementations this value keeps").
    Same-key specializations already dispatch across artifacts, and keys do
    not collide across redefinition. Fix: on a route miss, cold-compile the
    method for the value's choice in the artifact that built the value
    (extending the DynGenerics producer-owned specialization from functions
    to methods), cache it per route, and keep the reference-compare fast path.
    Probes: /var/tmp/able-work/claude/probes/dyncap{1,3}.
  - Go interpreters: dynamic definitions are not typechecked, so
    type-directed rules (a `using` clause, operators through a type
    parameter's bound, designations) are unavailable there; a `using` call in
    dynamic code reports an error. Graal compiles dynamic code with types and
    applies them. Fix: typecheck dynamic definitions for inference facts.
  Graal's
  HashMap key bridge still lacks structural union equality when a union key
  supplies its own `Hash`.
- Go runtimes: an impl method whose declared return type nests the impl's
  type parameters (`-> (Iterator (MapEntry K V))`) fails the return upcast
  ("does not implement interface Iterator"); TreeMap derives its iterator from
  `each` instead.
- Checker: an option-returning callback whose `if` has a `nil` branch used to
  bind the inner type to `nil` (fixed); the checker does not yet type
  `Iterable` defaults reached only through a higher-kinded impl (fixed in the
  stdlib by giving every collection a direct `Iterable` impl).

Graal after the collections cleanup (2026-11-11): compiles and runs the new
iteration/collection API (probe program matches the Go runtime).
- Scoped generic test timeouts were machine load, not the compiler: unloaded,
  a runtime scoped specialization took ~1.85 s. Profiling showed implementation
  lookup probing every impl template per request (~820k probes per compile);
  lazy mismatch errors and a struct/primitive target prefilter bring it to
  ~1.2 s. Further win available: negative caching of template probes per
  eligibility key (needs an invalidation story for layout method impls).
  `ablegraal` honours `ABLE_GO_CPU_PROFILE`.
- Futures as type arguments: Graal evaluated a `Future` wherever a value was
  read, so generic code instantiated with `T = Future i64` (the `Iterable`
  defaults behind `reduce`, `count`, ...) forced the handle. Specializations
  whose type arguments are futures now perform no implicit evaluation, and
  protocol `for` loops keep future elements as handles (spec 12.3.2).
  Approximation: nested `Future (Future T)` in such a specialization is not
  evaluated either. The Go runtime keeps handles even for `x := future`, unlike
  the spec 12.3.3 example; reconcile later.
- The full Graal suite does not fit in one 3 GiB process any more (OOM after
  48 min); run it in chunks (`go test -c`, `-test.list`, split, one process
  per chunk, each ~410 MB). The runaway was the legacy compiler run in-process
  by TestMatchesGoCompiler (fixed in 33fc84dd; it now peaks at ~1.1 GB).
- Chunked run on 2026-11-11 plus reruns: all failures traced to the future
  evaluation bug (fixed in e028dd89), a stale `u64` slice test, a fixture
  passing `!Array` to `push_all`, and `push_all` losing its bulk copy (stdlib
  0644eb6). A 464-test Future/spawn/generic/iteration/append sweep passes on
  the fixed tree.
- TestUnicodeBridgeMatchesReferenceAcrossAllCodepoints fails since GraalVM
  25.0.4 was installed (2026-11-11): Java's case folding differs from the Go
  tables at U+019B (JDK Unicode version), not from Able code.

Legacy Go compiler: archived 2026-11-13 in `v12/archive/go-compiler`
(maintainer decision; README there names the last working commit). `able
build --target go`, `able test --compiled` and its cache, `cmd/ablec` and the
`bench_compiler_*`/`bench_compiled_*` scripts went with it. Graal tests that
compared with it now compare with the Go interpreter
(`pkg/graal/reference_interpreter_test.go`), which found 27 programs where
Graal and the interpreter disagree. They are listed, with causes, in
`knownInterpreterDivergences`; each must be resolved by deciding from the
spec which side is wrong:
- interpreter runtime: struct/generic aliases undefined at run time
  (structalias, genericalias, aliaswhere), interface alias in constraints
  (ifacealias), `?T`/`!T` payload printing and `or` keeping the failure
  (choiceunwrap, resultunwrap, resultunwrapor, resultunwraporelse,
  resultok, resultmap), Display through a where-bounded wrapper (selfwhere);
- checker strictness Graal does not apply: `Array.set`/`push_all`/`new`,
  `String.len_bytes` without their stdlib import (arraybulk, arrayset,
  arraysetvalue, discard, arraynew, arraylen, strlen);
- checker gaps: ambiguous generic impl (genericiface), impl method where
  count (implinferred), static member on a union (unionstatic), `await` on
  `Future | Awaitable` (await), `DivisionByZeroError.message` (error).
arrayreserve/arrayslot passed `i64` where the kernel takes `i32` (fixed in
the test sources). A slot `write_slot` skips over is unspecified: Graal reads
the zero value, the interpreter `nil`.
The historical `bench_*` benchmark-evidence checks (architecture budgets,
scoreboard) moved to `v12/archive/run_archived_evidence_checks.sh`; the Graal
benchmark runner replaces them.

Benchmarks (2026-11-13): v12/benchmarks (run.py, suite.json, matched Go
programs). 17 benchmarks compile on Graal and match Go output (binarytrees,
sudoku, k_nucleotide, reverse_complement, channel_rollup, pidigits added (pidigits: stdlib
bigint_native has Java externs on BigInteger; ~2.7x Go on a busy host, as
BigInteger allocates per operation where Go mutates in place); large inputs
are generated under the work directory). The first remote timing run and the
2026-11-20 local comparison include JVM startup and JIT warmup. The local
pairs show gains from buffered line reading and the String helpers on
`channel_rollup`. See `v12/design/graalvm-hash-kernel.md` for the pinned
builds and the noisy timing results. The suite still needs in-process warmed
measurements. The compiler also builds `rational_series`,
`wide_integer_records` and `discrete_event_simulation`. Those programs
still need matched Go implementations.
Remaining Graal gaps:
- json (done 2026-11-14): `parse` and `f64_field_means` run on the JVM
  through a strict Java parser (stdlib src/json_java.able); syntax error
  messages differ from Go's encoding/json. base64 and md5 have Java bodies
  (stdlib 8d02056).
- Graal cannot infer `List.new()`'s type argument from the other operand of
  a comparison (`e == List.new()`).

Explicit narrowing (spec 7e10ae6c, design v12/design/explicit-narrowing*.md):
implemented in the checker, both Go runtimes and Graal (2026-11-14):
impossible and unreachable clauses, fixed binding types, `as` narrowing,
`as?`, `match?`, declaration `else`, refutable patterns only in
match/rescue/conditions/`else`, irrefutable `for` patterns, exhaustive
`match` and condition scoping. Fixtures that tested the old run-time
failures now run their programs as dynamic code or expect diagnostics.
Notes and gaps:
- Condition scoping is done by the parser: an if/elsif/while whose condition
  declares or assigns is wrapped in a block, and each binding condition of an
  if chain starts a nested block holding the rest of the chain. The checker
  limits a condition's names to its own branch; at run time an earlier
  condition's names stay visible in later branches, which only unchecked
  dynamic code can observe.
- Coverage proofs follow 8.1.2 exactly, so literal patterns never cover:
  `b match { case true => ..., case false => ... }` needs `case _`. Proposal
  for the user: let `true` and `false` together cover `bool`.
- A generic struct applied to a union (`DivMod (i8 | i64)`) is one
  component; `case v: DivMod i8, case v: DivMod i64` does not cover it.
- `void` (an empty block in the AST) is typed void by the checker since
  2026-11-14, except as a function body, where `{}` stays a placeholder (a
  host function's fallback). A typed declaration no value can match
  (`y: String := 4`, `x: i32 := void`) is now an error (5.2.8); a composite
  literal with interface elements, a literal whose numbers can adopt the
  annotation, and function values are not judged by it.
- A union of two function types (fixed 2026-11-14): the Go runtimes now
  compare a function's declared primitive parameter and return types with a
  function type's (fixture 04_06_05_union_function_members); unannotated,
  generic and nominal positions are still not compared at run time.
- Spec 5.1.3 in the runtimes (done): the checker records an unannotated
  binding's type where an assigned value's static type differs
  (typechecker.BindingTarget facts), and both Go runtimes convert the value
  on plain, destructuring and lambda assignment. Graal keeps a binding's
  numeric type in static code (local versions and shared storage); only a
  binding declared from an untyped literal takes its first write's width.
  Dynamic code (runtime-defined source) still retypes. Remaining: a binding
  read before the write that fixes a literal binding's type is typed i32 by
  the checker at that read (`n := 0; before := n; n = 7_i64`); runtimes give
  the value at that point, so this only matters if code observes the width.
- Checker (done 2026-11-14): an unknown type name in a body annotation (a
  binding, pattern, struct pattern field or cast type) is reported; free names
  in signatures and struct fields remain inferred generic parameters (7.1.5).
- Checker: typeAssignable lets ?T stand for T (`NullableType` source checks
  its inner type), so a nullable value passes where a non-nullable one is
  required. Casts no longer rely on it (`?i32 as i64` is rejected; `?i32 as
  i32` narrows). Closing it everywhere would need flow narrowing or the
  condition patterns of 8.1.x in user code: question for the user.
- Question for the user: any expression coerces to void (spec 4), so a
  statement `write_file(p)` or `arr[i] = v` silently drops its Error.

Checker gaps found while fixing those examples (the examples themselves were
wrong and are fixed):
- Method-set and impl bodies were never type-checked (fixed 2026-11-13,
  with the false positives that exposed: an impl of a derived interface now
  implements its bases, a union whose members compare implements PartialEq,
  a `loop` is typed by its breaks only, struct literal fields give their
  values an expected type; real bugs fixed in the kernel, stdlib, examples
  and one fixture). Interface default-method bodies are still not checked.
- Member access on an unhandled `!T` (`handles[i].value()` where indexing
  gives `!Future T`) was accepted; the interpreter unwrapped it silently and
  Graal rejected it. The checker now requires `!`, `!!` or a match.
- The checker binds generic parameters loosely: `same_as(x, "a")` with
  `x: ?String` is accepted although inference is invariant (7.1.4); Graal
  rejects it ("conflicting types").
- Graal (fixed 2026-11-14): `eq([1, 2])` against `Matcher ?(Array i32)`
  failed twice over: an array literal argument did not adopt the parameter
  type the widened result had bound, and arrays did not satisfy a
  `PartialEq` bound (the kernel's Array impls are not lowered; arrays now
  compare structurally like nullable and union types). Fixture
  14_02_generic_array_equality.
- A `case nil` pattern against `u8 | IteratorEnd` is accepted by the checker
  and the interpreter (it never matches) but rejected by Graal; the spec does
  not say whether a pattern that can never match is an error.
- Checker: `buckets: Array (Array char) = Array.with_capacity(rows)` infers
  the value as `Array Array Unknown char` (a malformed application) instead
  of `Array (Array char)`; harmless today because partly unknown types are
  not judged, but generic inference under nested applications is wrong.
- Kernel types that are loaded but not in scope (`Ordering`, `Less`): the
  checker no longer defines Less/Equal/Greater/Ordering ambiently
  (2026-11-14; spec 6.12.0). A free `Ordering` in a signature is still an
  inferred type parameter (7.1.5).
- Spec question for the user: 5.1.1 says checkers should enforce typed
  declarations (`y: String := 4`), 5.2.7 says such diagnostics are advisory
  and the runtime yields an Error; the checker follows 5.2.7.

Phases:
1. Correctness on real code: implement the `!!`/`main`/test-body spec, fix
   the example programs and stdlib tests, generic `RaiseErrorMatcher`, then
   diff Graal against the Go interpreter on every fixture, the stdlib suite and
   all 67 programs; fix every divergence in the compiler.
2. The `able` binary: `able build` targets Graal (launcher + jar or trimmed
   runtime, AOT cache); runs on a clean machine.
   Done 2026-11-12: the Graal compiler is a library (`pkg/graal`, with
   `cmd/ablegraal` a thin wrapper); `able build` defaults to `--target jvm`
   (jar + launcher + an `ablegraal` link to `able` for runtime dynamic
   compilation; the launcher auto-creates a class-data archive). The legacy
   Go target is archived (2026-11-13). Done 2026-11-13: launchers run on a
   trimmed runtime (jlink: java.base plus the JDK's Graal JIT modules, with a
   base CDS archive; ~157 MB) shared per JDK under `$ABLE_HOME/runtime`, or
   bundled in `<out>/runtime` with `--bundle-runtime`; startup ~40 ms.
   Decided 2026-11-13: GraalVM Community Edition only. `--bundle-runtime`
   refuses another JDK; `able build` warns on one. Benchmarks are measured
   on CE. The single-executable Linux release embeds its JVM runtime helpers,
   stdlib, Java compiler, and REPL. See
   `v12/design/graalvm-single-binary-release.md`.
   Open: a training-run AOT cache; `able run` on the JVM.
3. Design notes (style guide, dynamism, structured concurrency) and the
   resulting spec changes.
4. Performance and stdlib modules, interleaved: one benchmark runner replacing
   the per-feature scripts, matched Go programs, profile and fix each miss in
   the compiler/runtime.

## Next work

- Continue the 2026-11-27 correctness follow-ups. Add the specified
  `able.core.errors.MatchError` declaration in the canonical stdlib and align
  its direct printing across runtimes. Reproduce and align the evaluation
  order of custom index writes. Extend cross-package carrier handling to Array
  types with declaration-dependent elements through the nominal ABI.

- Attribute AQS exclusive-node allocations to contended channel operations
  after the blocking receive change. Use warmed `channel_rollup` and
  `future_pipeline` on asusrog and the four-worker controls at capacities
  one and 8,192 to test a lower-allocation lock path. Keep the native Go,
  FIFO, close, interruption, and await checks.

- **Method lookup and argument inference (approved 2026-11-09): implemented
  2026-11-10** in the Go typechecker, both Go runtimes and Graal; see
  `v12/design/method-lookup-and-argument-inference.md` ("Implementation").
  Remaining:
  1. Graal: function/block-scoped `import` (done 2026-11-14): each block
     import moves to the module under fresh names and its names are renamed
     in the rest of its block. The package's method sets are visible to the
     whole package on Graal, not just the rest of the block (the checker has
     already rejected uses outside it; this matters only when two inherent
     methods compete). A wildcard block import binds the package's public
     names that the rest of the block mentions.
  2. Stdlib test suite (`../able-stdlib`, `able test --list tests`): 0
     strict diagnostics (195 before this work).
  3. Follow-ups: define `export` semantics and stop the implementation's
     implicit re-export of imported bindings.
  4. Go runtimes (fixed 2026-11-14): a default body's call on `self` naming
     an interface method now reaches the implementation's method, not a
     same-named inherent one (§10.3.4); fixture
     `exec/10_03_default_body_self_dispatch`.
  5. Go runtimes: `==` on members of different types of a union inside
     generic code (`impl Matcher T for EqMatcher T` at `T = Key`) gives
     false, as in Graal (checked 2026-11-14; fixed by the Eq-based equality
     work).
- `pkg/interpreter` `TestSpawnCallPreparationInBothModes/yielding_arguments/bytecode`
  hung once for the full 1 h test timeout while the machine was loaded
  (2026-11-10); it passed 10 repeated runs and its chunk on rerun. Look for a
  missed wakeup in the bytecode spawn/yield path.
- Fix the Go CLI TAP reporter's missing `1..N` plan line and the legacy
  `able test --compiled` runner build failure (`RawStringBytesIter` wrappers).



- Continue normative acceptance and audit legacy Go AOT cleanup. Preserve the
  Formatter single-signature negative control; broader alignment of the legacy
  Go interface-overload extension remains separate work.

- Reduce real rendezvous and pipe/array/host-bridge costs against native Go.
  Preserve prior buffered-channel evidence in its original compiler scope and portable
  channel/await/IO controls; retain both remaining application misses.
  Complete direct canonical stdlib test-root discovery without root collisions.

- Complete unloaded source-backed type acquisition and executable default/static
  dependency graphs with original private helpers and live cells. Preserve
  retained mixed generations and recursive/anchored owners; keep the sealed
  private-helper and imported-header controls. Finish generic open interface
  method values, definition-target/caller-private foreign proofs and runtime-only
  receiver specialization.

- Close the remaining normative/compiler fixture gaps and measure representative
  concurrent/IO programs against standalone native Go, including channel ping-pong,
  await cancellation/fairness and blocking IO. Preserve virtual-thread semantics.

- Align Go runtime/checker final-nullable omission with resolved union/alias
  semantics, and native slot diagnostics with rescue.
  Review nonnullable slot defaults/reads and signed kernel argument validation.
  Preserve the sealed controls and existing void/Error design questions.

- Reconcile suffixed literals in typed patterns: the retained negative fixture
  `exec/06_01_literals_explicit_suffix_mismatch_diag` compiles into a returned
  Error, not a narrowed value. §5.2 permits this runtime failure and advisory
  diagnostics, while §6.1.1 says compilation fails. Preserve both controls;
  explicit checking modes are implemented; the wording decision remains open. See `v12/design/graalvm-source-checking-modes.md`.

- Complete captured lexical callable specialization requiring runtime receiver
  types. Closed receiver shapes and producer-owned generic fields use ordinary
  binding. Preserve the original controls and the remaining capture/graph gaps.
  The non-callable-field policy question remains unanswered.

- Complete the normative acceptance matrix and valid portable variants of the
  remaining corpus cases. Extend member/placeholder callable contexts and foreign
  constraint/executable graphs while preserving static boundary restrictions,
  live replacement and caller-side spawn preparation.

- Fix native Go AOT array aliasing at dynamic generic boundaries: shared fixture
  exec/13_36_dynamic_generic_exports prints 3 instead of 13 after mutating the
  returned Array. JVM and both Go interpreters retain the expected alias.

- Complete remaining operator/union/context inference, direct array reference
  fallbacks and dynamic declaration/inference contexts. Compound assignments now
  preserve the final checked write result; known/open conversions retain their
  existing channels. Preserve contextual arrays/lambdas, operand prefixes, aliases
  and Future handles. Review remaining literal/nominal marker costs.
  Complete remaining operator/placeholder planning and static consumers of runtime-
  imported optional nominal values beyond stored callable fields. Open result joins
  and required payloads of open-result spawn blocks are now covered.
  Handoff: v12/design/graalvm-late-result-joins.md.

- Decided 2026-12-09 (§4.1.7, §6.10, §11.3.2; v12/design/v12-open-semantics.md):
  discard to void only where the expected type is exactly `void`, union
  injection only for values that fit a member, `void`/`nil` may not implement
  Error, `def` headers are single-segment, and arithmetic errors keep their
  `operation`/`shift` fields. Enforced in the checker and all three backends
  (fixtures 11_05_void_union_*, 11_05_error_impl_void_nil_diag,
  06_01_arithmetic_error_fields, 06_10_dynamic_package_header_segments).
  Inferred/top-level propagation decided 2026-12-09 (§11.2.2): an omitted
  return type includes the failure members of every `!` operand (`first_word`
  infers `?String`, `bump` infers `?!void`); `main` keeps its omitted `void`;
  `!` at package level is a compile error. Done 2026-12-10 on every backend
  (fixtures 11_02_inferred_return_lambda_propagation,
  11_02_package_level_propagation_diag, 11_02_omitted_main_propagation_diag);
  `!` in an omitted-return main became `!!` in 69 fixtures and 8 examples.
  Outside any callable `!` raises (both Go modes). Open: whether `!` inside a
  `spawn` block belongs to the task (§12); dynamic failure-time enforcement
  (§6.10).
- Done 2026-12-10: `min % -1` is 0 on every backend (`//` and `/%` still
  raise); diagnostics print types in source spelling; an annotated `Array T`
  without `able.collections.array` gets "no member" like an array literal.
- Done 2026-12-10 (stdlib b5d9dca): sorted collections on one B+tree
  (TreeMap/TreeSet/PersistentSortedMap/PersistentSortedSet, O(log n),
  navigation and range iterators; the old persistent set lost values), math,
  time (Duration/Instant/SystemTime/DateTime), JSON writing, hashing and
  encoding, RE2 regex escapes with linear find_all/replace/split, xoshiro
  Random, channel `for` loops, string/char/number formatting and parsing.
  Cost docs per operation; docs/collections.md holds the sorted table.
- Done 2026-12-10 (able b7fdb82c, stdlib 2acd203): JVM language gaps
  (stack-overflow handling, A1-A4/A13-A15), five JVM/checker fixes, able.net
  (TCP/UDP/HTTP; HTTP faster than Go), files/IO/processes (fs returns
  `IOError | T`). Gate: Graal 674/0 after the f32-literal fix, JVM stdlib 93/93.
- Done 2026-12-10 (able fd546d1d, stdlib c406a38): concurrency utilities
  (atomics, RwLock, Semaphore, WaitGroup, Barrier, Once, timers, task groups)
  on one blocking-wait design in the Go runtime; Go placeholder boundaries per
  §7.6.3 (fixture 07_06_placeholder_call_boundaries). Gate: Graal 678/0/9 skip,
  Go fixtures and parity 691, typechecker 913, JVM stdlib 97/97.
- Done 2026-12-10 (able 2c851eca, stdlib 64e2863): `able test <dir>` loads
  every stdlib test file (a smoke test wiped the registry; 291 of the tests ran
  and the run still exited 0) and fails when a file drops earlier tests;
  generic interface returns upcast in the callee's package (§10.3.4);
  tree-walker type-expression leak. Stdlib 479 ok per Go mode.
- Done 2026-12-10 (able e5eb713a, stdlib 21968ee): JVM host paths: line
  reading ~4x Go (was 14x), directory walk 1.6x, buffered write 1.35x, trim
  2.6x, TCP echo 0.49x Go throughput; interpolation via StringConcatFactory.
- Done 2026-12-16 (able 4408a8ff, stdlib 573bb41): JVM sync/regex/random
  perf, collections API with per-operation costs (docs/collections.md),
  persistent CHAMP map/Vector/queue, iterator-chain fix (10^7 chain ~30 ms,
  was 29-49 s), parser/checker/Go fixes, JVM gaps waves 3-4, Program split
  into part classes past the constant pool. Gate mp9: Graal 735/0, JVM stdlib
  103/103, stdlib 543 per Go mode. Warmed suite unchanged; startup +15 ms
  (larger jars from stdlib growth): drop unused stdlib code per program.
- Done 2026-12-17 (able gate-q1 63d39a14, spec e028edfa): owner decisions of
  2026-12-16 (spawn-block `!` fails the task, fatal stack overflow, left
  shifts discard bits, literal adoption via a single operator impl,
  same-type range bounds, task failure message, as_interface own package);
  Graal prunes unreachable kernel/stdlib code (jars -45%, startup -17%);
  polymorphic recursion, HashMap.remove O(1) on the JVM. Gate mq1: Graal
  749/0, JVM stdlib 103/103. Spec text also covers kernel scope and extern
  array ownership, whose implementations are pending (branches kernel, extarr).
- Done 2026-12-17 (able extarr 051b0291, stdlib b265c64): extern arrays are
  borrowed in and transferred out (§16.2) on all backends; TCP echo 0.46x ->
  0.66x Go, file read about 1.8x faster; unsafe host bodies now copy. Gate
  mq2: Graal 750/0, JVM stdlib 103/103.
- Done 2026-12-18 (able gate-q5 fbd0b8ce): JVM console output is buffered
  with ordered flushes (before stderr writes, stdin reads, child spawns and
  at every exit): 10^6 printed strings 0.86 s -> 10 ms (Go 7.7), ints
  0.82 s -> 22 ms (Go 22); output always UTF-8. Fixture manifests gain
  `output` (stdout and stderr merged in write order). Gate mq5 all green
  (JVM stdlib 108/108). A/B: startup +6 ms (pidigits10 1.038), being fixed.
- Done 2026-12-18 (able gate-q4, stdlib 91bb14f): Error and the standard
  errors live in the kernel and are in scope everywhere; return types are
  inferred across recursive cycles (typechecker and JVM); one shortest
  round-trip float Display rule on all backends (JVM to_string 16% faster);
  regex is leftmost-first everywhere (sets and scanners too) with Unicode
  classes, \p{..}, inline flags and lazy repeats. Gate mq4: Graal 774/0/0,
  stdlib 600 per Go mode, JVM stdlib 107/108 (compile timeout, ccspeed).
  Pinned A/B neutral (nbody 1.008 over 21 runs).
- Done 2026-12-18 (able gate-q3 332c9db8, stdlib b88d8fc): String position
  methods name their unit (_bytes/_chars/_graphemes); iterator chains push
  through each_remaining (array chain 47.7 -> 12.5 ms, Go 8.2); merge sort;
  file read 3.5x faster (at Go's speed), line reading 1.78x and buffered
  write 1.11x Go; JVM placeholder smallest-call rule, lambda recursion
  guard; Go interpreter fixes (base defaults, lazy error messages,
  HashMap remove O(1)); `ablegraal test` dropped-test check. Gate mq3:
  Graal 763/0, stdlib 564 per Go mode, JVM stdlib 103/104 (the other one
  passes but its compile takes ~280 s; see branch ccspeed).
- Complete remaining callable/value contexts and full Value interchange, plus
  repeated-eval compilation reuse. Imported function retention is now covered.
  Preserve Value, return-contract,
  private nominal, open-field mutation, initializer Error and pending-handle controls.

- Complete remaining generic method/Apply targets,
  unresolved method/placeholder inference, native constructor targets and unannotated spawn-block
  propagation. Canonical Channel/Mutex imports now retain declaration-backed ordinary,
  bound, safe and spawned calls. Unimported legacy kernel helpers still need
  declaration and fallback coverage. Reconcile legacy native String result types with canonical signatures,
  and reconcile inferred/dynamic propagation cases under §6.10/§11.2.2. Audit remaining generic/placeholder result contexts and unannotated propagation.
  Required payloads now constrain new open-result and non-returning blocks and calls; existing handles
  retain invariance.

- Fix native Go AOT completion fallback for exec/13_35_late_result_values:
  `empty block requires void return`. Graal and both Go interpreters pass.

- Fix native Go AOT eager expression fallback exposed by
  exec/06_13_eager_expression_transfers: missing block return expression.
  Graal and both Go interpreter lanes pass; preserve the separate AOT diagnostic.

- Fix native Go AOT labels exposed by exec/12_31_call_operand_transfers; the
  generated Go refers to __able_tmp_40 without a definition. New shared fixture
  exec/12_32_imported_spawn_capture similarly fails to define __able_tmp_286. This is separate
  from the serial Future wait. Preserve the build failure and source.

- Fix the native Go AOT mixed-runtime serial Future wait exposed by
  exec/12_29_open_member_spawn and exec/12_30_callable_task_proofs. Preserve their
  failed stack records; do not hide the issue with an executor override or skip.

- Meet warmed native-Go performance across remaining representative workloads.
  All 31 selected rows now qualify on compiler2; broaden concurrent/IO and
  longer-lived applications and profile previously unqualified shapes. Preserve
  virtual-task fairness, cancellation, synchronization and diagnostics.
  Handoff: v12/design/graalvm-retained-imported-callables.md.

- Complete section-by-section normative review with positive and negative
  controls. Bare non-void returns, ambiguous calls, duplicate interface methods,
  missing host-target bodies and untyped empty constructors must not acquire
  legacy runtime behavior just to satisfy old corpus oracles. Preserve the six
  paired controls and original sources. Investigate the retained nested
  handoff/yield drafts that hang only in the Go CLI modes.

- Complete concurrent application performance and remaining native-host progress
  boundaries. Extend beyond the qualified private scalar worker shape; profile
  channel handoff, IO and longer-lived concurrent applications. Keep virtual-task fairness, cancellation,
  synchronization and file ownership intact; do not blanket-offload extern bodies.
  Retain earlier qualified, parking-JIT and warmed-miss worker windows;
  qualify each selected compiler and application shape independently.
  Review historical concurrency fixture/spec conflicts without weakening receiver
  or numeric contracts; broaden compiled host boundaries and application coverage.
  Handoff: `v12/design/graalvm-virtual-thread-io.md`.

- Complete callback inference beyond the covered direct, partial and forwarded
  generic Apply cases, including generic/dependent interface statics, nested
  qualified paths, unknown receivers and arbitrary local flow.
  Complete qualified inference for generic constrained constructor receivers,
  nontrailing holes, phantom owner arguments and nonreceiver argument evidence.
  Complete copied type-definition value flow, Go alias runtime lookup and
  namespace/coherence rules. Retain private Apply and singleton/constructor
  differences. Source generic arity, receiver proofs and namespace/value calls now
  retain tested contracts in both Go modes and the JVM.
  Handoff: v12/design/graalvm-open-constructor-namespaces.md.

- Extend late captured generic slots beyond the native struct boundary: transport
  consumer constraint/dependent dictionaries and nominal arguments/results;
  complete root producer-function capabilities and nested ownership graphs without
  implementation reselection. Complete imported executable/body generation and
  relocated nominal storage graphs; preserve the separate Go compiled-backed
  Item visibility failure and the portable shared-state regression.

- Complete runtime-dependent named overload/generic selection, live function
  references and callable result contexts beyond the checked non-generic call
  completion boundary. Preserve final-nullable defaults and native partials.
  Extend checked nongeneric helper results to fully open consumers,
  runtime-dependent types, general contextual factories and open typed patterns. Preserve staged
  initialization and native carrier ownership. Resolve the retained call-order
  question without hiding the Go differences or changing the spec implicitly.

- Add repeated-eval compilation reuse with correct namespace invalidation and
  bounded artifact/loader ownership; measure repeated-eval applications.
- Complete retired executable/proof, Error/interface and declaration scope graphs
  after dynamic type replacement. Native struct and named-union storage, including
  recursive graphs and source-backed carriers, now survive checked extensions. Complete fully dynamic typing, remaining generic callable exports,
  relative namespace routing and value/type/callable interchange. Preserve the
  exact replacement/private/method reference differences. Complete unknown-receiver
  method/UFCS calls, general simple indexed writes, runtime-dependent operator overload
  selection and remaining comparison contexts. Stored reads, nominal indexed updates
  and callable/partial values now use checked producer-owned native bridges.
- Align Go Future !T postfix propagation with §12.3, preserving handles inside
  indexed/optional/results while observing a task that itself produces a result.
  Align comparison value views with §12.3 as well; retain the separate dynamic
  incompatible-result validation-order difference.

- Complete remaining mutable nominal representation conversions, equivalent
  callable generic/overloaded contexts and runtime publication. Complete shared
  planning for initial carrier kinds, named union
  identity, polymorphic callable families, type-growing dependency cycles and
  unsuffixed numeric writes across widths. Complete heterogeneous callable
  argument contracts, partial values and joined captured proof contexts.
  Complete generic/overloaded/method/operator/indexer placeholder contexts and
  unconstrained callable inference. Preserve annotations and exact flow values.

- Complete general JVM method splitting, constant-pool/name limits and resource
  diagnostics beyond the checked code/local/stack bounds. Preserve original
  large-source failures and the new cached literal/digest controls.

- Extend qualified native-speed coverage beyond the checked small signed-i64
  indexed loops, interface-return and generic-slot rows, and the four refreshed
  call controls. Broaden safe key/storage shapes
  and profile remaining native misses without delaying stores or dropping
  numeric, error or scheduler behavior. Preserve compiler-scoped qualification
  for older interface, adapter and union records; other means remain unqualified.

- Continue language completeness while the host is busy. Before another float
  optimization, obtain profiling of the actual argument-specialized
  body and separate conversion, reduction-guard, inlining and loop-shape costs.
  Four conversion variants are unselected; do not infer a win from partial or
  concurrent timing. See `v12/design/graalvm-float-conversion-trials.md`.

- Review deferred implicit accesses and shorthand receiver storage in the
  normative audit. Current explicit named-parameter rebinding is corrected.

- Review the repository wrapper's stale compiled static-boundary census input
  digest. The performance selection report is fixed with all 23 closures
  invalidated, without advancing historical snapshots or measurements.

- Extend local type inference and native union/flow storage to captured cells,
  conditional writes, inferred early returns and heterogeneous callable rebinding.
  Retain exact evidence for still-unresolved captured/callable contexts.
  Inspect actual argument-specialized bodies when profiling the float
  miss; retain every earlier benchmark input and oracle.

- Complete nominal conversion when source and consumer representations differ;
  extend declaration identity to runtime generations and independently relocated
  packages. Materialize checked first-use generic slots and blanket proofs, and
  review namespace ownership and atomic publication.

- Complete heterogeneous callable/value/union/arity dispatch, dynamic nominal
  interchange, namespace/protocol scope and remaining checker omissions.
  Preserve reference member Error/narrowing/Display probes, namespace-local
  Apply and canonical-import preload failures, and static Array lookup gaps.
  Checked field reads and foreign bridges do not establish a complete dynamic
  ABI. Obtain the final compiler's qualified 71-row window and profile retained
  misses. Current handoff: `v12/design/graalvm-foreign-interface-bridges.md`.

- In progress: evaluate two-arm await selection with separate predicate and
  commit profiles, preserving every protocol effect. The primitive-mask trial
  regressed and remains unselected; both new variants pass focused checks and
  remain isolated pending a paired warmed comparison. See
  `v12/design/graalvm-small-await-snapshots.md`.
- In progress: validate general void self-call backedges for recursive code,
  preserving argument effects, local lifetime, handlers/captures and scheduler
  progress. The second candidate passes broader validation and changes only
  quicksort across 390 JAR payloads. Scratch-initialization variants pass focused
  checks. Contended diagnostics show no reliable gain; qualifying windows were
  unavailable and all variants remain unselected. See
  `v12/design/graalvm-void-self-tail-calls.md`.

- Complete callable specificity and static/generic method inference through
  the shared target matcher, runtime-polymorphic overload dispatch/values,
  unresolved/type-qualified and null-safe partial targets, and all
  visibility/coherence rules. Reconcile the
  pending non-callable-field collision policy. The approved inherent-method
  tie-break remains part of the callable contract. Complete transparent cyclic/expanding union
  graphs, full outcome/shorthand interchange and truthiness, arbitrary value
  control-transfer contexts, unresolved/forward captures, and mixed interface
  Error detection. Complete remaining source/kernel ABI
  and await kernel exports. Keep
  preceding compilers/evidence immutable and capture the selected pinned
  stdlib cache as well as canonical reference sources.
- Inventory every v12 semantic surface against JVM tests. Audit Graal-only
  examples against the spec; use the Go interpreter as an output oracle where
  it implements the specified behavior.
- Complete primitive numeric types and boundary shape validation. Current
  lowering has native `f32`/`f64`, narrow integer carriers, and native long pairs
  for 128-bit integers.
  Finish remaining numeric/context/helper rules, wide array storage, ranges,
  general contextual widening, and primitive interface proof coverage.
- Complete dynamic namespace operations, value/callable/type interchange,
  compiled-to-dynamic callbacks, class identity, redefinition, and
  recoverable errors without losing JIT visibility of stable targets.
- Finish remaining imported declaration graphs, contextual/flow typing, newly
  introduced pattern bindings after failed matches, recursive return
  inference, and control-transfer/cleanup paths. Preserve source errors and
  the ensure-error fixture's recorded missing stderr oracle.
- Complete general interfaces and stdlib/kernel source lowering, Awaitable
  registration/wakers/callback captures/result types, open/safe/partial spawned targets, custom
  error details/identity, cancellation/flush races, and blocking host calls.
- Profile the preserved historical misses in channel handoff, floating
  arithmetic, result processing and dispatch, plus the nullable field loop's
  remaining CPU cost. Establish fresh results for the current compiler.
  Keep the optional deterministic fixture executor distinct from production
  scheduling; three serial-order fixtures remain recorded mismatches.
- Integrate a representative verified Graal-vs-native-Go performance corpus,
  covering arithmetic, collections, text, nominal/generic dispatch,
  closures, dynamic code/redefinition, and concurrent applications. Expand
  support through shared language mechanisms when a workload is blocked.
- Keep source files below 1,000 lines and individual tests below one minute;
  split parity groups further as conformance coverage grows.

Select subsequent implementation from concrete conformance failures and
measured generated-code/runtime costs. Profile stable hot paths, allocations,
JIT compilation/inlining, and invalidation before adding optimizations.

The executable inventory is `v12/graal/check_conformance.py`. The current
compatibility result and timing disposition are stated above. The adjacent
source manifest binds corpus, benchmark inputs, controls and compiler identities.
Preserve older windows and experiments as historical records; their scores do
not establish this compiler's performance.

## Existing runtimes and historical evidence

The Go tree-walker and compiler remain semantic comparison tools. Keep
existing behavior green and preserve all unrelated changes. The earlier
compiled/bytecode performance records and scoreboards remain historical
measurements for those implementations, not JVM performance evidence.

The previous roadmap is retained in
`v12/design/semantic-bytecode-handoff-2026-09-14.md`. It records the rejected
MoveValue and other bytecode experiments and the inherited repository-wrapper
census/hash mismatch. Do not erase or manufacture historical evidence to make
that wrapper pass. Validate the changed JVM package directly while reporting
any unresolved broader gate accurately.

WASM, new language syntax, unrelated Go/bytecode optimization, broad stdlib
redesign, and archival v10/v11 work remain deferred.

## Guardrails and handoff

- The v12 spec and canonical Go AST are authoritative. Share frontend syntax
  and semantic contracts; report implementation mismatches as bugs.
- Use general primitive/kernel and nominal lowering. Never special-case
  named containers, application names, benchmark inputs, or expected results.
- Runtime-defined code must preserve late binding and whole-symbol atomic
  replacement. Unsupported boundary shapes must report errors, not execute
  stale targets or silently fall back to the old interpreter.
- Use repeatable verifier-backed comparisons against semantically equivalent
  native Go, with source/settings/artifact identities and raw samples.
- Put large build/profile workspaces under disk-backed `/var/tmp/able-work/`
  and delete them when the job finishes. Raw samples/logs stay out of the repo;
  commit summaries only (see AGENTS.md "Workspace & Repository Hygiene").
- Update logs/design records after each tranche. Remove completed tasks here.
  State what comes next, why it matters, and what it entails.
