# Typed await protocol on the JVM

Date: 2026-10-26
Status: correctness checkpoint measured; full v12 and the 1.02 performance
limit remain unestablished.

The preceding immutable checkpoint is
`graalvm-polymorphic-closure-values.md`. Preserve its compiler, source snapshot,
inputs and evidence. Current await work extends that checkpoint.

The compiler now adapts ordinary Awaitable implementations to the shared
`AwaitProtocol.Arm` interface. Readiness, registration, default and commit
methods use normal nominal method selection. Results use the shared coercion
rules, including heterogeneous joins. Callbacks are ordinary typed closures,
with captured cells, function values and arbitrary supported result carriers.

Arm expressions execute once in source order, before wrapper allocation.
Arrays and arbitrary Iterator/Iterable inputs are collected once through
ordinary loop lowering, including iterator cleanup. The runtime snapshots the
collected list. It probes every non-default arm, rotates ready choices, uses
at most one default, registers before parking, and probes again before sleep
and after wakeup. Registrations are cancelled on success, failure, cancellation
and stale wakeups. Timer deadlines use monotonic elapsed time and saturating
millisecond conversion; callbacks execute in the awaiting task.

Native futures, channels and mutexes use that same selection engine. Futures
allocate completion listeners lazily; mutex wakeups run after releasing the
state lock. Channel registrations are lazy and share the ordinary channel
lock and blocking queues. Unbuffered rendezvous atomically claims the peer's
whole selection. A losing arm never consumes a payload. Registrations retain
the arm identity and waiting thread, so duplicate entries and shared arm
objects do not confuse separate tasks. A selection cannot pair with itself.
Stale native commits retry without running the callback.

A source-defined Awaitable can wrap a native arm and wrap its waker. During
registration, a scoped context identifies the enclosing choice even through
those wrappers. A choice can reserve only one native resource. Internal
wakers publish a flag and unpark directly; arbitrary channel wakers run
outside the channel lock. Locks are never held while invoking user callbacks.
The registration context is restored across nested registrations.

Canonical kernel default/timer hooks return typed Awaitable values. Native
channel/mutex constructors also produce first-class Awaitable values suitable
for arrays and ordinary protocol calls. Receiver-first kernel function exports
share member-call lowering, respect aliases and lexical shadowing, and do not
privilege ordinary nominal types. The legacy undeclared `Await` spelling
remains a prototype compatibility boundary; a source-defined or imported
`Await` uses ordinary method resolution.

Loading canonical concurrency sources exposed missing non-nil facts after a
guard transfers control. Stable local bindings now retain the false condition
after terminating if/elsif arms with no else. Facts are scoped to the statement
sequence and exclude writes/captures; they cannot escape a loop through break
or continue. This general correction lets the canonical channel iteration
implementation pass optional values to its typed visitor.

The grammar now treats await as a unary expression. Operand calls, members,
indexing and propagation remain inside its postfix operand; postfix operations
on the awaited result require parentheses. Three new corpus cases and parser
AST tests cover these shapes. The full grammar corpus passes. No AST structure
or mapping was changed. Generated parser assets were rebuilt and Go was forced
to relink them.

Runtime cache admission follows the Java source inventory, including nested
classes. Required await helpers are checked before accepting a cache hit.
Await/channel coordination helpers share identity across dynamic class loaders;
generated user nominal classes retain their normal local identity.

Kernel constructors now follow declaration identity through aliases and copied
definition values. Ordinary nominal Channel/Mutex constructors retain ordinary
lowering. A native Mutex definition retains its kernel kind when copied. Module
channel initializers retain their declared element context.

The new shared fixture `12_16_typed_await_protocol` passes strict tree-walking
and bytecode execution and produces the expected JVM output. Both full strict
Go interpreter packages pass. JVM short/vet, parser and dynamic rendezvous
checks pass in the current build, including nil-channel pending readiness and
immediate closed-send errors. The root
wrapper still stops at the historical performance-ledger check after validating
371 seeded entries; this is not a whole-repository pass.

The current compiler is `/var/tmp/ablegraal-v12-await-current`, SHA-256
`333dea38ede2189e010520925193f81f49238752da1bf87af5c78615cb8eb8fb`.
It has a matching rebuild, JVM short/vet passes and captured source under
`/var/tmp/able-graal-await-current-checked-source`. Fresh single-run conformance
is 261/371 selected, 297/371 canonical and 298/371 corrected canonical, with all
370 preceding fixture inputs and passes retained and no compiler panics.
The extra corrected-root pass is a scheduling-dependent future ordering match;
it is not credited as a semantic fix. Canonical failures remain 48 compile
errors, six output mismatches, ten diagnostic-unverified and ten
setup-unverified rows. All 227 numbered spec headings remain inventory-unverified.
Go AOT rejects the new fixture's Array Awaitable return context; this failure is
retained separately from the passing interpreter results.

Scratch evidence uses `/var/tmp/able-graal-await-*`. The pre-edge compiler
`/var/tmp/ablegraal-v12-await-final` has a matching rebuild and captured checked
sources under `/var/tmp/able-graal-await-final-checked-source`. Its selected
three-run matrix passes 261/371 selected and 297/371 in both canonical roots,
preserving every preceding input/pass. Two old await fixtures and the new
fixture now pass. Its source and current source remain separate.

The new `bench_await_protocol.py` measures dynamically compiled native channel
receive/default selection with captured callbacks. Native Go uses an ordinary
buffered channel and select. Both suites run in one spawned task; launch and
dynamic definition are outside timed samples. A separate arithmetic oracle
checks every iteration sum. The first attempted run failed before timing
because module-level Channel.new lost its declared element context; the
general initializer fix now has a regression.

Isolated 200-warmup/100-sample/five-cohort timing passes two of four fresh rows:
roundtrip is 0.001406x native Go and yield 0.034356x; handoff misses at 1.628075x
and the new await pilot misses at 4.021938x (726,425 vs 180,616 ns per 10,000
steps). All 11,000 warmup and 5,500 timed checksums match. Handoff's mean is
lower than the paired predecessor, but process variability does not establish
a gain. Virtual-thread allocation counters are unavailable. All regular GC
costs remain included. All 42 preceding workload inputs remain unchanged;
older timings, including String and generic-closure misses, remain historical.
There is no fresh aggregate 43-row score.

A separate JFR diagnostic identifies repeated ReentrantLock operations and
atomic cursor increments, with sampled Long/Received allocations. Registration
state checks currently reenter the channel lock. Remove that repeated locking
and avoid advancing fairness state for a sole ready arm, then measure a new
candidate against this retained checkpoint. Sampling is diagnostic evidence,
not an exact allocation count or an additional primary timing cohort.

Next: reduce measured channel/selection costs, retain reproducible
source/artifact evidence, and continue
remaining v12 gaps. Raw concurrency kernel handles, broad dynamic values,
dependent/inferred callable contexts, host interop and other retained failures
remain incomplete. Indexed-assignment and dyn.Package.def result decisions
remain pending; normative spec text is unchanged.
