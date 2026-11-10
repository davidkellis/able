# JVM filesystem, child processes and terminals

This checkpoint extends the partial v12 backend with canonical Java filesystem,
temporary-file, process and terminal adapters. It does not establish full v12
coverage or warmed execution within 1.02x native Go on every workload. The
preceding OS checkpoint and its measurements remain immutable evidence.

## Language and compiler boundaries

The canonical sources live in the external `able-stdlib`. `fs.able` is split
into ordinary Able declarations, `fs_host.able` containing the preserved Go and
TypeScript bodies, and `fs_java.able` containing Java core externs and Able
adapters. The archived in-tree library is unchanged. Package aggregation follows
the existing loader; these files are one package rather than a new import path.

Java exchanges primitives, core arrays, opaque handles and Error outcomes.
Ordinary Able code constructs `FsMetadata`, `DirEntry`, `TempFile`, `ProcessStatus`,
`ProcessSignal`, `TermSize` and `IOError` values. Fixed-shape host arrays use
`read_slot` after successful host calls. This avoids implicitly discarding
`Index.get` failures in checked source. The error decoder has an ordinary Able
wrapper so non-Java runtimes can import the shared adapter declarations.

No named stdlib container acquires a compiler lowering rule. General fixes
needed by these sources are:

- Equality through outcome/union alternatives uses ordinary generated match
  helpers and existing visible leaf implementations. Whole-value protocol
  implementations retain priority. Each original operand is evaluated once.
  Normal function prescanning plans all helper temporaries and stack maps.
- Package exports retain both a free function and a same-named inherent method.
  Imported namespace type qualifiers resolve to their declaration before value
  inference; lexical objects retain ordinary field and method access.
- Canonical kernel instance methods retain their importable function names.
  Function adapters delegate to the existing kernel carrier operations. This
  does not complete callable-pool precedence for all intrinsic kernel members.
- Spawned blocks and ordinary lambdas inherit package aliases, generic
  substitutions and method/interface context for inference and emission.
- Core arrays nested inside result/optional wrappers register their carrier
  classes, including nested arrays returned by host externs.

An initial inline equality implementation produced a JVM verifier failure
because its new temporaries were not planned. It was discarded in favor of
normal generated functions. Failed logs are retained; no global frame-padding
workaround is part of the implementation.

## Files and temporary capabilities

`FileSystem`, `FileText` and `FileHandle` use logical Able paths and core host
values. They implement metadata, unsigned bytes, strict UTF-8 decoding, normalized
line reads, lazy prefixes, directory listing, creation, removal, rename, copy,
touch and temporary capabilities. Directory entries sort by Unicode scalar
order, which matches UTF-8 byte order for valid filenames, and inspect symlinks
without following them. Recursive removal leaves symlink targets alone.

On Linux, one native open preserves all access/create/truncate/append flag
combinations, including read-only create/truncate and atomic `O_APPEND` across
handles. The adopted JVM file channel owns and closes that descriptor. POSIX
permissions retain the Go mode encoding and umask. Temporary capabilities use
atomic creation, restrictive permissions and the final `*` in a pattern.

Tests exercise all 32 flag combinations on existing and missing files, access
capabilities, append contents, metadata, Unicode ordering, symlink removal,
file-over-directory rename, missing/empty/dot removal and prefix validation.
The shared filesystem fixture checks logical cwd restoration and `/dev/null`
terminal detection. Unsupported platforms retain the Java filesystem fallback;
its two-step read-only create/truncate and append fallback do not have the
Linux atomicity guarantees.

## Exact processes and cooperative pipes

The public Java process API cannot distinguish normal exit 143 from SIGTERM
using its exit value alone: OpenJDK encodes a terminating signal as 128 plus its
number. See the [OpenJDK process wait implementation](https://raw.githubusercontent.com/openjdk/jdk21u/master/src/java.base/unix/native/libjava/ProcessHandleImpl_unix.c).
The new small Linux POSIX kernel uses `posix_spawn`, `waitid` and owned PID/pidfd
capabilities to preserve the actual status instead of inferring a signal.

Java snapshots the effective environment, applies child-specific replacements,
resolves executable search using the parent PATH, and passes UTF-8 argv/env/cwd
bytes. Empty child environments differ from inheritance; duplicate names use
their final value. A changed child cwd updates inherited PWD, matching Go exec.
Only advertised stdio descriptors are inherited. Failure cleanup closes owned
resources without closing supplied handles. Supplied regular files retain their
current offsets and append flags. Reopening nonblocking pipe/terminal
descriptions gives the child blocking IO without changing the parent's flags.

Pipe descriptors are adopted by JVM NIO source/sink channels. Their ordinary
virtual-thread polling suspends readers/writers without trapping the sole
scheduler worker inside a blocking JNI read. A platform-thread reaper waits for
each live process; concurrent Able waits share a memoized status and get fresh
core result arrays. Signaling and reaping synchronize on ownership, preventing
a stale PID from targeting a later unrelated child. The Go helper now also
serializes concurrent `Cmd.Wait` calls.

Tests distinguish exit 143 from SIGTERM, preserve memoization after a caller
mutates its returned core array, reject signals after completion, exercise
single-worker pipe read/write fairness, close standard input before spawning,
and check Unicode environments, child cwd/PWD, supplied file identity,
ownership and shared offsets. The shared fixture runs concurrent waits in both
Go modes and on the JVM. Process creation/failure storms and very large numbers
of live processes still need further coverage and performance work.

Language stdin uses descriptor 0 without Java stream read-ahead, so a subsequent
child inheritance does not lose buffered input. It is a shared opaque capability.
Arbitrary Java `System.setIn` replacements do not redefine that descriptor.

## Terminals and native ABI

Terminal adapters use actual `isatty`, size ioctls and termios state restoration.
Raw-mode state is shared across loaded packages. Tests run on a real pseudo-
terminal, check dimensions, repeated enable/disable and exact restored termios.
`/dev/null` is not a terminal; the Go Linux/amd64 helper now tests termios instead
of treating every character device as a TTY. Other reference platforms retain
their earlier detection behavior.

The compiler embeds its own C kernel source, preprocesses transitive JNI/system
headers, and builds a shared library with a local C compiler. Its bytes bind the
runtime class ABI and cache key. JARs carry the library as a resource; loading
checks its digest. Runtime-loaded packages share the compiler-owned kernel and
host capability classes. Executable JARs declare `Enable-Native-Access:
ALL-UNNAMED`; classpath launchers need the equivalent VM option when using native
operations. See [Oracle's native-access migration guidance](https://docs.oracle.com/en/java/javase/25/migrate/migrating-jdk-8-later-jdk-releases.html).

The accepted native library is Linux/glibc and architecture specific. It uses
modern glibc spawn actions, `/proc/self/fd` reopening and private JVM descriptor/
channel adoption APIs, tested on the installed GraalVM 25. It is not a portable
Java-only executable. The FileChannel adoption includes an older-signature
fallback, but that is not evidence of a tested JDK 21 runtime. Nonblocking
socket stdio is unsupported. Foreign Java host code still needs to opt into
Able's logical path/environment state. A C compiler/JNI headers are currently
required even when building a program that never uses these native capabilities.

Native provenance retains the exact preprocessed input, compiler/linker inputs,
embedded library and a byte-identical rebuild. The first reproduction used the
wrong input basename, changing the ELF FILE symbol; that binary remains recorded
as a failed attempt. Java helper-cache tests also cover launcher wrappers,
corruption, changed tool identity, concurrent publication and cache failure.

## Verification and remaining work

The accepted compiler is `/var/tmp/ablegraal-v12-fs-native-closed`, SHA-256
`fffee4a35df4b69e33cdede0cf2b200f948330930ecd49c236be034895631035`.
The checked Go CLI is `/var/tmp/able-graal-fs-go-ref`, SHA-256
`7038682dc3a0b09c37360f8e3c6715cbde269e28d9ad9dc1af2c3c24bb0ff8c6`.
Frozen preceding compilers, canonical inputs and failed commands are preserved.

JVM short passes in 225.341s; the additional process ownership/closed-stdin
tests pass in 3.892s. Vet passes. Full strict treewalker/bytecode packages pass
in 119.170s / 117.811s. Final changed-fixture harnesses and checked CLI modes
exercise the selected canonical source. An early checked run exposed failable
index reads in adapter constructors; those now use the fixed-shape core reads.
The root wrapper accepts 394 seeded fixtures / 395 directories and still stops
at its historical `test_current_ledger_matches_checked_selection` failure.

Compiler-only and ported-source matrices remain separate. The quiet performance
window retains all 51 preceding workloads and adds a file-metadata pilot using
the same ordinary stat operations and a 17-byte input file in native Go. A
closed-form oracle checks every warmup/sample; launch, dynamic installation,
source compilation and recorded warmup are excluded. Smoke runs are diagnostic.
Final counts, native ratios and the immutable snapshot are recorded below.

Complete remaining host/async capability interchange, platform coverage,
constructor alias/static/existential/coherence and reference Self-application
cases, general dynamic/erased values, output mismatches, expected diagnostics,
multi-module setup and the 227-heading normative review. The indexed-write
result question remains pending. No normative spec, parser or AST change was
made in this checkpoint. Full v12 and the universal 1.02 limit remain unmet.

## Final matrix, timing and immutable checkpoint

The final ported-source matrix passes 348/394, preserving all 392 preceding
fixture inputs and all 340 preceding passes. Compiler-only conformance on the
frozen OS library is 340/394. Both reports retain seven output mismatches, ten
unverified diagnostic cases and eleven unverified setups. The ported report has
18 compile failures; the compiler-only report has 26. Neither has a compiler
panic. These corpus results do not complete the normative spec review.

The independent quiet window passes 31/52 workload means with 21 performance
misses and no failed benchmarks. All 112,000 excluded warmup / 101,000 timed
checksums match. All 51 preceding source/control/harness inputs, JVM flags and
sampling budgets remain identical. The preceding subset scores 31/51 versus
29/51 previously; qualified composites and raw channels change from miss to
pass. A changed result across windows does not establish a causal speedup.

The new filesystem metadata row averages 1.139728x Go (6.724ms versus 5.899ms
per 10,000 operations). Its five cohort ratios are 1.115118, 1.156112, 1.152609,
1.129394 and 1.146596; all exceed the limit. The initial smoke ratio was 2.27x
with one warmup; it is not the accepted steady-state result. Profile the warmed
metadata path and its general host/nominal allocation costs before selecting an
optimization. No benchmark-specific lowering is authorized by that miss.

Environment lookup averages 0.905022x Go; constructor interfaces 0.839248x;
raw channels 1.004192x, with one raw-channel cohort above 1.02. Await protocol
and float-literal context remain misses. All misses are retained unchanged in
the primary report.

Source/dependency snapshots, canonical source delta, failed attempts, checks,
all benchmark artifacts and matching frozen compiler/reference rebuilds are in
`../docs/perf-baselines/2026-10-28-graal-filesystem-process-source-manifest.json`.
The native library SHA-256 is
`492ee660368efa02f59dec6965afd50d5176e03c062f504ac2ae53e64341380a`; its exact
preprocessed-input rebuild matches. Reproduction must preserve the input
basename `kernel.i`, which appears in the ELF symbol table. The prior source
checkpoint remains linked and its compiler artifacts remain unchanged.

Full v12 and universal warmed 1.02x native Go remain unmet.
