# Module re-exports and declaration identity

Date: 2026-10-25 (local session date)
Status: partial v12; full language and native speed acceptance remain open.

## Public namespaces and lexical environments

Spec 13.4 requires re-exports to preserve the original declaration. The JVM
compiler now accepts repeated/selective/wildcard imports of the same alias,
generic template, nominal type, union, function group, named implementation or
module storage. A different declaration under the same local name remains a
collision. A renamed function remains available through further re-exports;
its original function name no longer prevents wildcard publication.

Each compiled package retains its lexical environment and a separate public
namespace view. Source wildcard exports can publish a dependency without
importing that dependency's names into the exporter's function bodies. The
public view shares the original declarations, template homes, method bindings,
constraint dictionaries and module storage. It does not emit another function
body, allocate another nominal type or rerun an initializer. Its dependency
graph preserves visibility of public implementations through the re-exporter.
Selective imports, wildcard imports, qualified calls and qualified callable
values consume the same public view. Named exports validate that their binding
exists and is public.

Ambient runtime error layouts and the fallback IteratorEnd sentinel are language
context, rather than declarations made by every package. They no longer leak
through package wildcard imports and conflict with real source declarations.
Existing ambient Error export tracking remains in place. This does not establish
complete canonical stdlib/native-error identity or native-array outcome parity.

No named collection or benchmark-specific lowering was introduced. The parser,
canonical AST, full spec, canonical stdlib and selected package cache are
unchanged. Local imports, first-class namespace values beyond tested callable
members, all cross-kind collisions and the entire module visibility contract
still need complete normative coverage.

## Shared reference corrections

The Go static import path previously rejected the same named implementation
when reached through a second import. It now recognizes the original declaration
identity, including pointer/value namespace wrappers. Different declarations
retain the existing collision diagnostic and private implementations remain
inaccessible. Both interpreter modes share this import path.

The common runtime function merger previously appended the same function again
through each re-export, producing spurious overload ambiguity. It now deduplicates
by function value identity while retaining source order. Distinct closures remain
distinct even when they share the same AST declaration. Existing overload and
named implementation collision tests remain enabled.

Shared fixture 13_12 exercises diamond and repeated imports, generic and concrete
aliases/types/unions, renamed overloads and callable values, dictionaries,
wildcard source exports without local imports, shared mutation, qualified module
values and a single initializer. Both checked Go modes and the JVM produce the
expected output.

A stronger JVM variant changes an imported generic type annotation to
`bundle.Box i32`. The JVM passes; the Go reference leaves that typed binding
undefined and later reports `Undefined variable 'second'`. The unsuccessful
probe remains archived separately. A later unchecked bytecode probe exposed a
nil-slot panic when that failed binding was read. The VM now reports the undefined
name instead, matching the tree walker. A regression uses a genuinely different
nominal value so it does not assert that a valid qualified annotation should fail.
The old bytecode executable, panic, exact source and corrected diagnostics remain
archived. The shared fixture uses the unqualified
imported type instead. This is a reference limitation, not full parity.

## Correctness checks

Repeated JVM corpus: 195/325, requiring three independent executions per pass.
All preceding 324 fixture inputs and 194 passes remain unchanged. Remaining:
106 compile failures, four output mismatches, ten diagnostics and ten setup
cases unverified. Several old import conflicts now reach later unsupported
operations; they remain compile failures. All 227 numbered spec headings need
normative review. The indexed-assignment result decision remains pending.

JVM short checks pass in 39.071s. Pre-guard full Go commands pass in 90.088s
and 79.402s; final post-guard commands pass in 90.044s and 91.342s, with the
negative regression also checked separately. Strict final-fixture checks pass
in both modes. The full
runtime package, disabled-remainder control (34.541s) and vet pass. The root
wrapper validates 325 seeded entries,
then fails its existing evidence-ledger assertion. Earlier broad-package
admission failures remain recorded and are not weakened.

Compiler: /var/tmp/ablegraal-v12-reexports-final.
SHA-256: e076ecb55c06cf2a814ed74b3e193868f2706126e3430f671573b433c6e8cde0.
Snapshot: /var/tmp/able-graal-reexports-final-source.
Evidence prefix: v12/docs/perf-baselines/2026-10-25-graal-reexports-.

## Performance comparison and reproducibility

The module_reexports workload dynamically compiles a source module that imports
a diamond re-exported nominal type, factory, generic identity helper, reader and
mutator. Shared mutation and alias reads remain observable. Its independent
checksum is n*n. The native Go control permits all concrete/generic calls to
inline and its carrier allocation does not escape. Seven-count JVM and native
preflights cover 0, 1, 2, 5, 17, 128 and 1,000,000. The preceding compiler rejects
the exact workload under the same module roots.

The benchmark runner accepts repeatable --able-source-root arguments, records
the module input hashes and forwards the roots to initial and dynamic
compilation. All thirty preceding native controls keep their frozen sources.
The new row uses the new native control. Warmup, source installation, process
launch and timed execution remain separate.

The first module-root probe supplied the parent of the manifest root and could
not find the package; its failed result remains. A bytecode-comparison attempt
placed this importing entry beside unrelated workload sources, which the loader
correctly combined into one package and rejected for duplicate declarations.
That script/log are retained. The importing comparison/profile entry now has
its own directory. The exact JVM/native preflights, corrected comparison and
original required checks finish before primary timing; no failed timing attempt
is substituted for a result. The later failed-binding guard changes only the Go
reference VM. Its final focused/full checks run after timing, and an independent
JVM compiler rebuild remains byte-identical to the measured artifact.

Five alternating cohorts use fifty warmups and ten samples. All 30,750 warmup
and 6,150 timed checksums match. Validation markers and seven-count preflights
precede primary timing; no competing build, test, corpus run or benchmark
overlaps it. Twelve diagnostic traces have no Able compilation/inlining events
in timed samples; no first sample exceeds three times its later median. No
sample is filtered. The checked control disables only the existing positive
constant-remainder optimization.

15/31 meet 1.02 native Go time. Sixteen miss:

| Workload | Current / native Go |
| --- | ---: |
| array | 1.595254 |
| text_array | 1.151523 |
| wide_array | 1.572654 |
| float_arithmetic | 1.396037 |
| wide_text_array | 1.360005 |
| spawn_handoff | 1.168201 |
| ufcs_pattern | 1.481306 |
| union_payload | 1.049512 |
| function_overloads | 1.738532 |
| generator_linear | 1.295234 |
| union_interfaces | 1.541095 |
| named_implementations | 1.885235 |
| operator_protocols | 1.199323 |
| inherited_implementations | 1.817276 |
| index_protocols | 1.345938 |
| module_reexports | 1.036515 |

The preceding-JVM ratios above 1.02 remain: wide_text_array 1.023817 and
union_interfaces 1.020168. Eighteen of thirty old Program images are identical.
These measurements do not establish a causal performance regression or erase
one. The new path misses the gate despite native inlining; JVM allocation data
is unavailable in this harness, so the native no-escape result does not prove
zero JVM allocations. No universal native speed or representative application
parity is established.

## Next work

Complete remaining contextual/generic and module namespace paths, canonical
kernel/stdlib coverage and dynamic ABI types. Resolve indexed assignment results
across the spec, checker and every runtime before implementing its remaining
value/compound contexts. Profile measured checked arithmetic, loop and allocation
costs using the retained workload and class/JIT evidence. Full v12 and every
representative workload at 1.02 remain the completion requirements.
