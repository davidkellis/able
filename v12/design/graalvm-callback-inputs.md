# Callback inputs from partial contracts and ordinary uses

V12 §7.1.5 and §7.2 allow omitted callback annotations to be inferred. A named
function that calls or forwards its callback carries useful constraints even
when its callback result is still unknown. Previously these examples agreed in
both Go runtimes and failed before GraalVM code emission:

```able
fn invoke(value:i64,cb){cb(value)}
fn relay(value:i64,cb){invoke(value,cb)}
fn main(){saved:=fn(value){value+2_i64};print(relay(17_i64,saved))}
```

Partial callable input contracts now resolve without first requiring their
result. This includes generic aliases and successful Option/Result callable
values, with declaration scopes and bound arguments retained. Final ordinary
specialization still validates complete contracts and constraints. Future is
not unwrapped into a callable context.

For unannotated formals, a bounded analysis follows direct invocation, stable
aliases, single-target named forwarding, typed stores and native receiver fields.
Other arguments constrain generic inputs before the callback body is inferred.
The analysis uses lexical identities, original defining scopes and semantic
parameter/dictionary equality. Unresolved overloads do not choose a signature.
Recursive cycles and a 128-node budget stop analysis conservatively. Unknown
parameters occupy shadow placeholders; they never become successful values.

A stored unannotated lambda receives agreeing input constraints from later uses
before its initializer is scanned. Its runtime allocation, captured locations
and result inference still happen at the declaration. Reassigned bindings and
unstable aliases cannot supply this evidence. Complete signature checks remain
invariant: incompatible i32/i64 inputs and different optional result contracts
reject under §7.2.2. Explicit annotations and method owner constraints remain
active. The input-only contextual copy does not carry a speculative return type
from another candidate. Stored copies preserve any already established complete
context. The original AST is unchanged.

Method inference temporarily seeds the native receiver in the same input
analysis. This is inference metadata, not a new captured runtime argument. The
normal nominal translation and callable ABI emit all values. There are no named
container/workload rules, added runtime interpreters or erased-result adapters.
Kernel await input inference is a fallback in this general analysis; raw kernel
resolution still respects aliases and source shadowing. The prior source-shadow
negative was a documented unsupported case, not a normative rejection rule; it
now executes 19 in all three runtimes.

The shared fixture executes static and runtime-defined direct/forwarded calls,
partial aliases, mutable captured storage, stored aliases, native methods/records
and optional callables. Six original source probes and their expected outputs
are retained. Earlier failed test sources are also retained: one alias lacked
required grammar spacing, and one nonnullable function incorrectly used nil
propagation. The final optional example handles nil with `or { raise ... }`.
An early manual JVM fixture command omitted ABLEGRAAL; the retained error is a
harness failure. Subsequent independent fixture runs configure the compiler.

The matched performance program defines its body only at runtime. Each side
creates a small captured record and ordinary callback, forwards that callback
through two named functions, and sums its native i64 result in the same bounded
loop. Native Go uses ordinary functions/closures without artificial noinline
barriers. The independent checksum is n*(n-1)/2+7*n. Installation, compilation,
launch and warmup are outside steady samples and kept separately. Java scheduler,
IO and await classes are unchanged; general tasks still use virtual threads.
Normal background activity is permitted, with timing after this checkpoint's own
broad correctness runs and checksum smokes. Every cohort and JIT event remains
visible, including misses; favorable averages do not certify other workloads.

Remaining inference includes arbitrary local data flow, qualified or overloaded
forwarding, open result/argument types and full closure coverage. Retired
executable/proof graphs, host boundaries, broad concurrency and complete language
coverage remain separate open work. No complete v12 section or universal native-Go
speed claim follows from this change.

Checkpoint: `/var/tmp/able-graal-callback-usage1`. Final measurements and review:
`../docs/perf-baselines/2026-11-02-graal-callback-inputs.md`.

Two further overload probes remain unsupported in the parent and selected JVM
compilers and both strict Go modes. The explicitly generic version has a concrete
`fn(i64)->bool` candidate and a `fn(i64)->R` candidate, with an untyped lambda
returning i64. The JVM reports `function lam_0 returns Z`; the Go checker reports
no matching overload. The ordinary single-target input fix does not establish
candidate isolation across complete overload planning. Keep these sources and
raw diagnostics under `candidate-isolation1` and `candidate-isolation2`; do not
adopt the diagnostics as a normative rejection rule. The initially untyped
second declaration also triggers a Go duplicate-declaration diagnostic. V12 §7.7
requires independent candidate checks without consulting the enclosing return
value. Further overload work must distinguish these cases and preserve captured
proofs and complete callable signatures.
