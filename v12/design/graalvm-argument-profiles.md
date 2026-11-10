# Guarded specialization of loop arguments

Date: 2026-10-27
Status: verified increment; full v12 and universal 1.02 remain open.

Compiler e79ace5a591c9c1288427df51b566e6a0809483cf120db01ed6e15b024ea850a
specializes generated static methods with one long carrier argument and backward
branches. After 32 equal calls, a runtime guard selects a copy of the method
body whose parameter slot starts with that literal argument. Its first different
argument permanently restores the ordinary body. Selection uses primitive
signatures and control flow, with no nominal type or workload names.

Every invocation executes the body once. No result is cached. Public function
names and descriptors remain unchanged. Typed MethodHandles invoke the hot
body; only cold observation adapts a return to Object. Target changes publish
under a short lock, which is released before running user code. In-flight calls
always execute with their actual argument. The generated copy lives with its
original loader; no global map retains loaders or generated classes.

The copy retains the original constant pool and bootstrap methods. Its eight-byte
prefix loads a constant long and stores parameter slot zero, preserving switch
alignment. Exception ranges, debug positions, stack map deltas and uninitialized
object offsets shift accordingly. Unsupported metadata falls back to the ordinary
guarded MethodHandle. A source-resource lookup uses the owning class's origin,
so a dynamic child cannot accidentally copy a parent's Program.class.

A hidden-class probe omitted its method frames from ordinary exception traces.
The implementation therefore defines a normal class in the same package.
Compiler-owned synthetic body entries and internal global storage use package
access and remain absent from public Java exports. Able visibility still comes
from the checked module contract. Diagnostics recognize generated frames and
retain original Able locations. Dynamic definitions use the same compiler and
invalidation machinery.

The metadata transformation follows the
[JVM class-file rules](https://docs.oracle.com/javase/specs/jvms/se25/html/jvms-4.html)
and [switch alignment rules](https://docs.oracle.com/javase/specs/jvms/se25/html/jvms-6.html).
Class creation uses the caller's
[Lookup](https://docs.oracle.com/en/java/javase/25/docs/api/java.base/java/lang/invoke/MethodHandles.Lookup.html),
so references resolve in the same loader and package.

Behavior checks cover non-idempotent effects, void/boolean/float/reference and
optional carriers, fresh nominal identity, exceptions before/after specialization,
recursion, varying arguments, concurrent virtual threads, captured variables,
thread-local context, switches, protected regions and dynamic redefinition after
both targets specialize. A direct copy probe verifies the literal argument is
embedded. Another checks exact Able error locations after specialization.
JVM short passes in 80.179 seconds; vet and a byte-identical rebuild pass.
Fresh conformance is 265/373 selected and 301/373 in both canonical roots, with
all 373 preceding inputs/pass sets preserved and no compiler panics. Forty-seven
canonical compile failures, diagnostic/setup gaps and the 227-heading normative
review remain open.

The compiler includes the bounded-unit-step proof documented in
`graalvm-bounded-integer-loops.md`. Its standalone timing is mixed: array regresses
3.871% and text-array improves 7.372%. The first MethodHandle-only argument
candidate also mostly regresses. A separate 3,000-warmup compilation trace shows
its generic loop reaching the top tier while the forwarding wrapper stays at a
lower tier. The copied-body trace shows the specialized loop itself reaching
the top tier. Both rejected candidate sources, compilers, failures and traces
remain preserved; their measurements are not combined into a speed claim.

Fresh copied-body timing uses 200 excluded warmups, 100 samples and five cohorts.
Each comparison includes the preceding floating-context compiler, loop-only
candidate, copied-body compiler and native Go controls. All seven measured rows
improve over the preceding JVM, but only arithmetic meets 1.02:

| Workload | Current/native Go | Current/preceding JVM |
| --- | ---: | ---: |
| arithmetic | 0.804976 | 0.778470 |
| float_arithmetic | 1.319768 | 0.878374 |
| array | 1.077463 | 0.636241 |
| text_array | 1.098631 | 0.921480 |
| wide_array | 1.242825 | 0.784206 |
| wide_text_array | 1.107897 | 0.948986 |
| float_literal_context | 1.271290 | 0.939608 |

Launch and dynamic source compilation are excluded and recorded separately;
normal GC remains included. Stable arguments are an observed distribution,
not an assumption about all programs. Varying-argument performance still needs
its own broad measurements. No aggregate 44-workload result is established.

The same increment corrects native Go AOT field selection on unary pointer
receivers and preserves floating negative zero by materializing typed operands
before negation. All 17 shared float-context checks and broader focused native
regressions pass. The Go interpreter production sources remain unchanged from
the full strict checks recorded in `graalvm-float-literal-contexts.md`.

Next: ordered float-cast guards are under validation to expose numeric intervals
to Graal; broaden warmed and varying-input comparisons, finish runtime/dynamic
ABI coverage and the normative review. Full v12 and the performance goal remain
incomplete. The immutable source/evidence checkpoint is
`../docs/perf-baselines/2026-10-27-graal-loop-argument-specialization-source-manifest.json`.
