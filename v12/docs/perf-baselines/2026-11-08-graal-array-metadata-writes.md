# Selected Array metadata compiler: standalone native-Go control

Typed Array length/capacity writes now preserve aliases, converted i32
assignment results and RHS-before-receiver evaluation. Capacity writes reserve
backing without truncating values. Negative counts raise catchable Errors and
leave stored values intact. Producer-owned dynamic projections update the same
Array. Ordinary structs named Array retain ordinary nominal field lowering.
The shared AST mapper preserves grouped assignments under rescue/ensure;
ungrouped forms keep RHS handling. Both Go modes and MemberAssign now expose
invalid metadata counts as raised Able Errors. General tasks continue to use
JVM virtual threads, with unchanged polling budgets.

Final source8 freshly passes 18 JVM roots/18 subtests,
334 Go roots/128 subtests and 113 parser roots.
The existing keyword-policy parser skip remains explicit. The preceding source6
270 JVM roots/426 subtests retain their earlier scope;
only three Go reference implementation files and one Go test differ. They are
not counted as fresh final-source8 unit passes. All 550 strict exec fixtures
pass per Go mode and official harness (2200 explicit passes). All 183 AST fixture
IDs plus 54 scheduler children pass per mode under the existing explicit warn
policy. Four native grammar corpus cases pass. JVM compatibility is 531/550:
nine raw compile errors and ten default diagnostic-unverified cases remain;
all ten exact strict diagnostics pass. Prior 549 sources/oracles/statuses stay
unchanged. Scoped vet, an identical selected compiler rebuild, actual-checkout
focused checks and the new fixture in both Go modes/harnesses pass. The original
wrapper retains the same three inherited budget/admission failure labels.

The directly measured complete 65536-byte pipe averages 230060.269 ns
versus 148822.189 ns for independently written standalone native Go:
1.545873x. All five cohorts and normal host activity remain. All
1600500 recorded warmup and 40000 measured checksums pass.
Initial warmup is excluded and recorded separately. JIT-clean windows: False;
all five have active regular level4 JVMCI guest entries. The descriptive paired
native-ratio interval is [0.947660, 2.191644]. Every measured JAR
class/resource is pinned. No older qualification transfers. No performance gain
is attributed to these semantic changes. Full v12 and the universal <=1.02x
target remain unmet.

All expensive jobs use the original serialized runner: 3 GiB max, 2 GiB high,
zero swap, 128 pids and 8 GiB host reserve. Pre-publication peak observed memory
is 1.573 GiB; no OOM is observed;
12 scopes lack final event samples. Source8 pins
6090 inputs, including 6088 actual selected source files. Frozen v10/v11,
archived stdlib, canonical external stdlib and preceding sealed evidence remain
untouched. Owned rebuildable caches are cleaned; raw evidence remains.

Next: finish storage-handle interchange, metadata compound writes and open
read_slot/kernel fallbacks; reconcile uninitialized nonnullable slots and Go
metadata assignment conversions without silently choosing a broader rule.
Complete normative/foreign/producer coverage and Go iterator-close failure
propagation. Profile the actual optimized guest body and construction, host
and polling costs before optimizing; qualify representative native-Go programs.
General void-union coercion, inferred/top-level propagation, nil/void Error
implementations and non-callable-field collision questions remain unchosen.

Raw review: `/var/tmp/able-graal-array-metadata-5dqzgo4o/qualification-pipe8/review8.json`.
Source: `/var/tmp/able-graal-array-metadata-5dqzgo4o/source8.json`.
Compiler: `5ff16b61ed0a6c75d72ef7a70084fbd97ebc3b3dacfbdcd502b1e8691f14a3e6`.

The baseline is handwritten standalone Go, not Able-to-Go output. Allocation,
fill, OS-pipe creation, spawned writer, read through EOF, closes/join and complete
checksum all remain inside the timed call. Warmup, launch and installation are
excluded and separately recorded. This is an application qualification attempt.
