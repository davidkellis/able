# Warmed filesystem metadata

The preceding filesystem/process/terminal checkpoint is preserved. This tranche
changes only the compiler-owned host runtime; the canonical library, parser,
AST, language specification and all 394 fixture inputs remain unchanged. Full
v12 and universal warmed execution within 1.02x native Go remain incomplete.

## Profile and implementation

The previous primary window measured file metadata at 1.139728x native Go.
Diagnostic JFR sampling of the final four seconds of a longer run identified
JDK `UnixFileAttributes` and lexical `UnixPath` conversion as the sampled
allocation costs. Execution samples mostly ended in native stat, with some in
path normalization. No generated adapter allocation was sampled; this does not
prove that every adapter operation is eliminated.

`ProcessState.resolve` now retains one immutable lexical conversion. The key
contains the string and the captured logical directory identity. Publication of
key/result is atomic through one volatile record reference. The cache is
bounded, safe across callers, and invalidates on a directory change. It does
not normalize away `..`, resolve symlinks, cache existence or cache attributes.
The helper record participates in runtime ABI checks, shared loader identity
and helper-cache completeness validation.

On Linux the existing native OS kernel now exposes stat as four core i64 values:
size, directory flag, regular-file flag and modified milliseconds. It retries
EINTR, follows symlinks, preserves the canonical IOError classifications and
uses unsigned intermediate arithmetic for Go-compatible int64 milliseconds.
The canonical Able adapter still constructs a fresh `FsMetadata` value through
ordinary nominal translation. Every call reads the filesystem. Other platforms
retain the previous Java implementation.

This removes the extra JDK attributes carrier and its individual JNI field
writes. There is no branch on an Able nominal/container name, program name or
benchmark input. The same path conversion serves ordinary host filesystem
operations, and the same stat implementation serves all canonical metadata calls.

## Verification

Tests check observed file changes/deletion, changed symlink targets, logical cwd
changes, preserved lexical `..`, equal string keys, invalid paths and concurrent
key/result publication. A separate metadata test compares files, directories,
Unicode paths, symlinks and pre-1970 times with independent JDK file attributes.
Existing file flags, process ownership, single-worker pipe fairness and real
PTY restoration tests remain green.

The focused path/host/cache checks pass in 20.884s. Native metadata/host checks
pass in 11.067s. The complete JVM short suite passes in 226.540s; vet passes.
All 1,326 retained Go/reference source files and canonical stdlib dependencies
match the preceding snapshot. Its full strict Go results are retained with
that source audit; no Go runtime or library source was changed in this tranche.

The accepted compiler candidate is
`/var/tmp/ablegraal-v12-metadata-closed`, SHA-256
`3b079dcccec5d9f88368e4d533937a4726112b435ed404b389c8bbe754eb2396`.
The earlier candidate copy has identical bytes. The native kernel SHA-256 is
`2588df6a64011fb940a8a220b57a72a83c0ceca4972d44fb70e2e2193d52fc3d`;
its exact preprocessed-input rebuild matches.

## Controlled comparison and acceptance

A separate quiet comparison alternated native Go, the preceding compiler, the
path-only candidate and the native-stat candidate across five cohorts, using
the same source and control, 200 excluded warmups and 100 samples per cohort.

| Implementation | Ratio to Go |
| --- | --- |
| Preceding filesystem checkpoint | 1.155347x |
| Lexical path cache only | 1.087757x |
| Path cache and native stat | 0.982910x |

The native-stat candidate's cohort ratios are 0.998906, 0.988958, 0.962059,
0.978473 and 0.986631. Every warmup/sample checksum matches the independent
closed-form oracle. This comparison isolates the measured implementations;
it does not replace the complete primary window or establish universal speed.

The fresh acceptance window retains all 52 comparison inputs and every preceding
miss. Its final result and immutable snapshot are recorded below.
The Linux/glibc/private JVM API limitations of the preceding host checkpoint
remain. General dynamic/erased values, untyped rebinding, primitive result ABI,
concurrency observables, remaining compile/output failures, diagnostic/setup
verification and the 227-heading normative review are still open. The indexed
write-result decision remains pending; no normative rule was changed here.

## Final primary result and source checkpoint

Final conformance remains 348/394 on the frozen ported source and 340/394 on
its preceding OS-only source. All inputs/passes from both respective matrices
are preserved; there are no compiler panics. The seven output mismatches,
18 ported compile failures and 21 unverified diagnostic/setup cases remain.

The primary quiet window passes 32/52 means, with 20 misses and no failed
benchmarks. Every 112,000 excluded warmup / 101,000 timed checksum matches.
All 52 previous source/control/harness inputs, flags and sampling budgets are
unchanged. Filesystem metadata is the sole pass/miss transition: 0.979959x Go
(5.660ms versus 5.776ms per 10,000 operations), with cohort ratios 0.980731,
1.001307, 0.973635, 0.954982 and 0.989993. The previous other 51 workloads keep
the same pass/miss classifications. All 20 misses remain in the primary report.

Environment lookup averages 0.858692x Go, constructor interfaces 0.838530x
and raw channels 1.011203x. One raw-channel cohort exceeds 1.02. No universal
performance result follows from the metadata improvement.

The immutable source/dependency closure, diagnostics, JFR input/summary,
controlled comparison, raw primary records, native provenance and matching
compiler/reference rebuilds are linked from
`../docs/perf-baselines/2026-10-28-graal-filesystem-metadata-source-manifest.json`.
The preceding host checkpoint remains linked and its artifacts are unchanged.
Next work includes primitive dynamic-result metadata/formatting without dropping
width or signedness checks, followed by the remaining semantic/runtime gaps.
Full v12 and universal warmed 1.02x native Go are unmet.
