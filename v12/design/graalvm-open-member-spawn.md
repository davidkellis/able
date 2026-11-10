# Open member preparation for spawned calls

Date: 2026-11-04
Status: implemented within the scope below; full v12 and warmed 1.02x remain open

## Contract

v12 §12.2.2 prepares a spawned call in the caller. Resolve the callee once,
evaluate arguments once in order, and finish parameter conversions before
submitting the body. Safe navigation skips member lookup and arguments for a
nil receiver. Stored callable fields precede the ordinary scoped-method pool.
Partial application constructs a callable; it does not run that callable's body.
Owned placeholders retain invocation-time receiver/argument evaluation.

The preceding sealed compiler rejected open callable member targets and open
safe targets. An ordinary complete scoped UFCS target already worked. Baseline
reproductions retain both the failures and that passing control.

## Lowering

`spawn_open_member.go` reuses the ordinary field-first member plan. It saves
the receiver, probes its stored member, then prepares either the stored callable
or the statically representable scoped-method fallback. The caller snapshots a
callable field before evaluating arguments which could replace that field.
Producer preparation handles arity, literal adoption, conversions and partials.
Missing members fail before argument effects; a present non-callable member
retains precedence and fails after ordinary argument evaluation.

`spawn_open_safe.go` checks the actual nil alternative before preparing either
branch. A skipped call returns a resolved Future containing nil. Future-native
members retain the raw handle; ordinary value access uses the existing producer
observation protocol. Scoped UFCS can accept a pending handle directly.

A typed fallback now packs its result into the same semantic carrier as the
open branch. Mark that value as the task's actual result. Without the marker,
an outer `value() or { ... }` could observe an inner Future prematurely. The
regression holds the inner task behind a channel gate, checks `Pending`, then
releases it. Successful void, false and nil retain their distinct behavior.
Returned Errors preserve their payload and leave the Future resolved; raised
body failures leave it failed. Preparation failures remain caller exceptions.

Contextually typed owned placeholders use the existing safe-placeholder
builder before receiver evaluation. A regression invokes the constructed
function twice, changes the producer's receiver to nil between calls, and
checks that each invocation evaluates the receiver independently. Unresolved
placeholder type inference remains a separate gap.

This change adds no user-type/container shortcut and changes no scheduler policy.
General open calls still use producer preparation and `Futures.start`, backed
by JVM virtual threads. Pure compiler-proven construction retains its existing
permitted child-first lane. No old interpreter executes the Graal program.

The final amendment applies the actual-result marker at shared semantic payload
publication, including values already represented by FieldValue. A conversion-only
guard missed generic `T` returning the open carrier. The preceding sealed compiler
hangs on a five-second gate reproduction. Direct/safe generic identity calls and
a generic function returning `spawn do { value }` now all preserve the pending
inner handle. Moving marking to the shared boundary prevents call/block drift;
this is transport correctness, with no new union or propagation rule.

## Validation and limits

The machine-readable selected-run results are in
`../docs/graal-open-member-spawn-2026-11-04.json`. Raw evidence is under
`/var/tmp/able-graal-member-results-5qs4055h`; the preceding sealed Error-method
checkpoint remains unchanged. The new shared fixture is
`exec/12_29_open_member_spawn`. Earlier prototype failures remain in raw logs.

The native Go AOT harness exposes a separate mixed-runtime wait on this fixture.
It prints `argument`, then its default serial execution stalls before the first
result. A test-only overlay requests a stack dump after 20 seconds. The caller
waits in the compiled Future-value bridge while both serial executor loops are
idle. This narrows the symptom; it does not establish the root cause. No AOT
production code, fixture skip, executor override or expected output hides it.
The original harness took 62.23 seconds including its 60-second deadline; it is
retained as a failed check, outside the passing under-one-minute census.

The repository wrapper still stops on three historical bytecode-evidence spec
fingerprint failures. Parser/checker and interpreter results are reported
separately. No historical evidence is rebased to make the wrapper pass.

The preceding corpus result is historical: 489/508, nine compile failures and
ten diagnostic cases. A filtered check of the new fixture does not establish
490/509 for this compiler. The full 227-section normative review remains open.

## Task-cost experiment

The installed JDK's `ThreadContainers.java` selects an all-thread registry by
default. Startup option `-Djdk.trackAllThreads=false` selects a counting root
container instead. Both preserve virtual-thread scheduling; the latter's root
enumeration returns platform threads. Able's logical task registry is unchanged.
The local JDK primary source and its hash are retained with the experiment.

The same compiler and matched native Go benchmark are measured with and without
that option. Every cohort and normal host activity are retained. Warmup,
checksums, exact JVM flags, raw samples and JIT phase review are separate from
timing. The optional profile does not change the default launcher or establish
performance on other programs. Results and disposition are in
`../docs/perf-baselines/2026-11-04-graal-open-member-spawn.md`.

The preceding same-session checkpoint remains sealed at
`/var/tmp/able-graal-member-spawn-v_2m0qof`; its 219 files are verified unchanged.
Its full Go interpreter/frontend runs remain valid because their source and
fixture inputs did not change. Its JVM counts and timings remain historical.
Selected source and both JVM profiles are revalidated on the amended compiler.
Raw artifact compression and cache cleanup are indexed in the selected workspace.
Reanalysis must use fresh temp/cache paths and a fresh JDK wrapper; frozen wrappers
point into their own temporary directories. Decompress copies outside the sealed
workspace before running original analysis scripts.

## Next work

Complete explicit generic open specialization and unresolved placeholder/Apply
contexts; retain static/dynamic field and method precedence. Investigate the
native AOT mixed-runtime serial Future wait independently. All-raising blocks
used directly as value arguments still expose a wider control-transfer gap.

Profile remaining task allocation/registry costs and indexed writes with real
mutable workloads. The previous direct-Callable capture experiment remains
unselected; it measured lower allocation but did not prove a speed gain. Do not
transfer old timing qualification to a rebuilt compiler.

Align IndexError's canonical declarations with §11.3's u64 fields across the
stdlib, checkers and runtimes. Qualified dynamic package headers, general
union-with-void coercion, inferred/top-level propagation and whether nil/void
may implement Error remain explicit open decisions. This tranche changes none
of those contracts.

Investigate producer-owned per-value pure/bounded body proofs using the existing
AST analysis. Unknown/parking/stateful callables must retain virtual threads; a
function signature alone is not proof. Keep callback, mutation, cancellation,
waker and fairness controls before selecting a faster lane.


Verified cleanup/compression reclaimed 1,204,978,584 logical bytes in the
amendment workspace; combined with the preceding same-session workspace this
is 3,159,454,017 logical bytes (about 2.94 GiB). Raw data and failure records are
preserved in hash-verified archives; global/shared caches were untouched.
