# Hash kernel bridges and shared generic contexts

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain open.

## Kernel boundary and nominal translation

The `__able_hash_map_*` extern family now lowers through an explicit host ABI:
new, capacity, lookup, insertion, removal, contains, size, clear, traversal and
clone. Ordinary HashMap source and every other nominal type retain shared
layout, alias, function, method and interface translation. No compiler branch
selects a nominal container by its spelling. Raw erased lookups still need a
typed result context; normal typed kernel wrappers supply it.

The public ABI remains an i64 handle. Dynamic child classloaders share the parent
HashStorage class family, allowing handles to survive runtime definitions and
redefinitions. The process-wide registry retains storage for the process lifetime.
This is an unresolved lifetime cost; allocation-heavy application parity is not
established. Cross-loader nominal payload identity and a general typed dynamic
ABI remain separate work.

Primitive key hashes follow canonical FNV-1a input encoding: fixed-width
big-endian integers, bool bytes, 32-bit chars, UTF-8 strings and high/low wide
integer halves. Floating keys raise the existing missing-Hash language error.
Nominal adapters call actual Hash and Eq interface slots, ignoring same-named
inherent methods. Captured dictionaries take priority. Otherwise the kernel
selects public key capabilities in their defining scopes through the shared
selector. Ordinary source visibility remains unchanged. Private implementations
need a captured proof; no unrestricted private-method fallback was introduced.
Missing Eq is reported when equality is actually required, preserving the first
insertion behavior of the reference kernel.

An independent Java oracle checks 18,002 primitive encodings plus collisions,
callback dispatch counts, clone behavior, value identity, cursor updates, larger
tables, removals, clear and reuse. Clone copies stored hashes and payloads without
calling Hash or Eq again. Traversal retains the original backing array and length
and reads live entry values, matching the Go kernel's range-header behavior in
the tested mutation cases. General mutation during traversal remains to audit.

## Validated optimizations

A field annotated with the exact canonical kernel HashMapHandle alias can gain
an internal cached Data reference through the shared layout emitter. User aliases
with the same name and generic parameters shadowing that name do not qualify;
the resolved field must also be signed i64. The source-visible field stays i64.
Cache use validates the integer identity, preserving public handle mutation,
functional updates and aliases. Raw integer handles use the registry.

An operation evaluates its receiver once and snapshots the integer/cache before
later key/value arguments. Cache resolution cannot throw. An invalid handle
raises only after argument evaluation. A dedicated prescanned long slot protects
the snapshot from nested arithmetic scratch usage. Tests cover changed handles,
invalid handles, nested Euclidean division, field alias identity and shadowing.

Numeric entry payloads use unboxed fields; reference payloads retain references.
Boundary lookup/traversal materializes typed values. Clone preserves floating
negative-zero bits, wide words and reference identity. This does not establish
zero allocation; JVM virtual-thread allocation counters return unavailable.

Tables with at most eight entries scan stored hashes linearly before equality.
The ninth insertion builds a bucket index from stored hashes without redispatch.
Every ordinary lookup still computes its key hash; no purity assumption skips
custom Hash/Eq side effects. Larger tables, indexed removal and clear/reuse pass
the oracle. The diagnostic hash-naive compiler disables caching, unboxed payloads
and small-table scanning together while retaining all semantic fixes.

## General compiler fixes

Copied generic definition values retain exact template identity and arity.
Exported aliases such as the stdlib's copied kernel factory and local copies can
infer or explicitly supply owner arguments. Unrelated same-named definitions do
not substitute their owner. The same registry covers structs and unions.

Interface header/where constraint names resolve in their declaration package;
caller argument types and dictionaries discharge those obligations in caller
context. This unblocks the canonical Map header without importing its Hash name
at every use site. A negative test has otherwise-valid signatures, isolating the
missing capability obligation. This is not complete inference for every generic
interface or implementation shape.

Plain field reassignment scans/emits the RHS under the declared field type using
the common contextual emitter. RHS-before-receiver evaluation remains intact.
This handles Array.new and callback assignments in the canonical regex scanner.
Explicit incompatible array element types are still rejected.

## Coverage and reference differences

Seven new shared fixtures pass strict checks in both Go modes: copied factories,
interface header scope, field reassignment contexts, hash values, custom keys,
invalid-key errors and dynamic handle sharing. All preceding 343 fixture inputs
and passes are unchanged. Repeated selected-cache corpus: 226/350, 98 compile
errors, six output mismatches, ten diagnostic and ten setup cases unverified.
Frozen canonical stdlib/current kernel: 262/350, 63 compile errors, five output
mismatches, ten diagnostic and ten setup cases unverified. The canonical axis
adds 23 preceding fixture passes plus all seven new fixtures, including regex
named captures, scanners and much of the existing regex corpus. All 227 numbered
spec headings still require a complete normative implementation audit.

The exact reference probes remain archived under
/var/tmp/able-graal-hash-kernel-reference-probe. Both Go runtimes fail the stronger
captured-private-Hash proof case; JVM coverage retains it. An invalid raw handle
escapes the Go kernel's rescuable language-error path, so the shared fixture tests
a typed f64 missing-Hash error while the JVM test also checks invalid handles.
Shared field-context coverage explicitly imports Array and suffixes a narrow
literal to avoid existing Go checker/runtime limitations; the stronger unsuffixed
JVM test remains. Dynamic shared fixtures explicitly import raw hooks to satisfy
the Go checker; stronger JVM dynamic probes remain unchanged.

No normative spec, canonical external stdlib, selected cache or kernel source
changed. Both active kernel copies match the preceding checkpoint. Frozen old
stdlib/kernel snapshots and all previous evidence remain immutable. Indexed
assignment result policy and the other pending language decisions remain open.

JVM short suite: ok  	able/interpreter-go/cmd/ablegraal	44.423s.
Disabled-remainder control: ok  	able/interpreter-go/cmd/ablegraal	43.929s.
Hash-naive control: ok  	able/interpreter-go/cmd/ablegraal	40.099s.
Full Go bytecode suite passes in 89.265s. The initial loaded Go
tree run hit the existing one-second await timeout. Five isolated repetitions
then passed, followed by a successful full tree suite in 80.688s.
Both attempts and their logs are retained; no timeout code changed. Strict new
fixtures and final vet pass. The root wrapper validates 350 seeded entries then
fails its existing evidence-ledger assertion before Go suites. No gate weakened.

## Warmed performance and provenance

Five alternating cohorts, fifty excluded warmups and ten timed samples. All
38,000 warmup and 7,600 timed checksums match. All 37 preceding native controls,
Able workload inputs and Program.class images are unchanged. Changes in those
rows therefore do not demonstrate new hot-path optimization. The String row
retains its exact frozen canonical stdlib and preceding kernel sources. Every
required check finishes before primary timing and every raw sample is retained.

The new hash_kernel row dynamically compiles raw kernel calls using a shared
aliased map, mutation, removal, traversal and sparse cloning. Its native control
uses ordinary builtin Go maps with the equivalent body directly in the timed
loop. Seven counts from zero through 10,000 pass on both implementations; the
preceding JVM cannot compile it. Current/Go: 0.276022114. Current/hash-naive:
0.061173975. This single small-map workload does not establish general HashMap
or application parity, especially for allocation-heavy handle lifetimes.

16/38 meet 1.02; 22 miss. All misses and current/previous-JVM ratios
above 1.02 remain below and in raw reports. Diagnostic inlining logs are separate
from primary timings. 19 traces show no Able compilation events in the
timed phase. There are 0 first-sample discontinuities above three times
the later median. Allocation counters on the virtual JVM thread are unavailable.

Production and independent project/default-cache builds match. Both controls
rebuild independently. Five compilations of each of ten programs produce one
Program.class image per program. The prelinear build, small-table pilot,
constant-argument binding probe and earlier failure logs remain diagnostic only.
Binding the outer count argument showed no material gain in the three-row probe;
no speculative value-profiler optimization was committed. Early JVM suite
failures exposed the runtime-cache class allowlist; the exact HashStorage family
is now allowed and all eight required helper classes are validated.

Compiler: /var/tmp/ablegraal-v12-hash-kernel-final3
SHA-256: 13b0635558451c671c7ae6f350123002b46ef31a2a12137898a06dc88a1f41ab
Source snapshot: /var/tmp/able-graal-hash-kernel-final-source
Evidence prefix: v12/docs/perf-baselines/2026-10-26-graal-hash-kernel-
Final capture audit: ../docs/perf-baselines/2026-10-26-graal-hash-kernel-final-audit.json

Current/Go misses:
```json
{
  "array": 1.6298188044112902,
  "text_array": 1.1446159871337633,
  "wide_array": 1.5717878413120407,
  "float_arithmetic": 1.4041023447109098,
  "wide_text_array": 1.3228029550276688,
  "spawn_handoff": 1.1770089908910857,
  "ufcs_pattern": 1.4721337458213042,
  "union_payload": 1.0608701614759255,
  "function_overloads": 1.7549113134002332,
  "generator_linear": 1.3267301307064974,
  "union_interfaces": 1.448868341167821,
  "named_implementations": 1.8924287889554496,
  "operator_protocols": 1.2060165829545755,
  "inherited_implementations": 1.8205578138423273,
  "index_protocols": 1.3180318240157236,
  "module_reexports": 1.1448527551037575,
  "generic_result_context": 1.5719789151358108,
  "outcome_unions": 1.5989097555407452,
  "method_result_context": 1.5704524482266822,
  "primitive_string_source": 3.5958259655067275,
  "generic_default_constraints": 1.580538863258142,
  "generic_static_factories": 1.5277590041170157
}
```

Current/preceding-JVM ratios above 1.02:
```json
{
  "spawn_yield": 1.0353765293760866,
  "generator_callback": 1.0283723946889083
}
```

## Next work and process

Complete backward inference through arbitrary calls and later local assignments:
List.concat's reversed := List.empty() and untyped HashMap.new followed by set
remain blocked. Implement map-literal AST lowering through a syntax/kernel
boundary and shared nominal translation, without named-container fast paths.
BitSet/Heap still reach an Array.get propagation failure; frozen canonical source
must stay unchanged while any correction gets a new explicit dependency axis.
Finish general outcome/interface contexts, raw erased return contexts, host/IO,
externs, wider dynamic ABI and the full normative spec inventory. Design handle
ownership/lifetime across runtimes before claiming allocation-heavy application
parity. Profile all remaining arithmetic, allocation and dispatch misses without
removing observable checks or weakening equivalent native controls.

Discover filenames with rg before reading, bound tool output, validate runtime
cache allowlists and overlay paths, preserve previous control binaries, prescan
compiler scratch slots and freeze completed checks before timing. Prepare the
capture/audit scripts before snapshotting and verify both live and archived
bytes. Do not edit captured sources until that audit completes.
