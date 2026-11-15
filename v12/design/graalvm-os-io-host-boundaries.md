# JVM OS and core stream boundaries

The v12 JVM backend remains partial. This tranche implements arguments and
exit (§15), plus canonical Java OS and core stream adapters through the strict
host ABI (§16). It does not establish full v12 coverage or universal warmed
execution within 1.02x native Go.

## Process state and host selection

`__able_os_args` returns a fresh Able array. Entry arguments are installed before
module initialization, cloned on installation and retrieval, and shared with
runtime-loaded code. `__able_os_exit` requires i32, stops with the requested
nonnegative status and preserves the existing ambient error path for negatives.
Source functions, local bindings and kernel import aliases retain their ordinary
lookup rules.

Compiler-owned `ProcessState` and `ProcessIO` helpers share identity across JVM
loaders. Their class bytes, including the weak identity key implementation, are
part of the runtime ABI and immutable helper-cache completeness checks. Process
state contains an environment overlay and a logical Able working directory.
Runtime compiler subprocesses receive both. Tests check the real child process
environment and directory through an independent executable wrapper, as well as
arguments observed by compiled dynamic functions and eval.

The Java directory is logical: arbitrary Java host bodies using `Paths.of` or
`System.getenv` directly do not observe these Able changes. Filesystem and
process ports must use `ProcessState.resolve` / `configure`. These ports remain
open; no claim of complete process-wide OS behavior is made.

Spec 16.1.2 already requires target bodies to override a pure Able fallback.
The Go typechecker now coalesces those declarations as one callable, retains the
Able definition for semantic metadata, rejects duplicate targets and conflicting
result signatures, and preserves ordinary overloads. Both Go interpreters select
the Go body independently of declaration order. Regression tests cover selection
and diagnostics. Canonical OS calls in both checked CLI modes exercise actual
native invocation.

## Explicit library adapters

Canonical changes are in the external `able-stdlib/src/os.able` and `io.able`.
The in-tree archived library remains untouched. Java externs return core values,
arrays, opaque handles and ordinary Error outcomes. Pure Able adapters construct
`IOError` and its kind variants explicitly. No Java struct-name mapper or
container-specific compiler lowering was added. Existing Go/TypeScript target
bodies remain in place. Go EINVAL errors now map to InvalidInput.

OS adapters cover environment lookup/update, home/temp directory lookup and
current-directory access/change. Stream adapters cover InputStream,
OutputStream and seekable channels, copying unsigned bytes at the host boundary,
EOF, empty operations, flush and close. Closed handles use weak identity keys;
host equality methods cannot merge unrelated handles, and blocking IO does not
hold the registry monitor. Empty reads/writes on valid closed handles retain the
Go reference's no-op behavior. Flush implementation details vary by host stream;
filesystem/process/terminal integration and the full IO surface remain open.

Canonical buffered line reads test split UTF-8 bytes, CRLF, LF, final unterminated
lines and EOF. Further tests check raw unsigned bytes, explicit nominal IOError
records, rescue payload identity, zero-length operations and repeated close.
The shared 15_05 fixture checks argument snapshots, Unicode environment data,
InvalidInput/NotFound error kinds, empty versus nil paths and directory
restoration. Both checked Go modes and repeated JVM executions must match it.

Three shared lowering fixes were needed: explicit unions admit leaves of nested
Option/Result members; a single declared non-generic argument signature can
constrain an otherwise unresolved local factory; and nil comparison traverses
nested outcomes rather than inspecting only the outer carrier. Ambiguous or
conflicting argument contexts do not select a type. Array invariance remains
checked. Equality of an outcome with a non-nil ordinary leaf is still incomplete;
the shared fixture explicitly matches its optional path before comparing text.

## Verification and source separation

The preceding constructor checkpoint is immutable, with compiler SHA-256
`5203c6dfb723db425788d8d392369cb90ab8afb75742c3361973b5e35080d8a3`.
All its 391 fixture inputs and 337 passes must remain preserved. The final OS
compiler is `/var/tmp/ablegraal-v12-os-io-closed`, SHA-256
`d348f94ae8e48a77b478088b1ae4d5700162dd17d61b58e4c4f13657b15846c8`.
The checked Go reference is `/var/tmp/able-graal-os-go-ref`, SHA-256
`7038682dc3a0b09c37360f8e3c6715cbde269e28d9ad9dc1af2c3c24bb0ff8c6`.

Compiler-only conformance uses the preceding frozen canonical input. The ported
run uses a separate canonical input root with only os.able/io.able changed.
This prevents library source changes from being reported as compiler-only gains.
The final exact compiler preserves all 391 preceding fixture inputs and all 337
passes. Compiler-only conformance is 337/392 (27 compile errors); the Java source
port reaches 340/392 (24 compile errors). Both retain seven output mismatches,
ten diagnostic checks and eleven setup checks. Neither report contains a
compiler panic. The final JVM short suite passes in 236.429s; vet passes. Full
strict Go packages pass in 110.516s / 111.923s with explicit treewalker/bytecode
flags. Final focused fixture harnesses and both checked CLI modes also pass.

Accepted Go builds/tests use the repository `.gocache`. Initial full package
runs with ABLE_STDLIB_ROOT set caused canonical fast-path identity and root
collision tests to fail; they were rerun with normal roots and explicit
`-exec-mode` flags. The earlier ABLE_EXEC_MODE environment variable did not select
the test mode. All failed commands remain diagnostic evidence. The root wrapper
still reaches its historical performance-ledger failure after 392 seeded
fixtures / 393 directories.

An initial IO test selected an older installed library whose iterator helpers
were incompatible with this backend. Current canonical bytes and buffered text
IO pass when the test explicitly selects the external canonical source. The
failed source and installed-library diagnostics remain available; this was not
an established compiler failure on the current canonical source. A misplaced
standalone probe under /var/tmp also triggered unrelated directory traversal;
the accepted probe has its own package directory.

## Performance and required follow-up

The new environment pilot dynamically compiles calls to canonical os.env and
alternates present/absent keys. Native Go uses os.LookupEnv directly, permits
normal inlining and runs the same branch/checksum algorithm. An independent sum
oracle validates every warmup and sample. Compilation, installation, launch and
recorded warmup are excluded from steady-state times. The acceptance window
retains all preceding 50 workloads and misses, with a separate ported input root
only for the new OS row. A short smoke is diagnostic evidence only.

Complete filesystem, temporary-file, process and terminal ports, remaining
constructor alias/static/existential/coherence cases, reference Self-application
checking, general dynamic/erased values, IO/async handle interchange and all
remaining output/diagnostic/setup checks. Review all 227 numbered spec headings.
The indexed-write result decision remains pending. No normative spec, parser or
AST contract changed in this tranche. Full v12 and universal 1.02 remain open.

## Final primary timing and checkpoint

The final independent quiet window passes 29/51 workload means, with 22 misses
and no failed benchmarks. Every 110,000 excluded warmup / 100,000 timed checksum
matches. The new environment row averages 0.781989x native Go; its five cohort
ratios are 1.081565, 0.676257, 0.534058, 1.060557 and 0.860490. Its mean is below
the limit, but two cohorts exceed it. Constructor calls average 0.879962x Go;
raw channels average 1.021567x and remain a miss.

The preceding 50-workload subset scores 28/50 in this window, versus 31/50 in
the constructor checkpoint. Qualified composites, await and raw channels changed
from pass to miss. The primary window and all misses remain unchanged. Separate
same-window previous/current/native comparisons investigate those three changes;
they do not replace primary results or establish an overall speed improvement.
All 21,000 supplemental warmup / 78,000 sample checksums match. The await
adapter retains its recorded 1,000 warmup / 5,000 samples per cohort; the other
two comparisons use 200 / 100. Current/previous
ratios to native Go are 0.906385/0.975583 for qualified composites,
0.950930/0.962814 for await and 1.018993/1.017130 for raw channels. Both compilers
are below 1.02 on these supplemental means; primary results remain 29/51.

The complete source/dependency closure, canonical input delta, failed commands,
checks and benchmark artifacts are recorded in
`../docs/perf-baselines/2026-10-28-graal-os-io-source-manifest.json`. It links the
immutable constructor checkpoint and records the exact compiler/reference
frozen rebuilds that match. Other development binaries remain diagnostic.
Full v12 and universal 1.02x native Go are not established.

The first capture stopped before writing its manifest because the supplemental
audit summary was not yet complete. Its compiler/reference rebuilds matched;
its partial source snapshot and failure log are retained. The accepted capture
uses a fresh source directory after independently auditing the supplemental
records, including the await adapter's larger sampling budget.

## Buffered line scanning (2026-11-14)

On the JVM, `FileText.Reader` scans LF/CR spans inside buffered chunks and
decodes each line once; `fs.read_lines`/`read_lines_prefix` return arrays
directly and `BufferedReader.read_line` uses the scanner (other targets keep
the Able buffering path). Behaviour is unchanged, including two existing
differences from the Go runtime that still need a decision: an eager fs read
of malformed UTF-8 raises `IOError` on the JVM but substitutes U+FFFD on Go,
and missing-file messages differ in wording (both are `NotFound`).
