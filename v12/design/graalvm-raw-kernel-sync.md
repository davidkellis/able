# GraalVM raw channel and mutex boundaries

Status: raw kernel operations and tested value transport implemented; full v12
and the universal warmed native-Go limit remain open. This follows
`graalvm-error-payloads.md` and spec 12.1.1, 12.5–12.7. No parser/AST,
normative spec, Go production source or canonical stdlib source changed.

## Runtime and value contract

`__able_channel_new/send/receive/try_send/try_receive/close/is_closed`,
`__able_mutex_new/lock/unlock`, and the three raw channel/mutex await helpers
now call the same Chan, Mutex and AwaitProtocol runtime as typed operations.
Imports, aliases and qualified kernel exports retain ordinary name lookup;
local bindings and source functions can shadow raw helper spellings.

RawSync maintains separate process-wide channel/mutex registries, atomic i64
identities and concurrent publication. Runtime-loaded code shares these
registries and the ordinary channel/mutex state. The compiler supplies the
kernel boundary directly; no Go interpreter, reflection or nominal-container
name selects the implementation. Like the Go references, raw registries retain
their entries for the process lifetime. Automatic reclamation of unreachable
numeric handles remains future work.

Raw sends use the existing semantic field-value carrier, preserving primitive
width/signedness, char, nominal identity, aliases, nil/void and captured
formatting evidence. Option/Result/union carriers expose their logical leaf.
Forwarding an already-erased value keeps the same carrier. Generated static
packing methods use a compiler-owned fallback owner, because local zero in a
static function is not a nominal receiver. Packing/projection temporaries stay
inside those methods and cannot change the caller's exception frames.

A required type can project the carrier after identity guards, allowed numeric
widening or nominal checks. Optional/result/union conversions reuse shared
language conversions. Explicit narrowing and char/integer conflation are
rejected. String concatenation requires a String leaf rather than formatting
an arbitrary value. General interface proof recovery, arbitrary erased calls
and other open operations remain incomplete; unsupported proof projection
reports a compile error. No unchecked host Object cast supplies a language type.

Zero channel handles block independently on send/receive until cancellation;
two nil operations never rendezvous. Try-send returns false, try-receive
returns nil, and close raises ChannelNil. Buffered ordering, rendezvous,
draining, cancellation and Go-style mutex ownership reuse the typed runtime.
Unknown raw calls fail the bounded-spawn purity proof, so blocking work cannot
run inline under that optimization.

Raw await factories snapshot ordinary evaluated arguments and create the
existing runtime arms. Receive adapters decode their optional transport to a
semantic value, supplying nil on closure and checked typed callback parameters
when declared. Only a winning arm invokes its callback. Fairness, registration,
commit, losing-arm cancellation and nil-channel suspension share AwaitProtocol.

Runtime ABI registration includes both root bootstrap declarations and pending
dependency declarations. Dropping either inventory breaks nominal identity
across loaders. Standard compiler-owned synchronization errors are ambient;
unrelated user declarations never acquire those identities from a short name.

## Validation and retained failures

Accepted compiler `/var/tmp/ablegraal-v12-raw-sync-factory` has SHA-256
`78ff1e50c88e3ccdeaa6e92bb35853f107511d5579076f9b4c87ffccf77c413a`.
The preceding c203c766 compiler and its first timing window remain separate.
A direct rebuild matches byte for byte. Focused tests cover forwarding, aliases,
scalar widths, char, nil, checked contexts/outcomes, runtime-loaded registries
and errors, buffered/closed channels, rendezvous, await callbacks, mutex wakeup
and cancellation. Both full strict Go interpreter packages pass (163.146s /
162.962s), and both checked CLI modes match the new seventeen-line shared fixture.
The accepted JVM short suite passes in 162.424s and vet passes; the preceding
c203c766 suite passed in 197.646s. Additional focused checks retain
scalar narrowing guards, char identity, outcome contexts, import aliases/source
shadowing and captured formatting. Final canonical conformance is 334/390,
preserving all 389 preceding inputs and 331 passes without panic. Twenty-eight
compile failures, ten diagnostic checks, eleven setup checks and seven output
mismatches remain. The root wrapper retains its historical performance-ledger
failure after validating 390 seeded fixtures and 391 fixture directories.
The first quiet 49-workload window under c203c766 passes 29/49, with twenty
misses and no failed runs. All 106,000 excluded warmup and 98,000 timed checksums
match. The new raw-channel row takes 1.034761x Go and remains a miss; its five
cohort ratios are retained. Closed/open pattern rows take 0.803929x / 0.804393x.
The original 48-workload subset still passes 29/48. No gain is attributed to
unrelated semantic changes or timing variation.

Keep rejected compiler `6a4547d9` and its exact 4,066-source snapshot. It passes
333/390 corpus fixtures but regresses the existing exposed-hash-handle fixture.
The full JVM suite exposes three regressions: omitted bootstrap ABI entries and
two verifier failures from an attempted global exception-frame change. The
accepted correction keeps both ABI inventories and removes that frame change.
Earlier padding/uninitialized-local trials, union-conversion recursion and raw
dynamic i32-result rejection logs remain diagnostic evidence. The dynamic
registry test uses a supported i64 result to isolate the kernel boundary; it
does not establish general dynamic result support.

The new benchmark compares runtime-compiled raw channel send/receive against a
direct native Go `chan int64`, with an independent closed-form checksum. It adds
one workload to the unchanged preceding 48. Native Go does not simulate the
JVM's registry or semantic carrier. The smoke run is diagnostic only; the full
five-cohort window and every miss must remain visible.

## Performance investigation and retained trials

An inlining trace of the exact retained raw benchmark shows hash lookup work
in both channel operations. A paged registry trial bbdd2259 has a matching
direct rebuild. Its five-cohort native/baseline/current comparison checks all
3,000 warmup / 1,500 timed checksums and takes about 1.0285x Go. The following
formatter-reference trial cfe03923 takes about 1.0415x Go. Both miss the limit;
neither change is retained. Keep their complete cohort results and sources.
The registry remains the ordinary concurrent map.

A JFR diagnostic under cfe03923 samples substantial allocation weight for
FieldValue and boxed Long values. These are sampled weights from an instrumented
run, not exact per-operation allocation measurements. ThreadMXBean allocation
counts for the virtual-thread benchmark are unavailable and remain null.

The accepted buffer profiles its first eligible closed primitive metadata.
Exact kind, width/identity, unsigned flag, owner and formatter mode must agree;
otherwise the original FieldValue stays in the reference FIFO. A captured
formatter always retains the reference path. Numeric bits and truth flags use
typed arrays, preserving signed zero and NaN payloads. The buffer can mix both
representations, grow, wrap and drain without copying nominal payloads. There
is no container-name or benchmark-name compiler branch. A primitive decoded
from the arrays retains its original metadata and owner; only its unobservable
boxed representation is recreated. Guarded source evidence is not discarded.

Buffering alone (67f37907) does not improve throughput enough. The accepted
compiler also moves repeated cold kernel error-dispatch trees into generated
helpers. Callers preserve scratch-local writes and the order of type/message
observation. Numeric helper identities include the declaration-owned error
classes, preserving nominal selection. Hot callers keep the same checks and
exceptions, with fewer repeated bytecodes for the JIT to inline.

A native/baseline/factoring-only/combined comparison checks every 4,000 warmup /
2,000 timed checksum. Factoring alone (66aaed1a) takes about 1.0846x Go; the
combined compiler takes about 1.006x and meets 1.02 in that comparison. Keep all
variants and their matching rebuild overlays. The independent full 49-row
window below is the acceptance evidence; no passing secondary comparison can
replace a miss in that window.

## Final independent window

The accepted compiler's full quiet window passes 30/49, with nineteen misses
and no failed workloads. Every 106,000 excluded warmup and 98,000 timed checksum
matches. Raw channel transport takes 1.005797x Go and meets 1.02 on the mean;
its five cohort ratios are 1.004982, 1.026789, 0.994070, 1.010190 and 0.993202.
That variation remains visible; this result is not a per-run or universal speed
guarantee. Closed/open pattern rows take 0.794988x / 0.794275x Go. The original
48-row subset still passes 29/48. No optimization gain is attributed to unrelated
rows or timing variation. Initial compilation, installation and warmup remain
recorded separately from warmed throughput.

## Remaining boundaries and reference findings

Several old concurrency fixtures contain unrelated gaps: untyped first
parameters do not satisfy v12's Self receiver rule; i64 kernel handles do not
implicitly narrow into an i32 field. The error fixtures declare user types that
the Go reference chooses by short-name lookup; this backend preserves nominal
identity. Keep those failures and inputs intact. Canonical concurrency error
providers still need a general payload/wrapper design that preserves their
ordinary declared message/cause bodies and field shape.

Early versions of the new fixture also exposed a final loop in an unsupported
value context, nil-result propagation through a future observer, Go's
requirement for await inside a spawned task, and an in-scope helper named status
interfering with future.status lookup. Their sources/logs are retained. The
accepted fixture isolates raw APIs with valid Self declarations, explicit
bounded receives, ordinary observer joins and spawned awaits. The broader
control-flow, outcome and callable-resolution findings are not resolved here.

Complete canonical host IO/adapters, general erased calls/interface evidence,
typed/raw constructor/handle interchange, scheduler lifecycle and all remaining
corpus/diagnostic/setup checks. The 227-heading normative review, pending indexed
assignment result decision and universal warmed 1.02x native-Go requirement
remain open.

Final source, dependency closure, both whole timing windows, every trial/artifact,
JFR/inlining diagnostics and exact compiler reconstruction are recorded in
`../docs/perf-baselines/2026-10-27-graal-raw-kernel-sync-source-manifest.json`.
The checkpoint keeps the previous source/artifact chain intact. Development
parser/verifier/recursion failures are diagnostic records; only the explicitly
reconstructed compiler variants carry matching binary provenance.
