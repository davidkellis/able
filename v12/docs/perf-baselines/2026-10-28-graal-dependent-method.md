# Dependent method bounds and quotient lowering — 2026-10-28

The fresh 57-workload timing window is invalidated by unrelated Go tests.
All 122,000 excluded warmup / 106,000 timed checksums match, but no timing pass
is promoted. The latest accepted preceding window remains 50/57, with
7 misses and 0 benchmark failures. Compatibility is 365/406
with the current frozen canonical library and 352/406 with the older library,
preserving all 405 preceding inputs and every preceding pass. Full v12 and
universal warmed execution within 1.02 times native Go remain unmet.

Compiler: `/var/tmp/ablegraal-v12-dependent-method-checked`  
SHA-256: `c10bfadcdda4eb876fc9dd5e04d39c062cf21ca65fa816b70b75f7f2c37d36fb`  
Reference: `/var/tmp/able-graal-dependent-method-go-ref-checked`  
SHA-256: `6dcd16ab2049b42333e8ae1807219a630f0f7395adf51bbc60fb8bf772dc9797`

## Implementation

Generic interface methods now defer own-binder-dependent constraints until all
call-site type arguments and expected results have bound. Declaration aliases
resolve at their home; caller-selected private dictionaries remain part of
specialization identity. Concrete, existential and default calls have coverage.
Inherent, union, static and owner-bound methods use the shared receiver matcher
when the older compatibility registry cannot resolve their requirements.

Canonical binder-position comparison validates both inline and where
requirements. Renaming and weaker/inherited requirements are accepted; stronger
ones are rejected. Interface call substitutions remain separate from permuted
implementation names. Owner and method binder scopes are also separate, including
specificity metadata and static factory seeds. An unused owner parameter cannot
be inferred from a same-named shadowing method parameter. The reference checker now distinguishes ambient owner/interface substitution
from invocation of a function with its own generic binders. Nested callable
substitution protects those binders, while type-qualified exports still bind
captured owner parameters. The checked CLI covers the shared shadowing case.
No AST/grammar change,
nominal-name special case, runtime wrapper or reflective dispatch is added.

General primitive wide quotient lowering uses a quotient-only helper for //.
Remainder and divmod keep the existing pair API; signed/unsigned full-width,
zero-divisor and overflow behavior retain the checked fallback. This is not a
Ratio-specific rule. Broader Self-dependent method evidence, dynamic/nominal
ABI, contextual/eval, host/async, public String iterator-size and the complete
227-heading normative review remain open.

Design: `../../design/graalvm-dependent-generic-methods.md`.

## Experiments

The 339-byte division method's full-width fallback was extracted in an isolated
trial. Mean Ratio after/before is 1.001523, so the split is rejected. The selected
quotient-only lane improves all five paired Ratio cohorts: after/before
0.955218, with mean 1.247700 times native Go. Unlike the earlier rejected two-API
experiment, common Euclidean remainder loops already use native locals and this
trial changes only quotient emission. The original pair API remains available.

A subsequent quotient-zero/one shortcut has an inconsistent paired result
(1.006918 mean, with cohort ratios from 0.696707 to 1.418367) and is rejected.
Keep all cohorts and whole trials. The broad small-quotient oracle grid remains
useful and is retained independently of that rejected optimization. All three
arithmetic trials have matching frozen-overlay rebuilds; newly added live Go
files are explicitly hidden when reconstructing the preceding frontend.

The current generated Ratio parent classes and all five dynamic child class
sets are identical to the selected quotient trial. Its paired mean is 1.247700
times native Go and remains a miss. The fresh full-window timings are invalidated
by overlapping unrelated tests and are retained only as diagnostic evidence.
No gain or loss on unrelated rows is attributed without an established cause.
Final JIT assembly/inlining and generated-class comparisons are retained as
diagnostics, separately from acceptance timing.

## Verification

Final JVM short suite: 407.126s. Both full strict Go interpreter packages pass:
224.050s tree-walker, 193.891s bytecode. Typechecker, vet and focused generic/dispatch/
wide-numeric checks pass. The final reference includes the ambient-scope typechecker correction. Eight shared fixtures agree in both checked Go CLIs and JVM.
All 1,093 official Unicode 16 cases pass all three modes with the final compiler.

The independent wide oracle preserves every preceding input sequence and adds
direct quotient success, zero-divisor and overflow checks plus an exhaustive
small-positive grid: 658,270 total checks. The 4,402-case wide Euclidean oracle
also passes, including negative/full-width fallback and live stack prefixes.

The new shared 10_34_dependent_method_bounds fixture exercises self/forward/where
bounds, renamed/permuted implementation binders, inherent/owner methods,
existential/default dispatch and method/owner shadowing. Stronger JVM probes
retain distinct caller-private evidence in both first-use orders and reject
missing, unknown or strengthened requirements. Initial failing probes and a
corrected Go test insertion/inheritance-header setup remain preserved.

The complete current-library attempt hit its unchanged 20-second compile
budget on persistent-map/set under concurrent validation load. A source- and
budget-identical isolated recheck passes. The final report retains explicit
provenance for the complete run and that corrective result; every other row is
unchanged. The older-library complete run needs no corrective row.

The current-library matrix has 14 compile errors, 6 output mismatches,
10 unverified diagnostics and 11 unverified setup cases. Some sources are
intentionally invalid or target-specific. Compatibility is not full normative
coverage. The final heading index is recomputed from the corrective fixture
rows: two cached aggregate counts were stale; no fixture status changes. Of 227
numbered headings, 49 have no mapped fixture and 50 have no passing mapped
fixture. All still require normative review; these mapping counts alone prove
neither support nor a missing implementation. In particular the old method-set fixture ends in an invalid bool
call; use valid probes to establish actual method support.

A separate fixed-type alias qualifier probe also fails against the preceding
frozen Go checker; it remains a recorded reference gap. One initial full
bytecode run and an isolated retry failed external plugin builds while
obtaining VCS status. Subsequent trace/isolated/full checks pass without a source
change; the cause remains unestablished. Retain all failed validation attempts.

The root wrapper still fails its historical performance-ledger assertion
(expected current, observed invalidated). It is not a successful repository-wide
gate. Preserve that failure and every remaining compatibility/performance gap.

## Timing evidence and source audit

The complete fresh timing window observed unrelated Go tests on the shared
host. Its whole window is retained, explicitly invalidated. The controller's
local concurrent_checks_or_builds=false field is superseded by the external
process monitor and first-window rejection record. A second run waited for 60
continuous idle seconds; unrelated test activity repeatedly resumed before
admission. Only our two pending managers were cancelled, with no retry benchmark
started. No timing number from this full window is promoted.

All 57 preceding workloads, sources, native Go controls, adapters, harnesses,
module inputs, oracles, library freezes, versions, affinity, JVM flags and
budgets are unchanged. Standard rows use 200 excluded warmups, 100 timed samples
and five alternating cohorts; the extended await window is retained. Independent
audits recompute all 228,000 checksums, means, ratios and classifications. These
validate record arithmetic and input identity, not performance acceptance.

The preceding accepted checkpoint remains 50/57 means with seven misses. The
selected isolated quotient trial is recorded above. Establish a fresh complete
quiet window before updating the current performance status. Source/dependency
snapshots and matching compiler/reference and all three trial rebuilds are bound
by the adjacent source manifest. All earlier evidence and failed attempts remain.

| Preceding accepted workload above 1.02 | Warmed Able / native Go |
| --- | ---: |
| frontier / float_arithmetic | 1.197337 |
| frontier / spawn_handoff | 1.277138 |
| frontier / recursive_quicksort | 1.279409 |
| frontier / await_protocol | 1.028515 |
| mixed-scalars / dynamic_scalar_context | 1.317518 |
| source-backed / dynamic_scalar_context | 1.320643 |
| canonical-ratio / canonical_ratio | 1.326932 |
