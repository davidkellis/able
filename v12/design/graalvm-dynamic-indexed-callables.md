# Dynamic indexed and optional callable values

The preceding selected compiler (`03c9c212`) rejects `callbacks[index](arg())`
inside runtime-defined bodies at installation. Both Go interpreters execute the
successful case and evaluate the callee before its arguments. Their non-callable
diagnostic bypassed Able rescue. Sections 6.10 and the compiled/dynamic conversion
rules require invalid callable adaptation to raise Error, so the shared Go call
fallback now exposes that failure as a raised runtime Error. Explicit argument
exceptions keep their original value.

The JVM lowerer retains logical indexed Result values in storage and requests a
checked callable projection only when invoking or adapting them in the dynamic
realm. It stages the callee and argument values before those checks, preserving
argument order, captured targets, mutation/aliasing and operand stack prefixes.
Function/generic/partial calls keep the shared typed callable ABI; nominal Apply
uses existing interface selection and nominal translation. Static unhandled
indexed invocation remains rejected.

The same boundary now supports optional callable values such as
`callbacks.get(index)(arg())`. A separate callable view peels optional/Result
alternatives only for this checked use. It does not erase nil/Error from stored
values or change general dynamic operand resolution. Nil raises Error after the
arguments execute. The stdlib Array methods are explicitly imported in the shared
fixture; nominal application uses the canonical Apply interface rather than a
colliding local definition. Imported generic Iterable declarations also exposed
a general union omission: stored generic closure families now use the ordinary
reference-payload union representation alongside monomorphic functions.

A separate general correction retains the results of computed calls at function
and block tails. The old syntax classification recognized only identifier and
member callees and emitted other calls as discarded statements, then supplied
void. Every non-print FunctionCall is a value statement regardless of its callee
AST shape.

Prescan slots end before the scratch/temporary block. Values staged during
emission must allocate beyond totalSlots and already materialized locals;
reusing prescan allocation produced invalid category-two frame padding. The
initial failing compiler/test logs remain preserved. The new allocator reserves
fresh typed locals, and the live-double-prefix regression verifies this path.

## Correctness evidence

The indexed-only compiler `a4653fc5` has a closed reproduction, full JVM short
pass (368.031 seconds), strict full Go passes (189.857/189.470 seconds), vet and a
381/420 canonical audit preserving every preceding input/oracle/status. Two
previously invalid nullable regex fixture sources were then migrated with both
checked Go modes/JVM agreement and unchanged oracles, yielding 383/420.

Two old synchronization fixtures now import the canonical error types rather
than declaring unrelated local types with the same names. Separate checked Go
and JVM probes retain their original output. Original sources and migration
hashes are preserved. This corrects fixture identity assumptions, not runtime
short-name matching. The remaining scheduler-order fixtures still depend on
non-portable interleavings or races under sections 12.1.1 and 12.2.4.

The shared fixtures `13_19_dynamic_indexed_callables` and
`13_20_dynamic_optional_callables` cover direct, generic, partial and nominal
Apply calls, failed reads, argument effects and captured-target replacement.
The final focused JVM checks pass in 22.484 seconds; strict root fixture/parity
checks pass in 0.719 seconds. Additional JVM checks cover stored values, generic
partials, argument exceptions, category-two values, nullable parameters, callback
context, void results, computed-call tails and static rejection. The old compiler
reproduces the optional-call installation failure on the exact new fixture.

The optional/union compiler reproduces `2f55830982f9a098aeda57252e27cc8ddf83a4733957af3e31728785fede7d08`.
The shared corrected Go reference reproduces `9f10923f3f2fe00ad7150a181bb7516647c2c5395ecd366f3d03c40846d1feb5`.
The final frozen JVM short suite passes in 517.247 seconds, with both strict full
Go packages passing in 276.785/274.289 seconds. Checker, vet and all 1,093 Unicode
cases pass. A separate ordinary generic-closure union probe passes both checked
Go modes and JVM; its added focused JVM regression passes in 0.096 seconds.
The canonical audit passes 386/421: eleven compile failures, ten unverified
static diagnostics, three scheduler-order mismatches and eleven unverified
setup cases remain. All 419 original oracles and 380 preceding passes are
preserved; exactly the four recorded source migrations and two new passing
fixtures explain the change. The other 415 sources and statuses are unchanged.

The server restart interrupted result collectors while some test subprocesses
survived. Their incomplete logs remain retained. The owned orphan JVM test was
terminated before rerunning; no unrelated process was touched. A detached
collector now records commands, exit statuses and elapsed times durably. All
required full checks completed on that rerun. Completed raw checksum reports
were independently validated and reused rather than silently rerunning them.
All 61 workload smokes pass, with 182 warmup/910 sample checksums valid and all
134 preceding benchmark inputs unchanged; those short windows establish no
performance ratio.

A separate original-source audit executes all eleven setup-marked fixtures.
Ten match their original outputs; `13_05_dynimport_interface_dispatch` exposes
a real unsupported nominal/interface return at dynimport. These probes do not
replace the corpus harness's setup-unverified status or establish setup order.
The current dynamic linker admits scalar carriers; its child-first loaders do
not generally share nominal identities. Merely accepting an interface-shaped
call descriptor would not solve that identity/implementation evidence problem.

## Performance evidence

A new representative workload defines four local callable choices at runtime,
selects through indexed Results and consumes the result. The equivalent Go
control keeps the same callable choices and effects. The checksum is computed
independently. The old 134 frontier inputs and all old native controls remain
unchanged. This is workload 61, appended to the existing sixty.

On compiler `a4653fc5`, an explicitly unranked shared-machine diagnostic with
1,000 excluded warmups, 100 samples and five alternating cohorts validates all
10,000 warmup/1,000 sample checksums. Mean JVM/Go time is 0.220759761, with all
five cohort ratios below one. This is exploratory evidence only, not a qualified
performance pass and not a timing result for the later optional/union compiler.
The selected final compiler's separate warmed diagnostic also validates every
10,000 warmup/1,000 sample checksum, with mean JVM/Go time 0.217627192. Its five
cohort ratios range from 0.202492142 to 0.229008983. This second shared-machine result remains
unranked and does not establish the 1.02 gate.

Graal's actual inlining trace shows all four lambda targets and bodies inline;
the cold checksum-smoke timing did not justify a speculative megamorphic-call
optimization.

Both qualified controllers never started timing because unrelated active work
prevented sixty continuous idle seconds during the admission window. A read-only
monitor now distinguishes genuinely stopped processes: all threads must be T,
the process must be childless and untraced, and own/child CPU counters and start
time must remain unchanged across observations. Sleeping S tasks still block;
resume or CPU changes invalidate admission/timing. Every observation is retained.
The Linux state/counter definitions are documented in the
[kernel proc documentation](https://www.kernel.org/doc/html/latest/filesystems/proc.html).
The three monitor-policy checks pass; no unrelated process was killed or resumed.

The fresh final-compiler controller covers all sixty preceding workload windows
plus the new indexed-callable row. Admission failed without starting timing;
no new full-frontier score is available.

Prior compatibility, String-cache diagnostics and the historical 56/60 qualified
score remain attached to their original frozen sources. New results cannot be
substituted into those records. The four historical performance misses, general
dynamic values/unions/arity, nominal interchange and full 227-heading normative
coverage remain open. Full v12 and the universal warmed 1.02 limit remain unmet.

Artifacts: `/var/tmp/able-graal-dynamic-indexed-callables-*`,
`/var/tmp/able-graal-dynamic-optional-callables-*`, and
`/var/tmp/able-graal-dynamic-callables-final2-*`.
