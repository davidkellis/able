# Compiler source checking and typed-pattern results

The retained-definition checkpoint is sealed at
`/var/tmp/able-graal-open-methods-uvh1vwti`, compiler SHA256
`64006e896f7e9f095a44ef561a663f47e8b5ba6dd3690ead656d1702dad94ade`.
Its 27 qualified rows and full regression counts belong to that compiler.
The checking-mode revision has its own full validation and fresh timing below.

An initial audit treated compilation of `value: i32 := 1_u64` as a confirmed
backend bug. Executing the assignment shows that it returns an Error instead
of narrowing or storing the incompatible integer. The same holds for a value
read from a variable, and an existing i32 binding retains its old value after
a failed typed assertion. Both Go runtimes agree when their CLI is invoked
with `--skip-typecheck`. The checked Go CLI rejects these cases first.
`ABLE_TYPECHECK_FIXTURES=off` does not disable the ordinary Go run command's
preflight; an initial probe using that environment variable is retained as
an ineffective configuration attempt.

Section 5.2 explicitly permits refutable typed declarations and makes their
static diagnostics advisory. Section 6.1.1 says an incompatible explicit
numeric suffix must fail compilation. The narrower typed-pattern rule may
be read as an exception to ordinary numeric contexts, or the literal rule
may require a special checked rejection. A maintainer question is pending.
Do not turn returned pattern failures into successful numeric narrowing.
No broader propagation, union-with-void or dynamic-source rule is selected.

The compiler now offers `-typecheck=off|warn|strict`. The default remains
`off`, preserving the existing typed-pattern behavior while the wording is
reconciled. `warn` reports shared checker diagnostics before ordinary lowering;
`strict` rejects diagnostics before emitting a JAR. Existing lowering checks
still apply in every mode. This option does not make an otherwise unsupported
program compilable.

The checker loads a separate AST using the entry's ordinary module search
context. It uses the shared `typechecker.ProgramChecker` and preserves source
locations and diagnostic payloads. Checker inference cannot mutate the AST
that the backend subsequently lowers. Explicit checking is rejected for
runtime-defined source, package loading and generic specialization: section
6.10 requires that source to remain dynamically typed.

Focused tests cover all checking modes, rejection without a JAR, permitted
widening and assignment results, diagnostic locations, imported function
contracts and invalid runtime/mode combinations. The full validation below
preserves the earlier runtime gates. No Go runtime or shared fixture changed.

Evidence workspace: `/var/tmp/able-graal-declaration-contracts-p3nravmk`.
Baseline probes 1 use checked Go CLIs; probes 2 retain the ineffective fixture
environment override; probes 3 explicitly skip checking and demonstrate the
returned typed-pattern Error in both Go modes. The JVM rejects incompatible
ordinary arguments, returns and struct field initializers; unchecked Go still
accepts the tested fitting integers at those ordinary boundaries, a separate
pre-existing reference-runtime difference.

## Selected verification

Full JVM: 1412 roots/3553 terminal passes, 2 skips. Each strict Go mode: 1695 roots/3380 terminal passes, 3 skips. Frontends: 835 passes/1 skip.
All earlier IDs and statuses remain, and every individual case is below one
minute. Both scoped vet checks and a byte-identical cold compiler pass.
The default off-mode corpus remains 502/521: nine compile and ten diagnostic
cases remain separate. Every earlier source/oracle/status is preserved, with
two executions of each passing fixture. In explicit strict mode, all ten
existing negative diagnostic fixtures match their exact locations/messages
without emitting an artifact. This does not establish full normative acceptance.

All 27 fresh default-mode warmed rows qualify at <=1.02x native Go, with five
cohorts, complete checksums and clean JIT windows. Each implementation/cohort
has 1000 samples, except bound Array with 10000 for the same 100000 input.
The imported open worker retains its explicit two-second excluded settling
interval, independently checked in raw timestamps. Compilation, installation,
first execution and warmup costs remain separately recorded. Earlier compiler
timings do not transfer; broader applications remain unqualified.
The open callable-spawn row uses a private output phase-name helper whose two
branches each receive 1024 pre-warm calls. Its earlier inline-label harness
deoptimized during measurement; that complete attempt remains unqualified.
Canonical harness source and timed guest calls remain unchanged.

Limits remain 3 GiB/zero swap with an 8 GiB host reserve; no OOM was observed.
Verified cleanup reclaimed 6.561 GiB logical data and
6.645 GiB allocated file data. Fifteen prior sealed workspaces
remain unchanged. Three existing wrapper fingerprint failures and native Go
AOT evidence remain separate. Full v12 and universal warmed parity remain open.

[Evidence](../docs/graal-source-checking-modes-2026-11-06.json) and [measurements](../docs/perf-baselines/2026-11-06-graal-source-checking-modes.md).
Compiler SHA256: `ac75b98394773430010ec3aab8f11637f3513253e286512a6abf669f5325120e`.
