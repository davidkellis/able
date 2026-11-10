# Completion APIs return void

The maintainer approved this v12 correction on 2026-11-04. It is implemented in
the Graal backend, shared Go checker, native Go compiler and canonical external
`../able-stdlib`. The Go interpreters' definition API already returned void;
their Array methods now execute the corrected canonical stdlib implementation.
Frozen workspaces and the archived stdlib were not changed.

`dyn.Package.def` and direct `Array.set` return `!void`: actual void after
success, the original Error after failure. Merely changing an annotation would
leave the original nil-completion bug. Array's IndexMut delegation propagates a
failed write and explicitly produces void after success. Native set lowering
preserves returned bounds errors even when its result is discarded.

Postfix `!` and `or` retain value-based failure detection. Nil and Error fail;
ordinary false and void succeed. Shorthand, aliases and explicit unions are
transparent. `or` handles returned failures, while raised exceptions reach
`rescue`. Eval of explicit nil remains nil. Indexed assignment still returns
the assigned value or setter Error, including successful nil-valued writes.

Explicit source return contracts must accept every possible propagated
failure. The checker follows aliases/unions and does not let a generic return
parameter or a void alternative erase a known Error. Graal applies the same
membership rule without treating synthetic module initializers as annotated
source functions. Bare return is limited to plain void results; !void uses an
explicit void expression or return void. Dynamic return-contract failures
remain Able exceptions with diagnostics, rather than raw Java failures.

Native Go propagation returns through a distinct control envelope when an
expression captures control. Ensure still runs; rescue and or do not mistake a
return for a raise. Ordinary direct typed returns stay native. Only captured
return paths need carrier reconstruction; adding reconstruction to every
control check caused avoidable conversion and generated-label regressions.
Lambda returns are consumed by their own function boundary.

Existing positive examples were corrected to handle failures explicitly in
void functions. Future examples that intended to catch an exception now raise
explicitly instead of relying on invalid postfix propagation into void. The
canonical heap's void helpers likewise handle optional reads explicitly. One
benchmark setter needed `return void` in place of an invalid bare return; its
original source and failing control are retained, and its native reference,
loop, oracle and measurement policy are unchanged.

## Validation

Raw work: `/var/tmp/able-graal-immediate-join-r1jf3bs3`. Compiler SHA-256:
`09b983fd3dbfed2dda74ce1ca5f3d63009f7e6edd45c4048ac6a8efc8d0e023b`.
Independent cold and final rebuilds match. Final source guard covers 5456
inputs. Earlier intermediate failures, fixes and replays remain available.

- Full JVM campaign: 1262 passing roots, 2857 passing leaves and two skips.
  The final focused run passes another two added Future-set cases, alongside
  all completion and immediate-join regressions. Maximum campaign leaf: 21.66s.
- Full strict tree-walker and bytecode suites: 3206 passing leaves and three
  skips each. Bytecode explicitly uses `-args --exec-mode=bytecode`; an earlier
  environment-only attempt duplicated tree mode and is not bytecode evidence.
  Final bytecode maximum leaf: 14.85s. Changed exec fixtures were replayed.
- Checker: all 473 leaves pass. Native Go completion/lambda/cleanup tests pass.
  The broader selected native compiler audit passes 385 leaves and retains
  four failures reproduced with preceding compiler sources and stdlib:
  missing generated string-iterator wrappers (three tests) and a generic
  callable/union carrier assertion (one test).
- Canonical array and heap smoke sources pass in both CLI modes. Shared AST
  fixtures and execution fixtures pass their required Go harnesses. Direct
  nil/false/Error writes return void; assignment preserves its own result.
  Error aliases retain payloads. Host optional-void and completion values stay
  distinct from nil. Returned setter failures leave Futures resolved; raises
  retain exception behavior. All final focused leaves stay below one minute.
- Execution corpus: 475/494 after fourteen source/dependency corrections and
  sixteen timeout replays. The original 445-pass campaign is retained. Nine
  compilation failures and ten unverified diagnostic cases remain; all 227
  numbered specification headings still require normative review.
- Scoped vet and whitespace checks pass. The root wrapper retains three
  historical spec-fingerprint failures; evidence fingerprints were not rebased.

The full JVM campaign kept its backend/runtime source stable. Later native Go
control refinements, fixture/heap corrections and the added Future cases have
separate final replays; source4/source5 inventories record the exact changes.
The corrected bytecode full run uses final runtime, fixture and stdlib inputs.

## Measured task optimization

A separate general optimization recognizes a fresh native task immediately
followed by its unconditional explicit join. Only resolved kernel/primitive
operations proved not to suspend or invoke callbacks qualify. Caller argument
preparation, mutations, task context, failures, cancellation and wakers remain
observable. Other tasks continue to use virtual threads. User methods do not
inherit this proof from an operation's name.

The unchanged eight-call kernel workload measures 0.034444x native Go. All five
paired cohorts and the upper descriptive 95% interval (0.041508) meet 1.02.
JVM compilation/invalidation is absent from timed phases. Normal host activity
is retained under the maintainer's policy. Warmups are excluded and checksummed:
200000 per JVM cohort and 100 per native Go cohort, followed by 10000 samples.
All 1100500 payloads match. All 122 short checksum smokes pass after the one
source correction; these smokes retain historical dependency snapshots for
checksum continuity and do not qualify performance or current stdlib semantics.
Earlier 13/18 performance qualifications do not transfer to this compiler.

Cleanup removed 7.36 GiB apparent (7.46 GiB allocated) from this session's
inactive private Go caches and scratch. Frozen sources, compiler binaries,
final completion jar, testmains, phase logs and raw results remain. The next
checkpoint must use fresh scratch and caches.

## Remaining decisions and next steps

Three semantic questions remain open: general coercion into unions containing
void; inferred/top-level propagation, including its check timing; and whether
user implementations may make nil or void implement Error. This correction
chooses no wider rules for them and does not resolve every spec ambiguity.

Resolve those questions with positive and negative controls, complete the nine
corpus compilation gaps and diagnostic oracles, continue section-by-section
normative review, and requalify representative applications and concurrency
workloads. Full v12 conformance and universal warmed 1.02x performance remain
unestablished. See the dated validation JSON and performance note linked from
PLAN for exact commands, identities and retained failures.
