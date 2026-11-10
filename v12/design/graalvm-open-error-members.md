# Error members after open transport on GraalVM

An Error returned through a runtime-loaded callable must retain its interface
methods after an `or` handler returns it into an inferred binding. Previously,
`failure := operation() or { err => err }; failure.message()` lost the Error
method context. Inspecting it inside the typed handler worked, which masked
the missing capability in the preceding open-spawn control.

The compiler now attaches the language-owned Error member view to transported
Error values. The view supports `message`, `cause`, and the runtime's existing
Error payload projection. Bound methods retain the original receiver; mutation
through another alias remains visible. Returned causes retain Error operations,
and absent causes remain nil. Safe access still short-circuits only nil.
Successful ordinary values do not acquire Error methods.

Stored nominal fields retain their existing precedence. An Error implementation
with a `message: String` field still returns that field for open member access.
An explicitly typed Error helper can call the interface method. The new shared
fixture uses a `code` field to exercise methods without a field-name collision;
the JVM-specific cases separately check the collision and payload fields.

## Loader ownership

Adding generated bound-method classes to every Error view initially broke
otherwise unchanged nominal graphs. A nominal field's assignment-failure path
can depend on an Error view; that view then depended on per-module callable
classes. The nominal sharing proof correctly refused to share the graph.
Consequences included incompatible global representations, failed FutureStatus
patterns, and an initializer that reported an undefined captured binding.

The selected implementation moves the native operations to shared Java runtime
helpers and gives the thin generated `ErrorValueView` canonical checked runtime
ABI ownership. Its bytes are independent of the source module. The nominal
dependency proof is unchanged. Error is a language-owned interface boundary;
this adds no special lowering for a user-defined nominal type or container.

Java declarations for the language Error and Outcome ABI are compile-only
inputs. Their class files are excluded from the helper map; the existing Go
class emitter remains authoritative. Adding the declaration requires explicit
`java.lang.Error` qualification in five helpers. Their existing class bytes,
including GeneratorRuntime's Stop class, match the preceding compiler.

A later full run caught another regression: forming the bound method's type
identity eagerly registered unused `Fn0` interfaces in direct-call-only
programs. Shape metadata and interface emission now have separate registration
steps. Error member identities use the shape-only path; actual function
carriers still request their interface. The existing direct-call artifact test
remains unchanged. The interrupted intermediate run is retained, and final
validation uses the corrected compiler.

Open calls use native interface dispatch after the existing capability lookup.
Bound spawn prepares a Callable for the existing `Futures.start` path. Scheduler
policy, virtual-thread parking, cancellation, call profiles, and Future result
markers are unchanged. No reflection or Go interpreter dispatch is introduced
for these Error method bodies.

## Validation and interpretation

Focused cases cover retained, bound, safe and spawned methods, causes, live
payload aliases, runtime bounds errors, explicit built-in errors, success values,
arity/evaluation order, missing members, and successful versus failed `!void`.
An ownership guard checks the compile-only declarations, helper classes,
identical generated views across unrelated modules, and runtime ABI metadata.
The earlier open-spawn Error test now retains the untyped Error before calling
its method, replacing the narrower typed-handler workaround.

The shared fixture runs in both strict Go interpreters, native Go AOT and the
JVM. Full JVM checks, corpus checks, short benchmark checksums and independent
warmed comparisons are recorded separately. The first prototype's failures
remain in the raw evidence. Testing compiler source requires running the right
Go package: `compileJar` uses the package under test, and `buildAblegraal` builds
that package regardless of an `ABLEGRAAL` environment override. A baseline
environment variable alone does not select old compiler source.

The new benchmark obtains an Error through a dynamic package, captures its
message/cause methods, and repeatedly reads constant results. Its native Go
reference uses ordinary interface method values. Graal can remove invariant
work; this narrow workload does not establish the cost of changing payloads,
polymorphic receivers, arbitrary Error implementations, or an application.
Every warmup/sample result and all five cohorts are retained. Launch,
installation and warmup remain outside timed calls. Host activity is permitted.

## Remaining work

The previous IndexError return diagnosis was too broad. A dynamic lambda can
return IndexError using the current signed fields. Explicit `u64` fields fail
because §11.3 declares unsigned fields while both the canonical stdlib and the
ambient JVM declaration currently use `i64`. That declaration/runtime/checker
alignment remains a separate task; this change does not alter the spec or
canonical stdlib to conceal it.

General union-with-void coercion, inferred/top-level propagation, nil or void
implementing Error, and qualified dynamic package headers remain unresolved.
The completion API correction's returned/raised distinction, actual void
success, assigned-value results and Error identity remain intact.

Complete the remaining open member/safe-member and explicit generic spawn
targets, declaration/inference gaps, full normative review, and native-Go
performance misses. Neither full v12 implementation nor the universal warmed
1.02x target follows from this correction.

## Native Callable experiment

An isolated candidate makes complete prepared native captures implement Java
Callable directly. It retains the same caller conversions and result markers,
but removes the thunk FieldValue and OpenSpawn.Prepared wrappers. Incomplete
calls still produce their ordinary partial function. Its full JVM suite,
checksum corpus and shared fixtures pass after unchanged-source deadline
retries; actual generated classes verify the direct Callable path.

The candidate remains unselected. Five paired cohorts used 500000 excluded JVM
warmups and 10000 samples each. The trial/previous descriptive interval is
0.674720–1.242321. All five trial phases are clean, but one preceding phase
retains deoptimization and compilation in virtual-thread tracking/ConcurrentHashMap
paths and the guest caller. The trial averages 1.255710x native Go and every
cohort misses 1.02. No warmed speed gain is established; all cohorts remain.

A separate allocation diagnostic uses the JVM's process-wide allocated-byte
counter. A retained allocation probe verifies that it counts virtual-thread
allocations; the individual parent virtual-thread counter still returns -1.
For one million task operations, the selected compiler records 777202216 bytes
and the candidate 673056392 bytes, about 13.4% less. These exact process counters
include library/task bookkeeping and do not attribute bytes to individual stack
sites. They do not substitute for warmed speed qualification. The unchanged
native reference records roughly 16000 allocated bytes per 100 operations.

Investigate virtual-thread lifecycle, task registry and context costs next.
Any worker reuse must preserve task-local state, await/generator ownership,
cancellation, host behavior and progress when existing tasks park. Do not infer
safe inline execution from an erased callable signature.

## Validation process

Both full runs retain one original 30-second process deadline. Thread dumps
show a virtual task waiting for compiler subprocess output; an older compiler
also exceeds the short diagnostic cutoffs. The unchanged program subsequently
produces every expected value. Only the deadline cases are retried after this
task's bulk jobs finish, with the original timeouts and failures retained.
Normal external host activity remains allowed. Every recorded terminal test is
below one minute; aggregate parent suites are excluded from terminal counts.

A filtered conformance invocation exits 1 even when its selected fixture passes,
because the tool also requires complete corpus selection. Retry review checks
the fixture's status, compiler hash and unchanged source/oracle hashes. The
initial interrupted retry driver and its successful first result are retained.
Earlier candidate focus jobs whose source was refreshed during execution stay
provisional; the stable full overlay run and focused remaining roots provide
the final candidate coverage.

Generated temporary jars and dynamic source drafts are preserved in a verified
compressed archive before their inactive directories are removed. Primary
measurement artifacts, source snapshots, failure logs and previous sealed
workspaces remain separate and intact.
Large primary JSON reports and JVM logs use verified gzip storage with their
original hashes recorded in the compression inventory.

Validation: `../docs/graal-open-error-members-2026-11-04.json`.
Measurements: `../docs/perf-baselines/2026-11-04-graal-open-error-members.md`.
