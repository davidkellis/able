# Required Future contexts for non-returning spawn blocks

A fresh `spawn do { raise issue }` can now retain an explicitly required
`Future T` handle in the JVM compiler. Before this correction, a typed local
could observe the failure while constructing the binding; a typed field,
argument, return or Array element could fail compilation. The task body has
no successful result to convert. Its required Future payload supplies the
body's return contract, while raised failure still belongs to the task.

## Inference and emission

Return inference previously erased both `kindNever` and an empty completion
to `void`. A compiler-private signature flag now retains whether inference
found no normal completion before that normalization. The ordinary inferred
return stays unchanged. Required Future context uses this flag only for a
fresh spawned block, alongside the existing open-result contextualization.
It rebuilds the method descriptor and, for captures, the closure descriptor.
No generated runtime operation, scheduler branch or carrier allocation is added.

Recursive inference snapshots and restores this flag with the return signature.
An unsuccessful or unstable component cannot leave provisional abruptness in
cached signatures. Existing anchored and rejected recursive inference roots
are included in the selected final regression run.

A block that can return void or a known numeric width retains that result.
An already constructed Future keeps its payload type. Negative controls check
the returned Error from a failed typed binding; they do not claim that current
checking rejects those assertions at compilation. An uncontextualized raising
block retains the previous inferred Future void handle. This correction does
not introduce a public bottom type or a broader return-inference policy.

Four additional postfix-failure controls (literal nil, concrete Error, optional
and result values) reject in required Future i64 contexts before and after this
change, in both checking modes: 16 rejected compilations. Strict diagnostics are
identical. Unchecked literal cases now reach the propagation return-contract
rejection instead of the earlier Future payload mismatch. This establishes no
broader inferred/top-level propagation policy. The first probe included an invalid
nil pattern in an i64-or-Error match; the corrected isolated probe removes it.
Both raw probe reports are retained.

## Observable concurrency and failures

The captured regression creates a task waiting on a channel before the caller
prints `stored` and releases it. This detects accidental caller-side observation.
After completion, two value observations see failure and a counter remains one.
Implicit typed observation re-raises the original Boom, whose code mutation is
visible through the original alias. Future.value failure wrapping and implicit
observation remain distinct. General tasks continue to use JVM virtual threads.

Explicit contexts cover locals, fields, function returns, parameters, typed
Array elements, aliases and generic nominal fields. Payload controls include
void, nil, bool, optional/result unions, Array, another Future and a function.
The lowering is based on a function body's flow and required type; it has no
container-name-specific rule.

The shared fixture is `exec/12_24_spawn_abrupt_contexts`. It exercises both Go
interpreters and both official fixture harnesses with strict checking. No Go
runtime/checker, parser/AST, kernel, canonical stdlib or language-spec change is
needed for this compiler correction. Frozen workspaces and archived stdlib
remain untouched.

## Evidence and process

Raw evidence is retained in `/var/tmp/able-graal-spawn-context-56acgjn4`.
The preceding sealed checkpoint is `able-graal-open-format-03z6hf61`.
Read `review3.json`, `actual-checks3.json`, `artifact-control3b.json`, resource
reports and the published validation record for final counts and exact scopes.
The complete acceptance gates remain open.

The first strict probe put independent programs in one source directory and
therefore produced duplicate declarations. Corrected probes isolate each case.
A capture probe omitted its Channel import; the final source imports the kernel.
Initial focused2 runs changed an environment variable that compileFile does not
use to enable source checking. They establish lowering behavior, not strict
checking. Final positive tests explicitly invoke checkCompilerSource on an
independent AST before lowering. Strict CLI probes and official fixture runs
remain separate evidence. All initial logs are retained.

The first final AST audit counted nested serial/goroutine scheduler subcases as
additional fixtures. The corrected audit verifies all 183 fixture names plus 54
valid nested scheduler nodes in each mode; no test is rerun or skipped to repair
that aggregation mistake. Both audit scripts and the initial failed audit log
remain retained.

Use exact path/version markers when adapting workflow scripts. Do not replace
bare version numerals, fixture numbers, test counts or benchmark warmup counts.
Keep each test below one minute and validate explicit fixture pass names to
avoid vacuous selectors. All expensive work uses the original bounded runner.

## Performance and remaining work

This correctness increment makes no speed claim. The last JIT-clean warmed
comparison of the full pipe application remains 229346.832 ns for Able versus
103329.450 ns for independently written native Go: 2.219569x elapsed time,
above the <=1.02 target. This is retained evidence for the preceding compiler,
not a new qualification for this compiler. Fresh application checksum controls
are deliberately unranked. Fresh artifact comparison isolates each application in its own module and finds
all JAR entry contents, including all 1423 class images, identical to the preceding
compiler on the same inputs. This is no performance improvement and supplies no
new timing qualification. The initial comparison incorrectly compiled benchmark
siblings together; its duplicate-main failure remains separate.

One strict, instrumented full-pipe run produces checksum 8189175. It makes one
65536-byte write returning all 65536 bytes, and sixteen 4096-byte reads followed
by EOF. Thus no Able-level partial-write retry occurred in that execution. A
separate instrumented native-Go run has the same checksum, one full write and
14 Read calls, with growing requested capacities. These are single executions
whose map counters perturb scheduling, not warmed syscall counts or timings.
They narrow the next profiling questions without attributing the latency gap
to a cost that was not observed. Raw sources, binaries, counters and original
reference hashes remain in pipe-calls3.json and go-pipe-calls3.json.


A JFR diagnostic runs the unchanged argument-specialized guest for 20000 warmups
and 40000 checksum-checked profile calls. Guest frames have 3283 execution samples
and 191 native-method samples, retained separately. Leading execution locations
are Array_u8.push BCI 33 (1460), host unsigned-array result conversion BCI 19 (597),
ArgumentProfile.$profileBody$run BCI 725 (576), and Futures.poll BCI 6 (376).
These are sampled locations, not elapsed-time shares or evidence of failed
inlining. The specialized-body prefix adds eight bytes; its BCI 725 maps to the
original final checksum loop at BCI 717. Array storage is already byte[], as
confirmed by disassembly. Do not propose wider-to-byte storage as a new fix.

The profile includes 2192 young collections, one compilation, one compilation
failure from JVMTI state change and seven deoptimizations. JFR startup perturbs
compiled state; this is not a clean timing window. Allocation weights are sampled
estimates. Separate native/CPU samples and retain the raw JFR before selecting a
change. Investigate private construction/growth, validated unsigned host copying
and bounded polling independently. Preserve the rejected private Array phase and
counter-trial records; no optimization from either experiment is selected here.
The first disassembly request tried to load a runtime-generated ArgumentProfile
class from the archive. That fails as expected; corrected archive-only disassembly
and the recorded runtime frame remain separate. JFR reanalysis itself succeeded.

Continue the normative phase/oracle review, broader open/interface/native-free
and consumer selection, redefinition/foreign graphs and representative native-Go
application coverage. Profile pipe construction, unsigned-array host conversion,
scheduler and actual write-size/partial-write costs before selecting optimizations.
Preserve host copies until ownership is proved. Fresh required spawn blocks are
covered here; broader bottom inference and inferred/top-level propagation policy
remain distinct questions. General coercion into unions containing void and user
implementations making nil/void implement Error remain unchosen.
