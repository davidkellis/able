# Control transfers while preparing call operands

Date: 2026-11-04
Status: scoped implementation and selected validation complete; full v12/target open

## Language contract

A block used as a call argument can return from its enclosing function, break
from an enclosing loop or breakpoint, continue a loop, or raise an exception.
Such a path produces no argument value. Earlier operand effects remain visible;
later operands and the target body do not execute. Ordinary values, including
nil, false, void and returned Errors, remain values rather than control transfers.

Sections 7.2.3, 8, 11.1 and 11.3 govern these paths. Section 12.2.2 evaluates a
spawned call's arguments in the caller. An argument raise therefore reaches the
caller's rescue before a task exists. A raise from the submitted body still
belongs to its Future. Safe navigation skips arguments when its receiver is nil
(6.3.4). Placeholder-owned expressions execute when their callable is invoked
(7.6.3).

The preceding compiler rejected even a simple `work(do { raise error })` and
`spawn box.work(do { raise error })` with a control-transfer lowering diagnostic.
Explicitly typed helper functions that raised masked the missing block form.

## Lowering and inference

The emitter already represented a path without a normal result as internal
`kindNever`. `emitExpr` previously turned that result into a compiler error.
It now sends a private compiler notification through the unfinished operation.
Expression and statement boundaries consume the notification, preserving the
already-emitted transfer and stopping further operand/invocation emission.
This notification generates no runtime exception, wrapper value or interpreter
dispatch. Source raises retain their original exception and payload.

Internal no-value paths satisfy an expected carrier without producing one.
Coercion stops emission rather than manufacturing nil or void. They supply no
generic argument evidence: explicit arguments, concrete siblings or the declared
result context still determine type parameters. No-value paths are not user
union members and cannot alter transparent Option/Result propagation.

Termination analysis follows eager call operands and sequence exits, while
excluding deferred placeholder-owned calls and spawn blocks. Safe calls account
for their possible nil path. Literal truth facts avoid recursive return inference
while seeding types. Terminating conditions and guards exclude unreachable result
arms from joins. Known static call contracts still check later arguments even
when an earlier operand transfers control. Dynamic code retains its existing
runtime checks; this change does not choose broader failure-time rules.

Conditional emitters finish every reachable path. Logical operators retain the
selected left value when the right path terminates. Safe calls retain their nil
branch. If/elsif, match and rescue guards keep pattern-failure and earlier-arm
joins, with their original local and operand stack frames. Ensure cleanup still
runs for returns, breaks and exceptions.

A focused prefix reproduction found a separate assembler panic: a statement
match inside a later call argument reset its abstract stack to empty, losing the
earlier argument. Statement matches now restore their captured prefix at every
join. The reproduction checks both the normal pattern-failure path and a guard
that raises. It is included in the shared fixture.

The implementation changes shared expression/control-flow lowering. It adds no
nominal-type shortcut, runtime carrier, scheduler policy or AST structure. General
tasks retain JVM virtual threads; existing per-body pure task proofs are unchanged.

## Coverage and limits

Focused cases cover named, method, interface, Apply, first-class, partial and
spawned calls; returns, breaks and continues; cleanup and operand prefixes;
literal/variable short-circuiting; safe nil paths; if/elsif, match and rescue
guards; arrays, structs and bindings; explicit/sibling/contextual generic evidence;
and static diagnostics versus deferred dynamic checks. The internal compiler
notification must not escape as a user diagnostic.

`exec/12_31_call_operand_transfers` supplies a shared runtime oracle. It includes
caller-side spawn failure, cleanup, safe skipping, guarded joins, a retained
operand prefix and a dynamically compiled callable. Full fixture harness results
are reported separately from isolated JVM compiler tests.

Two provisional full JVM runs were stopped for review corrections. Their partial
passes do not qualify the final revision. Failed drafts are retained, including
an unsupported block-placeholder form, minified syntax mistakes, and a nil Future
payload incorrectly sent through an Error-bound or-handler. A separate static
consumer of a runtime-imported optional nominal value fails member planning even
with an ordinary argument on the preceding compiler; its source/diagnostic remain
in the evidence workspace. Passing dynamic consumer tests do not resolve that gap.

General operator/placeholder planning, uncontextualized generic inference and
other open value contexts still need work. This correction does not settle general
union-with-void coercion, inferred/top-level propagation, nil/void Error
implementations, qualified dynamic headers, or every spec ambiguity.

## Memory policy and evidence

The host rebooted after a global OOM during an earlier attempt. Its empty
`focus8.jsonl` is not a test result. Subsequent builds/tests run one at a time,
including all child compiler/JVM processes, in a verified systemd user scope:

- Hard memory limit: 3 GiB; pressure threshold: 2 GiB; swap disabled.
- Abort above 2.5 GiB task usage or below an 8 GiB host memory reserve.
- Go heap target 768 MiB, GOMAXPROCS=2 and build parallelism=1.
- Validation Java heap 384 MiB, metaspace 256 MiB and code cache 128 MiB;
  javac heap 256 MiB. Timing commands record any explicit overrides.

The kernel probe verifies `memory.max=3221225472`, `memory.high=2147483648`,
`memory.swap.max=0`. Resource reports retain command, limit, observed peak, exit
and cgroup event counters. The guard's lock serializes jobs. These controls are
validation tooling; normal launch defaults and scheduler behavior are unchanged.

The reusable runner is `../graal/run_bounded.py`. It checks the actual cgroup
limits inside the child before executing the requested command. Every workspace
for this checkout shares a lock independent of TMPDIR. Labels cannot overwrite
existing evidence; interruption or a deadline stops the job's entire scope.
For example, from `v12/interpreters/go`:

```sh
python3 -B ../../graal/run_bounded.py --workspace /var/tmp/able-checks \
  --label compiler-vet --timeout 180 -- go vet ./cmd/ablegraal
```

The monolithic Go interpreter attempt reached its nine-minute package deadline
under memory.high pressure, retaining about 2 GiB of anonymous memory. It had no
OOM event. Its active regex fixture passed in about one second in a fresh process.
Final validation therefore runs six groups of non-exec roots and all 16 existing
exec batches per interpreter mode, each in a fresh process. Coverage is compared
by test identity and status against the preceding full run; no terminal case is
discarded. The original timeout and the isolated result remain separate evidence.

Workspace: `/var/tmp/able-graal-operand-transfers-9ba88070`.
Validation: `../docs/graal-call-operand-transfers-2026-11-04.json`.
Measurements: `../docs/perf-baselines/2026-11-04-graal-call-operand-transfers.md`.
Source3 freezes compiler/tests/fixtures; source4 adds only the independent benchmark.
Raw failed/provisional runs remain separate from selected validation. Frozen
workspaces and archived stdlib remain untouched. Reanalysis uses fresh wrappers,
temp/cache directories and copies decompressed outside sealed workspaces.

The new benchmark measures a runtime-defined i64 loop calling a function whose
argument returns from that function. Native Go uses the equivalent direct return,
without artificial call or boxing overhead. The independent signed-i64 wrapping
series oracle checks every warmup/sample. Compilation, install, launch, warmup and
steady execution remain distinct. A qualified row does not establish full v12 or
the <=1.02x target for every workload.


## Selected validation

The complete JVM inventory passes 1327 roots / 3159 terminal cases, two skips.
Both strict Go modes pass 3262 terminal cases, three skips each; coverage retains
all 1687 roots, all 16 fixture batches and preceding test IDs/statuses. Frontend,
driver and dynamic-package checks pass 835, one skip. Scoped vet and the byte-
identical cold rebuild pass. Every selected terminal case is below one minute.
The corpus is 492/511, all preceding 510 entries unchanged. Nine compile failures,
ten diagnostic cases and the 227-section normative review remain open.

Fresh timing rows: call_operand_returns 0.080678x (qualified); open_callable_spawn 0.053811x (qualified). Exact cohort ratios, phase evidence and profiles
are in the dated measurement record. Earlier qualifications do not transfer.
The reusable guard passes actual-kernel-limit, nonzero-exit, descendant-deadline
and duplicate-evidence controls. Streaming reconstruction of the callable-spawn
report retains all ten raw processes after serialization pressure; it uses about
93 MiB and independently rechecks every checksum. The highest sampled guarded peak is 2.120 GiB,
with no observed cgroup OOM and no current-boot kernel OOM entry. The earlier
monolithic Go timeout and incorrect frontend command remain separate evidence.
All 5625 live/frozen inputs and prior seals match; 29 changed/new inputs.
