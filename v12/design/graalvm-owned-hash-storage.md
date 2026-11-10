# Owned hash storage and exposed handles

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain unmet.

## Storage lifetime at the kernel boundary

A fresh canonical hash new/capacity/clone operation consumed directly by a
single canonical HashMapHandle field can now keep its Data owned by the nominal
wrapper. Map literals (6.1.9) use the same path through ordinary helpers.
Selection uses the resolved kernel operation and canonical field annotation;
it never selects a nominal type by name. An unrelated wrapper is tested.
Other constructions keep the registered integer route. Nominal layouts,
methods, specialization and capability selection stay shared.

An unexposed table has an internal zero token and a strong cached Data reference.
It has no STORE root. Source field reads materialize a distinct nonzero identity
and publish storage in STORE. Aliases retain identity; independent allocations
and clones have distinct exposed handles. Raw integer constructors still return
registered nonzero handles. Kernel operations snapshot handle/Data before later
arguments; exposure during an argument or Hash callback cannot invalidate that
snapshot. Raw zero without owned Data remains invalid. Allocation ID order is
an implementation detail, not a numeric promise in the language contract.

Shared nominal field helpers cover ordinary reads, destructuring, match fields,
functional copies, plain assignment and compound updates. Every source field
write invalidates cached Data, including zero before exposure. The resolver
writes only when the cache reference changes. Clone copies stored hashes,
operations and payloads without rerunning Hash/Eq. Empty storage shares a
zero-length Entry array and allocates private storage when growing. Unexposed
storage can be reclaimed with its wrappers. Exposed integer identities still
retain process-long roots; their reclamation remains open.

## Publication and source synchronization

Data exposes identity under its monitor with a volatile published ID; STORE
insertion precedes publication. The generated public integer field is volatile,
also in the registered-storage control. Concurrent read-only source access
observes one untorn nonzero identity. The hidden cache is an ordinary reference:
source synchronization publishes the wrapper and initial Data; concurrent misses
resolve the same handle through STORE and may repeat that lookup. See the
synchronization, final-field and atomic-reference rules in
[JLS 17](https://docs.oracle.com/javase/specs/jls/se25/html/jls-17.html).

Bookkeeping does not make source data races valid or require exclusive ownership
across tasks. Able 12.1.1 still requires synchronization for shared mutation.
Snapshot/resolution precede guest key/value arguments, so a later synchronized
guest mutation cannot have its invalidation overwritten by a delayed cache fill.

A pilot with public handle and hidden cache both volatile measured the map row
at 3.231059x Go. The extra volatility defeated the intended fast path.
The cache volatility was removed while retaining ID/handle publication and
concurrent-reader tests. Pilot6, including empty-array sharing, retained
1.023834x Go with cohort ratios 1.075079, 0.995154 and 0.999977. These diagnostics
do not replace the primary gate. Failed combined pilot2 found a harness bug:
imported workloads loaded sibling main files. Each entry now has a separate
directory; source text, native references and timed work remain unchanged.

## Correctness and verification

Match subjects are scanned before their type is inferred. A struct construction
inside a call in a subject previously failed before emission; a focused test
checks exactly-once evaluation. This fixes the existing custom Hash/Eq fixture
without changing its source or expectation.

The Go checker now resolves the map literal declaration and retains substituted
nominal field metadata. Its fabricated name/argument tuple rejected public
handle access that both reference runtimes already executed. The general helper
handles aliases and positional fields; a swapped-parameter alias test verifies
it on an unrelated nominal type. Initial failed strict probes and corrected
probes are retained. No grammar, AST, normative spec, kernel, canonical stdlib
or selected-cache source changed.

Two strict shared fixtures cover handle escape/mutation/copies and handles from
dynamic definitions. Both Go modes pass, along with both full Go interpreter
suites (98.996s tree, 90.438s bytecode), the
typechecker suite and vet. JVM short, checked-remainder and registered-storage
control suites pass. Individual tests stay below a minute.

Registry oracles verify 10,000 direct runtime and 10,000 generated unexposed
allocations add zero roots; exposure adds one root, raw lookup works, clones are
independent and 16 concurrent readers observe one identity. Assertions do not
depend on GC timing and do not imply zero allocation.

Repeated corpora: 240/355 selected and
276/355 frozen/corrected canonical. All 353 preceding
fixture inputs and passing statuses remain. One old plus two new fixtures pass.
Selected failures: 89 compile errors, six output mismatches, ten unverified
diagnostics and ten unverified setup cases. Canonical failures: 54 compile
errors, five mismatches and the same 20 unverified cases. All 227 headings still
need normative coverage review. The root wrapper validates 355 seeded entries,
then retains its existing evidence-ledger failure before the Go suites.

## Warmed performance

All 39 preceding native controls and Able/module inputs remain frozen. String
retains its exact earlier canonical stdlib/kernel inputs. Every row compares
native Go, the preceding JVM compiler, current and a control disabling only
positive constant remainder masking. Hash/map additionally compare a control
disabling only owned allocation fusion, retaining read/write/cache/publication
corrections. Production and both controls rebuild byte-for-byte; production
also matches with the default Go cache.

Five alternating cohorts use 50 excluded warmups and ten timed samples. All
39,500 warmup and 7,900 timed checksums match. The gate uses every sample's
arithmetic mean. No samples/misses/regressions are filtered. JVM virtual-thread
allocation counters still report -1; no zero-allocation or complete GC-cost
claim is made. Compilation/installation lies outside the warmed ratio and is
retained separately. Required checks complete before timing; isolation.json
records their hashes and completion timestamps.

| Workload | Current / Go | Baseline / Go | Registered / Go | Current cohort ratio range |
| --- | ---: | ---: | ---: | ---: |
| hash_kernel | 0.257114 | 0.271369 | 0.287202 | 0.255771–0.257681 |
| map_literal | 1.000824 | 1.405141 | 1.410367 | 0.952004–1.037377 |

17/39 meet 1.02; 22 miss. Map is 1.000824x Go and hash
0.257114x Go. Near-boundary ratios do not establish application parity.
The 37 other Program.class images are identical to the preceding compiler.
All class hashes are recorded; 11 selected programs reproduce five times.
Twenty diagnostic inlining traces contain no Able compilation/inlining events
during timed samples; 0 primary
first-sample jumps above three times the subsequent median remain in the record.

Current/Go misses:

- array: 1.642005x.
- text_array: 1.156806x.
- wide_array: 1.559890x.
- float_arithmetic: 1.432763x.
- wide_text_array: 1.328758x.
- spawn_handoff: 1.179395x.
- ufcs_pattern: 1.487321x.
- union_payload: 1.028242x.
- function_overloads: 1.711263x.
- generator_linear: 1.297096x.
- union_interfaces: 1.525487x.
- named_implementations: 1.891924x.
- operator_protocols: 1.188759x.
- inherited_implementations: 1.841454x.
- index_protocols: 1.284153x.
- module_reexports: 1.036514x.
- generic_result_context: 1.582792x.
- outcome_unions: 1.607068x.
- method_result_context: 1.568661x.
- primitive_string_source: 4.207164x.
- generic_default_constraints: 1.592691x.
- generic_static_factories: 1.515910x.

Raw current/preceding-JVM ratios above 1.02 (including unchanged Program.class images):

- array: 1.021140x.
- spawn_roundtrip: 1.118224x.
- primitive_string_source: 1.169887x.

The String A/B miss is driven by current cohort 2: its mean is 4.368ms,
while the other four current means are 2.405–2.459ms. Its last five warmups
are already slow, so this is not a first-sample transient. The cause remains
unresolved; no samples were replaced. See ab-review.json for all three A/B misses.

Compiler: `/var/tmp/ablegraal-v12-owned-hash-final`
SHA-256: `a35967c7e579b07608c4ef7639317aded2007ed839b2b4ac1c70147879c4c493`
Source snapshot: `/var/tmp/able-graal-owned-hash-final-source`
Evidence: `v12/docs/perf-baselines/2026-10-26-graal-owned-hash-`

## Resume from this checkpoint

Keep preceding evidence, binaries and dependency snapshots immutable. Preserve
handle mutation/publication, callback and dynamic-import tests. Raw integer
handle lifetime needs a cross-runtime design; owned wrappers address only
unexposed storage retention.

Complete explicit #<K,V>{...} grammar/AST/runtime support, iterator-only custom
map spreads, local/backward inference, nominal capability capture and broader
pattern/outcome composition. PersistentMap Hash evidence, PersistentQueue member
resolution and List.concat factory contexts still fail. Finish scheduler/host/IO,
extern interop and the general dynamic value ABI. Address every measured miss
with generated-code/inlining evidence and frozen controls. Full v12 and the
requested native-speed goal remain unmet.
