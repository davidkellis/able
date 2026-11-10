# Explicit generic arguments and comparison parsing

Date: 2026-11-06
Status: implemented and validated within the scope below; full v12 remains open

## Callable contracts

The shared JVM callable matcher now completes a missing final argument after
resolving explicit generic arguments and already-bound receiver parameters.
Equivalent nil-containing signatures, including !nil, aliases and named unions,
receive nil. An unresolved signature or a nonnullable Result remains required.
Completion copies the call's argument list; it does not mutate the canonical AST.

Explicit type arguments resolve in the caller's type environment. Parameter
signatures resolve in their declaration's environment. This distinction matters
for private aliases and same-spelled types in separate modules. Methods use the
same completion path, with receiver evidence retained before inference. Tests
cover free functions, closures, partials, methods, interface slots, dynamic
definitions, imports and caller-prepared spawned calls.

A declaration-fixed generic parameter also supplies an ordinary argument
conversion context. For example, identity<i64>(13_i32) widens its argument before
the call. Both the early generic walk and typed argument inference use this
rule. Locally inferred parameters still unify the original argument types:
mixed inferred integer widths fail in either argument order. Narrowing and
invariant Array conversions remain rejected. Error injection preserves the
original Error object's identity and later payload mutation.

Resolved nil contributes the parameter's complete nullable type rather than a
new incompatible generic binding. Open, cyclic and void-containing conversion
contexts do not acquire broader coercion rules from this change. The existing
void-union, inferred/top-level propagation and nil/void Error-implementation
questions remain open. Actual completion values, indexed-assignment results,
Future value/handle views and exception behavior retain their contracts.

## Angle-token ambiguity

The grammar previously rejected compact comparisons such as i<n while requiring
an adjacent angle token for explicit type arguments. A shared less-than token
and intentional GLR conflicts now preserve comparison and generic-call branches.
The grammar resolves the surviving branches using dynamic precedence. Generic
type arguments need precedence 2 because the call suffix has precedence -1;
otherwise done<T>(x)! can become a comparison when T is also a valid value name.
Breakpoint and match prefixes retain their established CST wrapper preference.

The implementation follows Tree-sitter's documented conflict and dynamic
precedence mechanisms: [writing the grammar](https://tree-sitter.github.io/tree-sitter/creating-parsers/3-writing-the-grammar.html).
No AST mapping or canonical Go AST structure changes. Regenerated node-types.json
is byte-identical to the preceding version. New grammar cases are added alongside
unchanged older expected trees. The generated C parser digest is recorded in the
Go binding, with a regression check, so ordinary Go builds relink changed C input.

The retained private trials show why broad frontend validation is required.
An initial token-only change broke existing spawn/map trees. An intermediate
variant passed the old grammar corpus but parsed a generic propagation expression
as a comparison, causing an existing checker negative to stop rejecting Error
propagation. That failure is preserved and corrected by the selected grammar;
the original diagnostic oracle remains unchanged. Comparisons, explicit generic
calls, spawned chains and T-named arguments now have direct parser coverage.

## Validation and evidence

Workspace: /var/tmp/able-graal-generic-tail-cg84cxqc. The slot-bounds checkpoint
and all earlier frozen workspaces remain read-only. Source3 records the selected
implementation, tests, parser and benchmark inputs. Source4 adds only the new
shared fixture's coverage-index registration; compiler bytes are unchanged.
Source5 corrects one test oracle without changing production code or compiler
bytes. The old imported-spawn negative expected work<i64>(7_i32) to fail, despite
the permitted numeric widening in §6.1.1. The original source and failing full
batch remain retained. The updated pair checks a successful widened call and an
incompatible u64 argument failing in the caller. The affected full batch is
rerun; the preceding successful batch contains no changed test source.
Source6 adds the missing handwritten grammar and package metadata to the input
closure. C headers and scanner were already captured and remain bound. This
inventory extension changes no live source or selected compiler bytes.
Source7 updates only the parity harness. Its old array-slot input expected a
negative write to be silently ignored, predating the preceding checkpoint's
bounds correction. The exact original source constant remains and now has an
explicit JVM rejection check. Successful operations are compared separately
against native Go. The original failed parity run and disassembly are retained.
That monolithic parity root took 148.52 seconds under normal host activity;
all 108 source cases are therefore partitioned into groups of eight in fresh
test processes. No source case is dropped to meet the one-minute test budget.
Source8 corrects the same obsolete widening expectations in dynamic generic
exports and retained generic member spawns. Positive checks cover both stored
i32 values and explicit i32 literals; negative checks retain incompatible u64
inputs and verify that failed caller preparation never executes the worker.
Only those two test functions change. Their surrounding source bytes match the
preceding snapshot, permitting reuse of passing unaffected roots from the old
batch while checking both corrected functions in a fresh focused process.
The failing original batch remains in the evidence and is not a package pass.

A separate retained control passes a Problem implementing Error to
identity<!void>. The JVM and both checked Go modes reject generic type matching;
this is an implementation limitation, not evidence for a new union policy.
Error admission to explicitly fixed !void parameters still needs correction.
The general void-union coercion, inferred propagation and nil/void Error
questions remain open.

Explicit generic nullable tails and fixed-parameter conversions now preserve
caller/declaration scopes, partials, dynamic definitions, interface slots and
caller-prepared spawns. Compact comparisons and generic angle calls share the
frontend correctly; regenerated AST node types are unchanged. Void/Error,
assignment and Future contracts remain unchanged. General tasks use virtual threads.

Compiler2/source8 has 5883 frozen inputs. Complete JVM checks cover
1462 roots/3615 leaf passes, 2 skips and 3866 pass events;
max selected test duration 53.48s. All preceding JVM IDs/statuses remain.
Passing unaffected roots are combined with fresh checks of corrected functions;
source-byte proofs and original failed scopes remain explicit.
Complete frontends pass 891 checks/1 skip. All shared exec fixtures and
parity harnesses pass strict checks in both Go modes. Grammar corpus and fresh
parser regeneration, scoped vet and a byte-identical cold compiler pass.
The wrapper retains three existing fingerprint/admission failures.

Compatibility is 505/524: every preceding source/oracle/status is preserved,
with two executions of each passing fixture. Nine compile failures and ten
default diagnostic cases remain separate; all ten exact strict diagnostics pass.
Four obsolete unit-test expectations are corrected with explicit paired controls:
permitted generic widening across named/member/spawn calls and rejected negative
slots. Original inputs and failed runs remain. The 108 native-Go parity cases
use batches below one minute.

All 31 refreshed representative warmed rows qualify at <=1.02x native Go.
Means range 0.000444–0.791366x; the new explicit-generic omitted-tail row is
0.140698x. Five cohorts per row, raw checksums and clean JIT windows are
verified. This finite selection does not establish broader concurrent/IO,
long-lived application or universal performance parity. Full normative v12
acceptance, opaque polymorphic schemes, captured generic callables, foreign
executable/constructor graphs, explicit !void generic Error admission and Go
omission/error-boundary alignment remain open.

No OOM observed with 3 GiB/zero-swap scopes and an 8 GiB host reserve;
peak observed task memory is 1.326 GiB. Verified owned cleanup reclaims
5.443 GiB logical/5.478 GiB allocated. Frozen predecessors,
archived workspaces and canonical stdlib remain untouched. Resume in a fresh
workspace; the selected evidence is sealed after final verification.
Handoff: `v12/design/graalvm-explicit-generic-arguments-and-comparisons.md`. Validation: `v12/docs/graal-explicit-generic-arguments-comparisons-2026-11-06.json`.
Performance: `v12/docs/perf-baselines/2026-11-06-graal-explicit-generic-arguments-comparisons.md`.

Independent checks verify 310 raw cohort streams and
19,415,500 checksummed warmup/sample values. The first parser
reproduction attempt lacked the CLI in its scoped PATH; the retained retry uses
the repository CLI and exactly reproduces all three generated assets.

## Remaining work

Admit known Error alternatives into fixed generic !void parameters without
choosing broader non-Error coercions. Align Go runtime/checker nullable-tail
omission and native slot-error boundaries. Audit opaque polymorphic schemes, lexical generic callable captures, foreign
executable/constructor graphs, contextual inference and remaining callable
surfaces. Complete section-by-section normative acceptance and broaden concurrent,
IO and long-running application comparisons. A finite passing performance set
does not establish universal native-Go parity or full v12 implementation.
