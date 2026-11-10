# Dynamic concrete overload publication

The next implementation checkpoint publishes concrete overload families through
the same producer-owned specialization path as generic exports. Full v12
conformance and the overall warmed 1.02× native Go target remain unfinished.

## Problem and implementation

A dynamic package containing `fn work(n:i64)` and `fn work(n:bool)` previously
exported only JVM names such as `work$overload$0`. An importing ordinary call or
`spawn work(...)` could not resolve the source name. The source name is now
published as a family template. The producer's existing matcher selects a public
declaration from semantic argument types, including producer-owned open values.
This preserves the ordinary rules for arity, widths, nullable arguments,
specificity, visibility, and generic/concrete families.

An all-concrete family infers the selected body's actual return type. The
consumer's requested result must not select an overload or reject the call
before the selected body runs. A mismatched result is checked after that body;
its effects and original raised exception therefore precede a conversion error.
Arguments still finish evaluation and validation before entering the body.

Native compatible calls retain direct method handles. Incompatible native
results use a return filter that constructs a fresh diagnostic on invocation.
Encoded open results use the existing checked scalar projector with a result
diagnostic. Future value contexts observe the memoized task before validating
the result, including opaque nominal payloads. Handle contexts validate the
complete Future payload graph and private evidence without observing the task.
Returned Errors, raised exceptions, nil, false, and void keep their distinct
contracts. No general union-with-void coercion decision is made here.

Spawn captures a family template before evaluating its arguments. Argument
effects may replace the package family, but the captured template still chooses
the old declaration. Later calls see the replacement. The selected native
Callable runs its body in the task, after caller-side argument preparation.
The existing specialization cache and namespace invalidation protocol apply.

## Pure task proof

The initial spawn benchmark missed the target: an overload forwarding entry
lost the closed-body proof and used normal task scheduling. A compiler-generated
entry can now retain the proof of its immutable selected declaration when it
forwards each parameter in order with exactly matching parameter and return
types. Literal substitutions, omissions, conversions, captures, and return
adaptations do not qualify. The existing proof still rejects live helpers,
free names, effects, context operations, loops, and nominal dispatch, and the
combined syntax cost must stay within the existing scheduler bound.

The proof belongs to the selected body, never to a source name or function
signature. Redefinition tests replace a pure family member with a blocking
Channel body, observe a pending task, release it, and then replace it with a
different pure body. General tasks continue to use virtual threads. The general
scheduler implementation is unchanged.

## Go reference alignment

The Go tree-walker and bytecode interpreter previously kept only the last
declaration in a dynamic definition. A definition batch now replaces the old
family on its first declaration and merges subsequent named declarations.
Nested definitions restore the enclosing batch. Ordinary package assignments
replace bindings and refresh the dynamic registry; lambda values do not form
overload declarations. Batch bookkeeping retains package/name keys rather than
temporary lexical environments.

Dynamic visibility filters individual declarations before selection. A private
first or last overload does not hide public alternatives or become a candidate
for an external dynamic call. Static import behavior is not changed.

## Validation and evidence

Active workspace: `/var/tmp/able-graal-public-overloads-a6sg4mb2`.
The source manifest is `source4.json`; the selected candidate is `compiler4`.
The preceding frozen checkpoint remains read-only at
`/var/tmp/able-graal-imported-spawn-dc7uvrea`.

Full JVM: 1367 roots/3385 terminal passes, 2 skips. Each strict Go mode: 3290 passes/3 skips across all 1689 roots and 16 fresh exec batches. Frontends: 835 passes/1 skip. All preceding IDs/statuses remain; every terminal case is below one minute. Both scoped vet checks and a byte-identical cold build pass.

The new shared fixture checks ten output lines in both Go modes and the JVM.
All 5688 live/frozen inputs match; 32 changed/new inputs are recorded. Three
result-order oracles were corrected and their full affected batches rerun.
The initial failed runs remain retained. Fresh fourteen-row timing qualification
and the independent corpus check are linked in the dated evidence.

The first Future/Error test draft inferred `Future Fault` while declaring
`Future (!i64)`. It was corrected to construct an explicitly typed `!i64` payload;
this does not relax Future invariance. Prototype logs and a diagnostic-only trace
JAR remain separate from selected evidence. Production Diagnostics is unchanged.

All heavy jobs use the verified 3 GiB cgroup ceiling, 2 GiB high watermark,
zero swap, 128-task ceiling, and host-memory reserve. Build/test processes are
serialized. Temporary caches belong to this session; previous frozen workspaces
and the archived stdlib remain untouched.

The resource summarizer initially assumed every scope survived until sampling.
Three short reporting commands finished before the first half-second sample;
their limits were verified but their counters and peaks were unobserved. The
summary now records these explicitly and requires zero OOM counter snapshots for
every selected build, test, and timing job. It also delays its own reporting long
enough for sampling. The original reporting failure remains separate evidence.

[Dated measurements](../docs/perf-baselines/2026-11-05-graal-dynamic-concrete-overloads.md)

## Remaining work

This closes source-name publication for tested concrete dynamic families. It
does not complete runtime-polymorphic overload values, first-class live family
references, all generic inference/result contexts, wildcard dynamic imports,
unknown-receiver method dispatch, or every protocol overload context. Generic
families retain their existing expected-result inference behavior; broader
invalid-result ordering still needs review.

Retain the Go single-function primitive parameter-enforcement difference: an
early replacement test passed a boolean to a single i64 declaration, and both
Go modes accepted it. The final replacement test uses valid i64 calls and does
not treat that pre-existing behavior as an oracle.

The existing corpus failures and unverified diagnostics remain explicit. Further
application timings require their own native references, checksum checks,
excluded warmup, retained cohorts, and JIT phase review. Earlier performance
qualifications do not transfer to this compiler automatically.

Keep the outstanding spec questions about general coercion into unions
containing void, inferred/top-level propagation, and user implementations of
Error for nil or void. This change does not settle those questions.
