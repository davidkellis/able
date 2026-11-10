# Callback input inference through await wrappers

An ordinary wrapper of a kernel receive operation must preserve the callback
contract. The direct arm and the wrapped arm have the same runtime behavior:

```able
fn receive_arm(h: i64, cb) { __able_channel_await_try_recv(h, cb) }
```

Previously a call with `fn(value) { value }` failed before compiling this
wrapper. The diagnostic eventually reported an unavailable Add operation when
the awaited value was concatenated with a string. The underlying error was a
missing callback parameter type. Failed inference supplied a zero/Unit placeholder
to the later diagnostic; no successful Unit callback had actually been inferred.
The direct form and both Go runtimes execute the retained async-task examples.

Generic argument inference now consults direct uses of an unannotated callback
formal in kernel await operations. A raw receive supplies the semantic payload
input type. Send and mutex arms have zero callback inputs; incompatible uses do
not choose an arbitrary context. The ordinary lambda machinery fills missing
parameter annotations and infers its result independently. It does not impose
a generic boxed result on a callback that returns i64, bool or a native struct.
Existing explicit parameter and return annotations retain their contracts.

The analysis uses the same intrinsic-name resolution as emission, including
import aliases, source-function shadowing and the declaration's lexical home.
Resolved formal names can shadow ambient entries. The shared AST remains intact;
the existing contextual-lambda copies hold derived annotations. No container or
workload name selects the rule. This is a kernel callback boundary, rather than
a special nominal translation for Channel or a user wrapper's name.

Coverage includes static and runtime-defined wrappers, aliases, native result
carriers, shared payload identity, closed-channel nil, explicit annotations,
incompatible callback arities and source shadowing. A cross-package example
retains the declaration's kernel alias despite a caller function with the same
name. The common fixture checks 14 output lines in both Go runtimes and the JVM.
General reverse inference through arbitrary forwarding chains, stored callbacks,
method wrappers and unresolved callable contracts remains unfinished. An
unannotated callback forwarded to a source-defined shadow function still needs
more general usage inference; its explicitly typed counterpart executes 19.
That limitation is not a normative rejection rule for all future compilers.

The initial concurrency investigation found historical fixture/spec differences.
V12 §9.2 requires an instance receiver typed as Self (or `fn #`); an untyped
parameter merely named self is not that declaration. The typed copy of the
ping-pong example passes all three runtimes. The fairness fixture stores the
canonical i64 ChannelHandle in an i32 field. The original and minimally edited
copies also retain strict Go CLI typechecker differences. Separately, §7.7
explicitly forbids overloaded interface method names, so accepting that older
fixture would violate v12. None of those fixture sources or expected outcomes
is rewritten to improve the census. Raw explorations remain under
`/var/tmp/able-graal-interface-overloads1`.

Early minimal probes awaited in main, which the Go runtimes reject; the selected
comparison runs inside spawn. Early unit tests used the import-free prototype
compiler helper; the selected cases load the canonical kernel instead. Original
failed probes and test logs are retained. Do not mistake those harness failures
for successful coverage or change the source to hide an inference defect.

The new runtime-defined benchmark sends an integer to a buffered channel,
constructs its receive arm through an ordinary function, commits the callback,
and reduces the native result. Its native Go control uses a channel, an ordinary
callback wrapper and a single-arm select. Both execute in a spawned suite.
The independent checksum is `n*(n-1)/2+7*n`. The selected bootstrap defines the
program only at runtime; earlier duplicate static bootstrap diagnostics remain
unranked and separate. Compilation, installation and warmup are excluded from
steady samples and retained as their own records.

Scheduler and Java synchronization code are unchanged. General tasks remain
virtual threads, with cooperative cancellation and scheduler integration. Timing
starts after this checkpoint's own JVM correctness batches; unrelated activity
remains permitted and monitored. This is no quiet-host admission rule. Recursive
JIT phase review, paired cohorts, checksums and retained misses still apply.
No storage or callback milestone establishes full v12 or universal Go parity.

Frozen inputs, builds and raw checks live in
`/var/tmp/able-graal-await-result-context1`. Final results belong in
`../docs/perf-baselines/2026-11-02-graal-await-wrappers.md`.
