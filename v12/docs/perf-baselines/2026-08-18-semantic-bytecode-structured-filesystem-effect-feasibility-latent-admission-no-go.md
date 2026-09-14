# Semantic Bytecode Structured Filesystem Feasibility Finds a Latent Admission No-Go

Date: 2026-08-18

Decision: do not authorize a live structured-filesystem service. The paired
services are semantically feasible, and modeled support clears feature
preflight for all nine applications where they were the only reported
blocker, but zero of those applications can prepare an executor. Seven expose
the general primitive `__able_String_from_builtin/1` bridge and two expose
`__able_hash_map_set/3` as a second, previously hidden admission layer.

The temporary tests and inventory were removed. This tranche retains no
production or test code and changes no executor, semantic ABI, compiler,
stdlib, legacy runtime, language, dependency, nominal rule, benchmark rule,
or WASM path.

## Exact contracts

The canonical Go stdlib defines the pair as:

- `fs_read_lines_prefix_text_fast(String, i32) -> IOError | String`; and
- `fs_split_lines_fast(String) -> Array String`.

The prefix service opens the path before checking a non-positive count, so
zero and negative requests still validate the path. It scans at most the
requested number of lines, normalizes LF, CRLF, and bare CR terminators,
preserves a final unterminated line, emits one LF after every selected line,
and closes the file synchronously. The Go implementation copies raw bytes
into its String without an eager UTF-8 validation pass. The split service
returns an empty Array for empty text and removes exactly one final empty
split component produced by the prefix service's trailing LF.

Host failures preserve canonical `IOError` fields and classifications:
`PermissionDenied`, `NotFound`, `AlreadyExists`, `InvalidInput`, `Closed`,
`BrokenPipe`, `TimedOut`, or `Other`, with the host message and requested
path.

## Temporary semantic model

A test-owned model performed native Go file reads and directly allocated
semantic String, Array, union-success, and nominal `IOError` graphs in a
semantic heap. It covered empty files, mixed terminators, leading/interior/
final empty lines, final unterminated lines, a 96 KiB scanner token, invalid
UTF-8 bytes, non-positive counts, missing paths, every error-kind branch,
repeated calls, file mutation, Array mutation isolation, roots, collection,
and closed ownership.

The model proved that repeated calls produce fresh mutable Array identities
and fresh result Strings, never reuse stale file contents, retain no file
handle or host-registry object, and require zero ordinary interpreter
crossings. After result roots close, the complete String/Array/nominal error
graph collects. The service is synchronous, so it retains no cancelable task
or handle after return.

Three complete focused repetitions passed in 14.82 seconds at 196,428 KiB
peak RSS. The canonical 19-row modeled inventory encoded to 2,049 bytes at
SHA-256
`f807934d9f2bf85019589a99820fc531466f7c76be497195552005eabecf39b5`
on every repetition. Direct canonical `fs.test.able` runs passed through the
Go tree-walker in 1.21 seconds and legacy bytecode in 0.63 seconds; the full
canonical stdlib suites also passed in 15 seconds per engine.

## Corpus gate

The paired services occur together in 19 applications. The prior feature
trace reported no other blocker for nine distinct application families. A
temporary modeled host-effect declaration cleared semantic feature preflight
for all nine, but executor construction then exposed the next layer:

| Latent executor owner | Applications | Count |
| --- | --- | ---: |
| `__able_String_from_builtin/1` | channel rollup, document pipeline, policy callbacks, signal dispatch, stencil reduction, transform chain, sensor calibration | 7 |
| `__able_hash_map_set/3` | text index, transaction ledger | 2 |

Thus the modeled pair admits zero executors, not the required six. The earlier
“sole blocker” count was accurate only at semantic feature preflight; it was
not an executor-admission claim. No application was executed under a modeled
filesystem rule, so there is deliberately no verifier or performance claim.

## Why the live route stops

Implementing the filesystem pair now would create a dormant production path:
the broad cohort would still reject before evaluation, the required six
verifier-backed applications would not exist, and the new effect-result graph
machinery could not be judged by real programs. The no-go gate prevents a
semantically plausible service from landing before its actual selection
dependencies are known.

The seven-application owner is not a named-container rule. It is the explicit
language kernel bridge from the primitive semantic String carrier to a fresh
native semantic `Array u8`, already required by the String contract. The two
HashMap rows do not independently clear the six-application bar and do not
authorize a named-container optimization.

## Verification and resource controls

- focused semantics, ownership, error, lifecycle, inventory, and latent-owner
  tests passed three times;
- the governing four-program semantic parity and zero-ordinary-crossing guard
  passed in 21.414 seconds (22.06 seconds command wall, 196,772 KiB peak RSS);
- all temporary model and inventory files were removed after capture;
- production semantic feature support still excludes both filesystem names;
- all commands used CPU 15, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and
  disk-backed `/var/tmp`;
- every individual test remained below one minute; and
- the disposable build directory was removed, leaving no large scratch tree.

## Next recommendation

Build a production-neutral semantic feasibility model for
`__able_String_from_builtin/1`, composed with the already modeled filesystem
pair, before implementing either live path.

Why: this one general primitive bridge is the first latent executor owner in
seven unlike applications, enough to satisfy the six-application breadth
gate. Filesystem support alone cannot select a single member of the intended
cohort.

What it entails: freeze the exact kernel contract for semantic String input,
interface unwrapping, empty and invalid-byte data, `u8` immediate carriers,
fresh mutable Array identity, errors, roots, and collection. Build a test-owned
direct String-to-`Array u8` allocator, then compose modeled filesystem and
String support across all seven applications and rerun executor preparation.
Authorize a live combined dependency sequence only if at least six prepare;
if another shared pre-start owner appears, retain no runtime code and record
that layer instead.

Why it is important: it advances the native-carrier/no-boxing architecture at
an explicit primitive kernel boundary while preventing premature filesystem
machinery or a two-program HashMap branch. Clearing the complete pre-start
chain is necessary before verifier-backed semantic execution and honest broad
performance profiles are possible.
