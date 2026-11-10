# Scoped generic members and stable native views

Current selection: compiler12/source6 in
`/var/tmp/able-graal-scoped-owners-t4_zry9h`, with 5822 frozen inputs.
The integrated compiler passes full JVM and measured 29-row acceptance;
its compatibility corpus remains 504/523.
Full v12 conformance and broader application parity remain incomplete.

## Implementation

Ordinary static imports remain in their original lexical module. Open receiver
calls can cold-specialize a visible generic owner or constrained free function
without publishing static imports into a public dynamic namespace. Stored
fields retain priority; ordinary specificity, ambiguity, constraints, renamed
imports and the approved inherent-method tie-break use the shared matcher.
Unrestricted free-function fallbacks and lexical callable captures keep their
existing paths.

`META-INF/able-jvm-scoped-program` retains exact source bytes, module/file order
and native nominal images. The helper reparses this retained program, verifies
its input bytes and uses the original caller's module. Modifying a source file
after compilation cannot change an existing executable's body.

Native fields stay in the original Program. Producer-owned Lookup capabilities
link typed getter/setter handles, preserve `$defined` checks and forward extern
functions to their original bodies. Helpers skip original initializers.
Only required native global/host ABI graphs become external nominal images;
logical identity and emitted class digest must both match. Marking every
nominal image external broke independent Box sharing, and that rejected attempt
is retained. Unavailable capabilities raise inspectable Able errors.

Cold specialization is bounded by the original Program Class identity, rather
than package text: at most 64 completed cached entries and eight guarded shapes
per site. Helper loaders own temporary directories through a Cleaner. Interrupted
compilation is evicted, allowing an unaffected concurrent caller to retry;
deterministic failures remain cached. The compiler4 cancellation failure and
compiler5 concurrent recovery controls are retained.

Scoped bootstraps return their guarded MutableCallSite directly. Wrapping its
dynamicInvoker in a ConstantCallSite left the native binding factory behind an
indirect reinvoke. Direct sites let Graal see the factory and captured aliases.
Other users of DynGenericProfiles retain its MethodHandle API.

Generated non-Future capabilities implement NonObservingView. FieldValue records
that stable property, avoiding repeated polymorphic observes() calls. Futures
retain observation, memoization, nested handles and exception behavior. Arbitrary
host ValueViews continue querying observes() dynamically; a changing-host oracle
checks value, outcome and observed-layer boundaries.

Spawn preparation evaluates receiver/arguments and validates captures in the
caller. General bodies use the existing virtual-thread scheduler. Argument
failures reach the caller; body failures belong to the Future. Bound values keep
the original receiver and nested Future results retain handles.

## Nullable kernel storage

Kernel gap filling uses ordinary nil conversion through a small helper factory.
A raw Java null is not a valid native optional/result carrier. Option/Result
storage helpers include the complete logical element identity, preventing
collisions between differently nested types sharing the Outcome JVM class.

The storage predicate examines actual nil leaves, including !nil, ?Error,
Error | nil, aliases and nested named unions. It protects union cycles. Reusing
the parameter-omission predicate missed !nil; compiler11 reproduced the raw-null
failure while both checked Go modes returned nil. Compiler12 corrects this
without changing argument omission, propagation, void-containing union coercion,
or whether nil/void may implement Error.

Array.set still completes with actual void. Indexed writes retain the converted
assigned value or the setter Error. Returned errors, raised exceptions, false,
void, nil and stored Future handles retain their existing contracts.
Negative write_slot indices remain a separate mismatch: the JVM ignores them
while both Go modes raise. This correction does not establish complete bounds
or default-value semantics for every non-nullable element type.

## Validation and performance evidence

Compiler5/source3 completed the first full increment:

- JVM: 1437 roots, 3578 terminal passes and 2 skips.
- Each checked Go mode: 3382 terminal passes and 3 skips.
- Frontends: 835 terminal passes and 1 skip.
- Every preceding ID/status remains; terminal cases finish below one minute.
- Scoped vet, ten exact strict negative diagnostics and identical cold build pass.
- Corpus: 503/522; nine compile errors and ten default diagnostic cases remain.
  Every preceding source/oracle/status remains; passing fixtures execute twice.
- The root wrapper retains three existing bytecode-budget fingerprint failures.

Its 27/29 qualified timing disposition is retained. The scoped bound row misses
at 25.524485x. imported_spawn_generic has a fast 0.172663x mean but remains
unqualified: cohort 0 overlaps ForkJoinPool.runWorker compilation.

All following experiments retain five cohorts, checksums and JIT phase reviews:

| Compiler / change | Ordinary ratio | Retained ratio | Disposition |
| --- | ---: | ---: | --- |
| compiler5 / initial implementation | 0.658386 | 25.524485 | retained row fails |
| compiler6 / write-path outlining | 0.650419 | 24.648391 | rejected |
| compiler8 / exact native closure bridge | 0.648008 | 30.325678 | rejected |
| compiler9 / non-observing marker | 0.625594 | 1.252094 | retained row still fails |
| compiler10 / marker + direct profile site | 0.652231 | 0.662238 | both rows qualify |
| compiler11 / first integration | fresh rows retained | 0.666834 | incomplete validation |
| compiler12 / complete nil-leaf correction | 0.646298 | 0.665983 | all 29 representative rows qualify |

Compiler10's retained paired 95% interval is 0.655573–0.668977; compiler12's is
0.654952–0.677217. All five timed windows are clean. Results apply only to their
recorded binaries. Compiler12's remaining 27 rows also qualify on fresh measurements.
Compilation, installation, first execution and excluded warmup are separate.

The imported-spawn private harness now records a fixed two-second excluded
carrier hold after warmup. Raw timestamps must independently prove the gap.
Normal host activity is permitted; monitoring is informational and does not
select cohorts. Earlier unqualified windows are preserved.

Compiler12 passes all 30 focused cases and both strict Go fixture/parity
harnesses for shared fixtures 13_43 and 13_44. Full JVM cases, strict diagnostics, scoped vet, identical cold build, corpus
continuity and all timings have completed on this selection. Complete
preceding Go/frontend lanes are reused only after checking 4307 unchanged
inputs and every preceding fixture; the new fixture runs in both Go modes.

The initial shared JVM test omitted ABLEGRAAL and failed in its harness; the
corrected test-only source5 and failed log remain separate. Compiler11's
interrupted full-suite/timing attempts have no completion marker. All rejected
binaries, source snapshots and raw records remain available.

## Process and remaining work

JFR execution stacks can include inlined frames. The later Graal inlining log
confirmed write_slot was inlined and identified the indirect observation and
factory calls. Use that evidence before attributing costs to native storage.
Logical union structure, rather than a shared JVM carrier or parameter-omission
policy, determines how a nil element is represented.

All jobs run serially through the verified 3 GiB/zero-swap runner, with a 2 GiB
high limit, 128-task limit and 8 GiB host reserve. Sixteen preceding frozen
workspaces were verified unchanged. The final evidence is sealed after independent data and publication review.

Remaining work includes opaque polymorphic schemes, lexical generic callable
captures, additional foreign executable/constructor graphs, complete normative
acceptance, bounds/argument-omission alignment and broader concurrent/IO
applications. Existing source-checking, void-union, inferred propagation and
nil/void/Error questions remain explicit. Neither this increment nor a finite
benchmark set establishes universal native-Go parity.


Final verification: 1442 JVM roots/3583 terminal passes/2 skips; combined verified
Go coverage 3384 passes/3 skips per mode; frontends 835 passes/1 skip. Every
preceding ID/status remains, and all terminal tests finish below one minute. The
corpus is 504/523 with unchanged earlier sources/oracles/statuses. Ten strict
negative fixtures match exactly. Three existing wrapper fingerprint failures
remain separate. All 29 representative warmed rows qualify; maximum mean
0.793180x. No full-v12 or universal application claim follows.

The independent audit rechecks 290 raw implementation/cohort streams, all
checksums, intervals, JIT windows, 90 raw archives, 1138 compressed reports and
15 original-image references. Generic/open-worker excluded settling gaps are
verified from raw clocks. Cleanup reclaims 15.919 GiB logical and
16.183 GiB allocated file data. No OOM is observed under the bounded
runner. The sixteen preceding frozen workspaces remain unchanged.

Public records: `v12/docs/graal-scoped-generic-members-2026-11-06.json` and
`v12/docs/perf-baselines/2026-11-06-graal-scoped-generic-members.md`. Independent
audit: `/var/tmp/able-graal-scoped-audit-bc0hmtlm/independent-data5.json`.
