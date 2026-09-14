# Telemetry semantic differential and 47-product helper census: no-go

Date: 2026-08-03

## Decision

Close the tranche with no compiler, generated-runtime, interpreter, bytecode
VM, canonical-stdlib, language, dependency, benchmark, frozen-workspace, or
WASM production change.

Versioned Telemetry's generated application does not cross the
compiler/interpreter boundary. Its final module resolves 96 packages and omits
`pkg/interpreter`. Its allocation shape is also already close to the semantic
Go control. The material differential is CPU in generated checked-arithmetic
helpers that Go cannot inline:

- generated Telemetry spends 6.55 of 12.16 merged CPU seconds (53.87%) in
  checked signed multiply, divmod, addition, and their signed-bounds work;
- the semantic control's equivalent checked addition and multiplication are
  inlined at the hot call sites;
- the generated application allocates only 1.44% more bytes and 0.39% more
  objects than the semantic control, and both allocate one nominal `Sample`
  pointer per accepted record.

The exact helper family is material in amplified Binary Event Log (31.50% of
merged CPU) but not Policy Record Dispatch (0.88%), despite the latter having
66 static application-origin helper call sites. Only two unlike material
witnesses exist, below the required three. Binary Event Log also lacks a
semantics-matched control and retains HashMap, hashing, and dynamic-conversion
confounds. No implementation candidate was admitted.

## Integrity and profiling method

Fresh Versioned Telemetry, Binary Event Log, and Policy Record Dispatch
products were built with `--no-fallbacks`. Each passes its public verifier,
resolves 96 packages, and omits
`able/interpreter-go/pkg/interpreter`. Therefore none of the measured
applications boxes values because of a compiled/interpreted transition.

The semantic Telemetry control gained opt-in main-phase diagnostics:

- `ABLE_SEMANTIC_CPU_PROFILE` writes a CPU profile;
- `ABLE_SEMANTIC_ALLOC_PROFILE` writes an exact allocation profile;
- `ABLE_SEMANTIC_STATS` writes allocation counters.

With none of these variables set, the hook is inert. Focused profiler tests
pass in 0.014 seconds, and the complete isolated semantic-control suite passes.
The benchmark source, arguments, verifier, and production compiler/runtime
were not changed.

Five alternating CPU-profile processes per Telemetry lane were pinned to one
CPU with `GOMAXPROCS=1`. All ten processes passed the public verifier and
produced the same output hash. The profiled wall-time means were 2.464270
seconds for generated Able and 1.295822 seconds for semantic Go, a 1.9017x
ratio consistent with the prior quiet 1.9511x timing result.

Three allocation-counter processes per lane also passed. Each lane returned
the same exact allocation totals on every run:

| Main-phase allocation measure | Generated Able | Semantic Go | Delta |
| --- | ---: | ---: | ---: |
| Allocated bytes | 430,787,312 | 424,667,224 | +1.44% |
| Allocations | 13,325,303 | 13,273,879 | +0.39% |
| GC count | 160 | 120-121 | +39-40 |

Rate-one profiles attribute 13,209,396 hot generated-main objects and
13,209,400 semantic `calculate` objects to the required per-record nominal
allocation. The lightweight counters are authoritative for totals because the
generated phase profiler's rate-one start/end subtraction makes its displayed
pprof percentages exceed 100%.

## CPU differential

The five profiles per Telemetry lane were merged before attribution:

| Generated owner | Flat CPU | Percent |
| --- | ---: | ---: |
| `__able_checked_mul_signed` | 2.88 s | 23.68% |
| `__able_divmod_signed` | 1.98 s | 16.28% |
| `__able_checked_add_signed` | 1.31 s | 10.77% |
| signed-bounds work | 0.38 s | 3.12% |
| Combined | 6.55 s | 53.87% |

The corresponding semantic profile spends 1.76 seconds in inlined
`checkedMulI64` and 0.76 seconds in inlined `checkedAddI64`. Both lanes retain
the same checked-overflow and failure contract; the distinction is generated
code shape, not removed semantics.

No material generated-only nominal boxing owner appears. Generated Array
writes still contain a zero-sample `runtime.VoidValue` /
`__able_runtime_error_value` cold-control sequence, and the interface/policy
adapters are comparable across the two lanes.

## Go compiler, SSA, and assembly

Go's inliner reports:

| Function | Generated decision | Semantic decision |
| --- | --- | --- |
| checked signed add | reject, cost 232 | inline `checkedAddI64`, cost 36 |
| checked signed multiply | reject, cost 562 | inline `checkedMulI64`, cost 65 |
| signed divmod | reject, cost 452 | native operation remains inside callers |

The generated main body is 7,189 text bytes with 1,464 static instructions and
118 static calls. Semantic `calculate` is 6,167 bytes with 1,336 instructions
and 66 calls. The generated checked add, multiply, and divmod helpers add
261, 531, and 455 text bytes respectively. Optimized SSA confirms that
generated divmod retains its general control/error blocks and an out-of-line
call boundary, while semantic `calculate` contains inlined checked arithmetic.

This is useful evidence for a possible general primitive-lowering rule, but it
is not authorization to implement one: checked arithmetic is a previously
closed route and requires new three-unlike-program evidence before reopening.

## Static 47-product census

Every promotion-eligible stable product was regenerated source-only with the
current strict compiler. All 47 source hashes match the corrected corpus.
The census maps each helper call's registered AST node origin back to the
application source, excluding identical helper definitions and unrelated
stdlib calls.

Among sustained applications, Versioned Telemetry is uniquely dense:

| Application | Application-origin checked-helper calls | Able / semantic Go |
| --- | ---: | ---: |
| Fib | 1 | 0.9783x |
| Binary Trees | 1 | not required; public target passes |
| Matrix Multiply | 2 | 1.0441x |
| QuickSort | 1 | not required; public target passes |
| Sudoku Masks | 4 | 1.0441x |
| Base64 | 0 | public target passes |
| JSON | 0 | public target passes |
| Monte Carlo Pi | 4 | public target passes |
| TapeLang Alphabet | 9 | 0.7928x |
| Versioned Telemetry Pipeline | 79 | 1.9511x |

Several launch-floor or short applications have larger static counts:
Concurrent Tree Folds has 162; Concurrent Audio Voices and Concurrent Packet
Codecs have 141 each; Concurrent State Machines has 134; Concurrent Scene
Tiles has 133; and Concurrent Signal Dispatch has 103. Static occurrence does
not establish hotness, so only existing verifier-supported diagnostic
workloads were sampled.

The adjacent JSON retains all 47 paths, source and generated-Go hashes,
duration classes, application-origin counts, and whole-product counts.

## Unlike sampled census

Binary Event Log already exposes a verifier-backed `--profile` workload.
Twenty independent main-phase profiles all passed. Their merged 4.92 seconds
attribute 1.55 seconds (31.50%) to checked add, multiply, and divmod. This is a
second unlike hot witness, but not yet a semantics-aligned timing witness.

Policy Record Dispatch was selected as the third unlike row because it has 66
application-origin helper calls. One hundred independent default-workload
profiles all passed and produced one output hash. Their merged 4.53 seconds
attribute only 0.04 seconds (0.88%) to the helper family. Regex NFA execution
and its allocation dominate instead.

The materiality intersection therefore contains Telemetry and Binary Event
Log, not three applications. Static call density alone is insufficient, and
no production candidate clears the breadth gate.

## Safety and cleanup

All task artifacts stayed under the disk-backed workspace
`/var/tmp/able-v12-telemetry-differential-20260803.0iLipv`; none entered
RAM-backed `/tmp`. Builds were serial with `GOMEMLIMIT=1GiB`, `GOGC=50`, and
`GOMAXPROCS=1` inside a user cgroup with `MemoryHigh=4G` and `MemoryMax=6G`.
No process was killed and no memory warning occurred.

After durable evidence validation, the exact 2,263,388 KiB task workspace was
removed. Its path no longer exists and the deletion is not recoverable.

## Next

Build a semantics-matched Go control for Binary Event Log's existing
verifier-backed `--profile` workload, then audit the remaining high-helper
rows for one safe existing workload amplifier before considering checked
arithmetic lowering again.

Why: Binary Event Log is the only second application where the helper family
is materially hot, but its current profile is confounded by HashMap, hashing,
and dynamic-value conversion. A semantic control is required to establish how
much of the 31.50% is avoidable generated-code cost rather than required Able
behavior.

What it entails: preserve checked fixed-width arithmetic, binary decoding and
bounds, Result/Option failure flow, nominal identity, HashMap equality/hash
semantics, and exact output in an isolated Go control; compare generated Able,
semantic Go, and public Go with repeated verifier-backed measurements; and
admit a third row only through an existing safe amplified workload whose
sampled helper cost is material. Do not change compiler/runtime code unless
three unlike semantics-aligned applications clear the gate.

Why it matters: this can either promote checked-arithmetic code shape into a
general primitive-lowering candidate with defensible breadth or close that
route without weakening overflow semantics. Both outcomes keep the compiled
native-Go goal honest and prevent a Telemetry- or container-specific fast
path.
