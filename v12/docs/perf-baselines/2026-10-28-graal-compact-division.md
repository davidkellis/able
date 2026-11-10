# Compact division, dependent closures and indexed updates — 2026-10-28

The complete window passes 50/57 workload means, with 7 performance
misses and 0 benchmark failures. All 122,000 excluded warmup / 106,000
timed checksums match. Compatibility is 364/405 with the current frozen
canonical library and 351/405 with the older OS-library freeze, preserving
all 402 previous inputs and every previous pass. Full v12 and universal warmed
execution within 1.02 times native Go remain unmet.

Compiler: `/var/tmp/ablegraal-v12-compact-division-final`  
SHA-256: `5e47de070cafd11c03265ff5fbb598b8ab359fc02245a73aa62e9e16bd1822a1`  
Go reference: `/var/tmp/able-graal-compact-division-go-ref-final`  
SHA-256: `546b87bae0e4c40fc79d62190dc32e30d45e49f98d2c79eb2ee4b90c153ce62c`

## Semantics and implementation

The maintainer selected returning the original getter Error in compound indexed
updates. Section 14.1.1 now states this explicitly. RHS, receiver and key run
once, in that order; getter failure skips arithmetic and setter calls. Success
returns the computed value passed to the setter, while setter Error and operator
exceptions retain their respective returning/raising behavior. The tree-walker,
cached bytecode path and JVM implementation agree, including Error identity.

Each JVM generic specialization plans its own protocol-result match without
mutating shared resolver ASTs. Parameter context applies to callable keys and
operator RHS values. Native arrays keep their established lowering. Their
broader outcome interoperability remains open.

Dependent generic closures now register all binders before canonicalizing
constraints. Self/forward/where bounds, alpha-equivalent reassignment, aliases,
caller name collisions, captures and monomorphic projection have coverage.
Incompatible families are rejected; ordinary scheme identities stay unchanged.
Generic-method dependent bounds remain open.

General primitive wide division recognizes divisor one and the nonnegative
signed-limb domain, with the original checked 128-bit fallback. A guarded
Euclidean recurrence keeps private i128/u128 locals in native long slots during
the loop, retaining ordinary backedge scheduler polls and writing values back
on exit. Capture/handler/spawn/iterator contexts retain the original path.
There is no nominal, function, module or benchmark-name selection. Canonical
Ratio continues through shared nominal translation.

Design and proof: `../../design/graalvm-compact-division-indexed-updates.md`.

## Trials and diagnostics

Frozen-parent numeric trials isolate each arithmetic change. All six trial
binaries have matching frozen-overlay rebuilds, including the rejected
separate-accessor and multiplication candidates. Separate quotient/remainder
accessors regress every Ratio cohort (mean after/before 1.335838) and were
removed. Two-limb multiplication did not help (1.014556) and was removed;
WideInteger.java and lower_wide.go match the preceding checkpoint exactly.

Compact positive division improves all five Ratio cohorts (0.714205), followed
by divisor one (0.926123), native guarded recurrence (0.783989), and its
own divisor-one branch (0.975649). These are separate paired comparisons;
their products are not an end-to-end speed claim. The last paired mean is
1.310573 times native Go. The fresh primary Ratio mean is 1.326932 times Go;
it remains a performance miss.

A pre-change diagnostic retains Graal assembly/inlining records. Final assembly
is recorded separately after the complete timing window. Diagnostics are not
acceptance measurements. Preserve every whole trial, cohort and miss.

An old frozen overlay initially admitted newly added live Go files, causing a
build failure. Correct proof overlays explicitly hide new files before applying
archived trial overrides. The failed build/pilot records remain separate.

## Verification and limits

JVM short suite: 258.703s. Corrected full strict Go interpreter packages pass:
128.279s tree-walker and 118.457s bytecode. Typechecker, vet, focused callable/index
checks and corrected fixture checks pass. Seven shared fixtures agree across
both checked Go modes and JVM. All 1,093 official Unicode 16 cases pass all
three modes against the current compiler/reference and unchanged library freeze.

The independent wide oracle preserves every original random input and adds
compact-domain cases, for 627,535 checks. An independent 4,402-case loop oracle
checks signed/unsigned and full-width inputs, negative divisors, quotient
overflow for remainder, final y, captured fallback and live stack prefixes.
The first full Go run failed an unsuffixed minimum-i128 literal in the new
fixture. Explicit boundary widths fix it; the failed run remains preserved.

Both complete compatibility matrices use the final compiler. The one new
fixture whose width suffixes changed after its first JVM run is rerun, and each
final report verifies every current fixture hash. Its provenance retains the
original complete report and corrective result. Every other result is retained
from the corresponding complete run. No previous fixture or oracle is edited.
The current-library matrix still has 14 compile errors, six output mismatches,
10 unverified diagnostics and 11 unverified setup fixtures. Corpus compatibility
is not full normative coverage; the 227-heading review remains incomplete.

The root wrapper again fails its historical performance-ledger comparison
(expected current, observed invalidated). This is not a passing repository-wide
gate. Public String iterator-size, dynamic/nominal ABI, contextual/eval,
generic methods, host/async and remaining lowering gaps remain open.

## Complete performance window

Every preceding workload, Able source, native Go control, adapter, harness,
module input, oracle, version, affinity, JVM flag and sample budget is retained.
No workload is added or removed. Frozen library roots remain unchanged. Each
standard row uses 200 excluded warmups, 100 timed samples and five alternating
cohorts; the existing extended await budget remains intact. Launch, source
installation/compilation, warmup and steady timing remain separately recorded.
GC remains included in steady timing. No unrelated tests, builds or profiling
run alongside the clock.

Independent audits recompute all 228,000 warmup/timed checksums, phase counts,
means, ratios and threshold classifications. All previous comparison inputs
are unchanged. Raw trials, primary cohorts, initial failures and corrective
checks are retained with source/dependency snapshots and matching compiler,
reference and trial rebuilds in the adjacent source manifest.

| Workload above 1.02 | Warmed Able / native Go |
| --- | ---: |
| frontier / float_arithmetic | 1.197337 |
| frontier / spawn_handoff | 1.277138 |
| frontier / recursive_quicksort | 1.279409 |
| frontier / await_protocol | 1.028515 |
| mixed-scalars / dynamic_scalar_context | 1.317518 |
| source-backed / dynamic_scalar_context | 1.320643 |
| canonical-ratio / canonical_ratio | 1.326932 |

Primary evidence: `2026-10-28-graal-compact-division-performance-summary.json`,
`2026-10-28-graal-compact-division-record-audit.json`,
`2026-10-28-graal-compact-division-performance-input-audit.json`, and
`2026-10-28-graal-compact-division-source-manifest.json`.
