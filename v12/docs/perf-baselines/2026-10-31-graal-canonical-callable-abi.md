# 2026-10-31 — Canonical callable ABI

Equivalent immutable callback signature components now use a canonical JVM
interface, including anonymous sums, nested callbacks and outcome payloads.
Generic records and arrays of these callbacks retain shared identity through
alias reads and writes. Semantic calling shapes and captured private proofs
remain attached to values; numeric widths, arity and named union identity remain
invariant.

Fresh full JVM short passes (833.509s, 2023 pass events). Both fresh full
strict Go suites pass (412.420s treewalker, 393.583s bytecode; 3216 events
each).
Scoped vet and byte-identical closed rebuilds pass. The shared fixture checks
62 lines. Compatibility is 426/459; all preceding 458 sources, oracles and
statuses are unchanged. All 84 checksum smokes pass with 201 inputs, preserving
all preceding 199. Short timings are unranked. All 28 JVM exact probes pass;
both Go modes pass 27, with the static generic callable destructuring checker
failure retained. Five invariance cases reject; two imported generic modes and
private implementation isolation pass. Six targeted mutations fail without
build failures.

The runtime-defined equivalent-callback record workload measures 0.015460x
native Go, with a descriptive paired 95% interval of 0.015290–0.015630. All
five cohorts and the upper interval meet 1.02 on this compiler.

The preceding compiler fails the new workload before a valid checksum and has
no speed score. No qualification transfers to the preceding 83 workloads.
Physical conversions beneath other mutable nominal arguments, private-proof
joins, generic/overloaded contexts and dynamic publication still need work.
All 227 normative heading reviews remain unverified, and the root runner retains
three historical spec-fingerprint failures. Full v12 and universal warmed 1.02x
native Go remain unmet.

Current handoff: `v12/design/graalvm-canonical-callable-abi.md`.
Previous specialization keys: `v12/design/graalvm-complete-callback-keys.md`.

## Evidence

The source manifest is
[`2026-10-31-graal-canonical-callable-abi-source-manifest.json`](2026-10-31-graal-canonical-callable-abi-source-manifest.json).
It links the preceding complete-callback-key manifest and archives the selected
source, immutable source closure, exact probes, full test logs, all corpus rows,
mutations, all checksum smoke inputs/records and every primary phase/JIT/monitor
record. Unsupported baseline artifacts and failed draft/verification attempts
are retained. No old measurement or spec fingerprint is silently refreshed.

The raw corpus run retained two 20-second compilation timeouts. Exact replays
passed in 8.598s and 9.860s with the same limit, compiler, source and oracle.

| Metric | Value |
| --- | ---: |
| Native Go mean ns | 2256241.034 |
| JVM mean ns | 34880.376 |
| JVM / Go | 0.015459508 |
| Paired descriptive 95% interval | 0.015289976–0.015629809 |
| Minimum / maximum cohort ratio | 0.015271632 / 0.015614392 |
| Excluded warmup checksums | 100000 |
| Timed checksums | 1000 |
| Phase status | phase_clean |

The checksum is independently derived as `n*(n-1)/2+6*n`. Native timed samples
allocate zero bytes. Three excluded native warmup observations report 16 bytes
each; those raw records remain retained. Initial install/JIT warmup is recorded
separately. The paired interval is descriptive evidence from the fixed five
cohorts; it is not
a claim that one workload proves general native performance or full semantics.
The shared fixture and exact checks establish the tested boundary only. All
remaining normative and performance gates stay open.
