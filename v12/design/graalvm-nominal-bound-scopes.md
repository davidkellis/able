# Nominal declaration bounds and caller scope

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain unmet.

## Grammar and canonical AST

The struct grammar recognized a trailing `where` clause but did not label it
`where_clause`. The shared mapper requested that field and silently received
nil. Inline bounds survived; trailing struct bounds disappeared before all
source-consuming runtimes could enforce them. The grammar now labels the existing
child. No AST schema change or new language syntax is introduced.

The new grammar corpus covers named/positional structs, inline/trailing clauses
and dependent interface arguments. All 37 grammar parses pass before mapping
verification. The parser test checks ordered canonical bounds, dependent argument
identity and source spans. Generated parser assets were regenerated, and both
local/default Go caches were forced to relink C.

A new AST fixture retains the clause in module.json. A new exec fixture checks
trailing/inline bounds, generic construction, alias annotations and method calls.
Both pass strict checking and evaluation in both Go modes. Focused source tests
prove that both runtimes reject missing bounds even with the checker disabled.
The Go reference enforcement already existed; it now receives the missing AST data.

## Declaration names and caller evidence

Generic struct constraints resolve interface names in the declaration's type
environment, using concrete argument substitutions for dependent bounds. Their
conformance checks use the caller's visible implementations and captured evidence.
The shared declaration helper also serves interface headers and aliases.

Struct instantiation validates arguments before switching to the defining package
or returning a cached layout. Static generic factories and receiver pattern
matching preserve caller implementation visibility while resolving declaration
spelling. Alias expansion preserves that same distinction. Tests shadow interface
names in the consumer, use caller-defined implementations through imported bounds,
and cover bounded aliases and ordinary factory/method calls.

Cached layout existence is not a conformance proof for a fresh construction.
A producer's private implementation cannot authorize a consumer's new literal,
alias annotation or assignment under an inferred expected type. These negative
cases remain tested. No package-wide private fallback or mutation of cached field
dictionaries supplies evidence.

## Contextual construction and dependent bounds

An expected nominal type now contextualizes constructor fields while actual fields
still participate in argument inference and bound validation. Compatible exact
types retain existing evidence; contextual interface/union carriers and phantom
parameters retain their expected types. Functional updates reuse the source's
established nominal instantiation and leave source/override checking to the
ordinary update path. An initial change rejected valid copies by requiring every
field again; the existing owned-map copy test caught it and passes after correction.
No container name or benchmark selects this rule.

Nondependent bounds remain checked during declaration processing. Dependent bounds
such as `A: Relates B` defer interface application until concrete arguments exist,
while declaration parameter/head names are checked. Tests accept a key implementing
`Relates i64` with an i64 argument and reject its pairing with bool.
This does not establish complete validation of every unused dependent declaration,
alias, recursive proof graph, or generic function bound.

## Limits retained as failures

The stronger cross-package field test still fails for `self.value.score()` inside
a constrained generic method: the concrete field carrier loses the type parameter's
dictionary. Its exact source overlay and failed probe remain in the evidence.
PersistentMap still loses Hash evidence in hash_key; the direct collection probes
remain failures. PersistentQueue and List.concat contexts remain open.

Do not solve this by attaching the first caller's private dictionary to a global
nominal layout: later callers can select different private implementations.
The next change needs field/receiver evidence derived from the active generic
bindings and tests for privacy, re-exports, aliases and repeated specializations.

The Go reference still reports Undefined variable BoundAlias when the alias is
used as a static factory value. That failed source is retained. The shared exec
fixture uses the bounded alias as an annotation; the stronger JVM test still calls
imported bounded aliases directly. General nominal capability capture and dynamic
value/type ABI remain incomplete.

## Verification and immutable inputs

Three-run corpora: **243/358 selected; 279/358 frozen/corrected canonical**.
All 357 preceding fixture inputs and passing statuses remain. Selected failures:
89 compile errors, six output mismatches, ten unverified diagnostics and ten
unverified setup cases. Canonical failures: 54 compile errors, five mismatches
and the same 20 unverified cases. All 227 headings still require normative review.

Both full Go interpreter suites pass (89.269s tree, 82.165s bytecode).
Frontend/parser/AST/checker checks, JVM short and checked-remainder suites, and vet
pass. The new fixture executes through the native Go compiler with fallbacks
disabled; that additional check runs after timing. The root wrapper validates
358 seeded entries, then retains its existing evidence-ledger failure before Go
suites. Its final rerun is also retained. New individual tests stay below one minute.

The normative v12 spec remains unchanged (SHA-256
`d0b3be60690c8cbacde3ee00cb7707bdb0110f468efa968e418aee737c3e1b67`).
Both kernel copies, selected cached stdlib and frozen/corrected canonical inputs
remain unchanged. Pending assignment and other language decisions remain pending.

## Warmed performance

All 39 native controls and Able/module inputs remain frozen. Static and dynamically
installed class images are identical to the preceding typed-map compiler on all
39 workloads. This phase changes validation, so timing variation does not establish
a runtime optimization. Each row measures native Go, the preceding JVM, current and
a control disabling only positive constant remainder masking. A separate explicit
map spelling comparison uses the same native map algorithm, adding no application
row. All compiler variants reproduce byte-for-byte, including the default-cache
production rebuild.

Required pre-timing checks finish before the isolated measurement gate. Five
alternating cohorts use 50 excluded warmups and ten timed samples. All
**40,000 warmup and 8,000 timed checksums** match. Every sample and miss is retained.
Compilation/installation and warmup records remain separate. Virtual-thread
allocation counters report -1; this does not prove zero allocation or complete GC
costs. Twenty-one diagnostic traces have no Able compilation/inlining events
during timed samples; the audit retains
0 first-sample jumps above three
times the subsequent median without removing samples.

| Workload | Current / Go | Checked / Go | Current cohort / Go range |
| --- | ---: | ---: | ---: |
| hash_kernel | 0.231591 | 0.236582 | 0.226821–0.233935 |
| map_literal | 0.602515 | 0.602884 | 0.578895–0.616168 |
| map_literal_explicit | 0.612385 | 0.628063 | 0.594734–0.631306 |

**17/39** meet 1.02; **22** miss. Explicit spelling is 0.612385x Go
in its separate comparison. Representative application parity remains unproven.

Current/Go misses:

- array: 1.585095x Go.
- text_array: 1.167533x Go.
- wide_array: 1.565900x Go.
- float_arithmetic: 1.409376x Go.
- wide_text_array: 1.324820x Go.
- spawn_handoff: 1.168012x Go.
- ufcs_pattern: 1.503259x Go.
- union_payload: 1.020490x Go.
- function_overloads: 1.741419x Go.
- generator_linear: 1.347355x Go.
- union_interfaces: 1.461474x Go.
- named_implementations: 1.881512x Go.
- operator_protocols: 1.200238x Go.
- inherited_implementations: 1.803328x Go.
- index_protocols: 1.325009x Go.
- module_reexports: 1.026101x Go.
- generic_result_context: 1.581627x Go.
- outcome_unions: 1.629286x Go.
- method_result_context: 1.555566x Go.
- primitive_string_source: 3.626613x Go.
- generic_default_constraints: 1.582327x Go.
- generic_static_factories: 1.468374x Go.

Raw current/preceding-JVM mean ratios above 1.02:

- spawn_roundtrip: 1.060981x preceding JVM; cohort/Go range 0.001012–0.001458.

All process means and identities remain in ab-review.json. Identical class images
do not excuse misses or make raw regressions disappear.

Compiler: `/var/tmp/ablegraal-v12-nominal-bounds-final`
SHA-256: `995ba47309196e58f000600673185a954e3769a1b434555fbee3f9b796d27f98`
Source snapshot: `/var/tmp/able-graal-nominal-bounds-final-source`
Evidence: `v12/docs/perf-baselines/2026-10-26-graal-nominal-bounds-`

## Resume

Preserve prior checkpoints and every failed probe. Complete generic field/receiver
dictionary propagation through the shared nominal path, then retry canonical
collection failures. Finish iterator-only map spreads, broader inference/proof
graphs, propagation, scheduler, host/IO/extern services and dynamic value/type ABI.
Exposed integer handles retain process-long roots. Address every measured miss
with equivalent frozen native controls and generated-code/inlining evidence.
Full v12 and the requested universal native-speed goal remain unmet.

Parser field labels are part of the mapper contract. Test the AST and unchecked
runtime rejection, not only parse acceptance. Recheck cached contextual constructors
without removing valid copy semantics. Keep declaration spelling and caller proof
scope distinct through aliases, static factories and receiver matching.
