# Fixed generic completion arguments

The preceding checkpoint retained a valid failing program: a mutable `Problem`
implements `Error`, but `identity<!void>(problem)` fails generic matching in
the JVM and both checked Go modes. The result should retain that Error value.
This is membership in `void | Error`; it does not require discarding a different
value to void or changing the language's propagation model.

The original control and its failures remain in
`/var/tmp/able-graal-error-arguments-2odcjugu/baseline-control1.json`.
The preceding workspace remains sealed and read-only.

## Implementation

Explicit type arguments and already bound receivers establish an argument's
destination before ordinary inference. Both JVM generic inference passes and
the Go checker now recognize a value that fits that established destination.
Inferred arguments continue to unify invariantly; an earlier argument or an
expected result cannot silently establish an implicit widening policy.

For unions containing void, a separate membership proof admits each possible
source alternative to an actual destination member. The proof distributes
source sums universally and destination sums existentially, expands aliases,
preserves existing Error/interface evidence, and stops cycles. Identity admits
actual void. A void member cannot discard integers, booleans, strings, or nil.
This preserves the open general coercion questions.

The JVM uses its existing conversion and nominal/interface machinery after
matching. Error identity and mutable diagnostic payloads survive; there is no
container, Error-name, application, or benchmark-specific lowering path.
The Go checker uses ordinary expected-context conversions for other established
non-void parameters, including explicitly requested primitive widening.

The new source-union test also exposed a declaration-order bug. Runtime layouts
were registered after union variants and struct fields were resolved. Follow-up
isolated controls reproduced this for `FutureStatus` and `ParseError` as well as
`FutureError`. Both checked Go modes accept those declarations.

Declaration setup now registers source struct/union identities and templates,
adds the existing runtime defaults, then resolves union members and fields.
Single-file and package compilation share that phase. Separate late setup is
removed, source diagnostic order is preserved, and source structs, unions and
aliases retain their identities when shadowing runtime names. Focused checks
also verify that a source alias does not change a real Future's canonical status.

No spec or canonical stdlib change is needed: these are implementation fixes
under the existing transparent-union and generic argument contracts.
The AST and archived workspaces are unchanged.

## Validation

Focused checks cover direct, aliased, named-union and explicit-union completion
arguments, actual void, Error interface views, source Error unions, forwarding
through generic functions, retained generic callables, mutable payload identity,
nonmember rejection and inferred/partially explicit invariance. Built-in Error
fields and user shadowing have separate JVM controls.

The shared fixture is `exec/07_05_generic_completion_arguments`; it passes
strict checks in both Go modes. The original retained source is also checked
with the current JVM in off/strict modes and newly built Go reference modes.
The complete Go unit/fixture runs retain identical inputs after the additional
JVM declaration change. JVM and performance checks are refreshed for that change.
Smaller serial batches preserve every original test root and corpus fixture.

A runtime-defined package successfully uses both status and parse-error fields
in the JVM. The Able Go interpreters reach separate pre-existing constructor
lookup failures in the same control: the tree-walker reports `ParseError`, and
bytecode reports `Span`. Older reference binaries reproduce the respective
diagnostics. Constructor/import visibility remains a separate comparison gap;
this change chooses no broader prelude rule. The first standalone JVM control
omitted the documented `ABLEGRAAL` setting; its failure and corrected retry remain.
Complete validation and resource results are recorded after the bounded run.

Receiver coverage also stores an Error in `Array<!void>`, checks that `set`
returns void and postfix `!` continues, then mutates and reads back the original
payload. All three runtimes agree. The initial probe incorrectly treated the
`or` binder as a nil binding; §11.2.3 binds it only for Errors. Its source and
rejection remain, and the corrected probe uses an outer fallback binding.
The shared fixture preserves its original nine output lines and adds three.
Source5 adds only this regression and fixture expansion; a rebuild verifies
that compiler2's bytes and all benchmark inputs remain unchanged.

## Performance and scope

`v12/graal/bench_generic_completion.py` compares a loop passing a mutable Error
through a fixed generic completion parameter and matching its nominal payload
with native Go's generic Error interface call and nominal type assertion.
Both compute a wrapping triangular sum; an independent formula checks every
warmup and timed value. Existing compiler/JIT boundaries remain visible to the
optimizer, with no special lowering for this benchmark.

Every performance baseline is authored directly in Go and built with native
`go build`. The Able-to-Go compiler is used only for semantic parity checks.
An input audit verifies all 32 selected timing rows and their 18 standalone Go
reference files: all imports are from Go's standard library. Two foreign Go
sources already bound by individual reports are added explicitly to source4's
input inventory; no execution input or compiler byte changes in that extension.

The initial compiler1 100,000-iteration window is retained as unqualified: its mean ratio
was 0.853517, but one cohort was 1.385989 and the paired upper interval exceeded
1.02. The larger window uses 1,000,000 iterations and 10,000 timed samples per
cohort, with five cohorts and 20,000 excluded JVM warmups. All cohorts and normal
host activity remain in the report. That compiler1 calibration qualifies at
0.724986x after JIT review. The expanded declaration fix receives fresh
compiler2 qualification for all 32 selected rows; calibration scores do not
transfer. Detailed refreshed results are published after verification.

Full normative v12 acceptance, opaque polymorphic schemes, captured generic
callables, additional foreign executable/constructor graphs, Go omission/error
boundary alignment, and broader concurrent/IO applications remain open. A finite
passing benchmark selection does not establish universal native-Go parity.
General coercion into unions containing void, inferred/top-level propagation,
and nil/void implementations of Error remain separate design questions.

All heavy jobs use the shared bounded runner: 3 GiB hard limit, 2 GiB soft
limit, no task swap, and an 8 GiB host reserve. Owned caches and duplicate raw
artifacts are cleaned only after their evidence is retained and verified.

## Completed validation checkpoint

Fixed generic completion arguments now admit actual Error/void alternatives
without discarding unrelated values. Error identity, explicit conversions and
inferred invariance are preserved in the JVM and Go checker. Source-first type
declaration setup makes canonical runtime types available to fields/unions;
source shadows and real Future status identities retain their meaning.

Compiler2/source5 has 5897 frozen inputs. Fresh JVM checks cover
1469 roots/3641 leaf passes, 2 existing skips,
max 52.28s. Frontends pass 908 checks/1 skip.
Both complete Go unit runs and all 525 shared exec/parity fixtures pass in
both modes; the JVM-only phase change retains byte-identical Go inputs.
Scoped vet and a byte-identical empty-cache rebuild pass. The wrapper retains
three existing fingerprint/admission failures.

Compatibility is 506/525, with prior source/oracle bytes preserved;
9 compile failures and 10 default diagnostic cases remain separate.
All ten exact strict diagnostics pass. A dynamic runtime-type control passes
in the JVM; older and current Able Go interpreters retain constructor lookup
differences (ParseError in tree-walker, Span in bytecode). No broader import/
prelude rule is chosen.

All 32 refreshed selected warmed rows qualify at <=1.02x equivalent native Go.
The baseline is direct Go source compiled by native go build, independently
verified across 18 reference files; Able-to-Go output is only a semantic oracle.
Means range 0.000517–0.808254x; the new completion row is 0.607699x.
All cohorts, checksums and JIT windows are retained. Full normative v12,
opaque generic schemes/captures, foreign graphs, Go boundary alignment and
broader concurrent/IO applications remain open. General void-union coercion,
inferred/top-level propagation and nil/void Error questions are unchanged.
General tasks continue to use virtual threads.

No OOM observed with 3 GiB/zero-swap scopes and an 8 GiB reserve; peak through
main validation/audit/cleanup is 1.371 GiB. Verified owned cleanup reclaims
8.101 GiB logical/8.204 GiB allocated.
Frozen predecessors, archived workspaces and canonical stdlib remain untouched.
Resume in a fresh workspace after final sealing.
Handoff: `v12/design/graalvm-generic-completion-arguments.md`.
Validation: `v12/docs/graal-generic-completion-arguments-2026-11-06.json`.
Performance: `v12/docs/perf-baselines/2026-11-06-graal-generic-completion-arguments.md`.
