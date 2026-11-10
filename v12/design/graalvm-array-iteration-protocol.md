# Array iteration follows the selected protocol

The v12 `for` contract (§§8.2.2 and 14.1.2) applies to Array values as well as other Iterables. The compiler now resolves the actual source `iterator` method before choosing a native Array traversal. Both Go modes likewise resolve the selected iterator rather than bypassing it with a captured values slice. This uses the existing general iterator/loop/pattern/ensure machinery. No nominal container or application-specific lowering rule is introduced.

The canonical Array iterator captures the initial length and reads the Array's current backing on every step. Thus appending 3 to `[1,2]` inside the loop still visits two elements. Updating the second element to 9 after growth visits `1,9`. Rebinding the source variable does not redirect the held iterator. A more specific source implementation owns traversal and cleanup. Without a source implementation, the native kernel iterator retains its existing live-length behavior; the compiler and both Go modes agree with explicit native iterator calls.

A lazy Go Array must materialize backing before exposing `storage_handle` to source kernel code. Reading metadata alone can otherwise return zero and break a source iterator's `len()` call. The handle remains stable across repeated reads, and elements remain intact. This is the language Array/kernel boundary, not a nominal-type optimization.

## Related compiler blockers

Instantiating ordinary iterator defaults exposed residual match bindings whose surviving domain has several alternatives. Unguarded clauses now remove only fully covered alternatives; a final catch-all binds the conservative remaining union. Guarded clauses and partial literals do not remove complete types. Emission decodes ordinary union/Option/Result tags, retains actual payloads and aliases, and throws on excluded/invalid tags. Void's discard coercion is never used as evidence that an excluded alternative belongs to the residual. A nil residual explicitly casts its null carrier to Object before a local store, preventing an assembler stack-kind panic.

Pure-void generators use a first-class Unit carrier but must bind the ordinary source `Iterator void` declaration identity. The bridge corrects that identity without changing propagation, returned-failure handling, exception handling or general void-union coercion policy. Mixed nil/void/bool/Error elements remain transparent values.

## Validation and evidence

Array `for` now uses the selected iterator and its cleanup protocol. Canonical
iteration snapshots length, reads current backing after growth, evaluates the
source once and keeps the held Array across rebinding. Specific implementations
control traversal. The native fallback keeps its actual live iterator behavior.
Both Go modes now resolve the same protocol, initialize lazy backing before
exposing a kernel handle, and distinguish binding success from Error-valued
elements. General residual matches retain every surviving union alternative,
including nil, void, false and Error payloads. Void generators bind the ordinary
source interface identity while retaining captured evidence. Assignment results,
propagation, returned-vs-raised failure behavior and Future contracts stay intact.
Inherited paths to the same parent function collapse after ordinary specificity;
independent method implementations remain ambiguous.
General tasks continue to use JVM virtual threads.

The directly timed final-source8 complete 65536-byte pipe application averages
185732.809 ns versus 108263.534 ns for independently written
standalone native Go: 1.715562x. The universal <=1.02x limit remains unqualified.
All five cohorts and normal host activity remain. The five measured JVM windows
have active regular level4 JVMCI guest entries; JIT-clean status is
True. All 1600500 recorded warmup
and 40000 measured checksums pass. Initial warmup, installation and launch
stay excluded and separately recorded. Every class and resource in the final
measured JAR is pinned. No earlier performance qualification transfers.

The earlier paired source6 trial remains separate: 1.666134x native Go with a
7.92% higher mean than its paired preceding compiler, but its descriptive paired
interval [0.990301, 1.172770] spans no change. Source8 regenerates 628 identical
class payloads after only embedded compiler-path normalization, but three
metadata resources differ. That class comparison does not justify full-artifact
timing transfer; the final JAR is measured directly instead. Channel controls
also change Program and add three union classes; old channel timings retain
their old artifact scopes.

Source8 reruns all affected JVM checks. Reference-runtime, checker, parser, stdlib
and fixture inputs are byte-identical to source7, so its completed Go and AST
validation retains its scope (reference-input-identity8.json).

Final source8 passes 499 selected JVM roots/655 subtests and
462 Go roots/91 subtests, without fresh skips. Maximum roots
are 52.84s and 7.05s. Another 106 applicable
Go-compiler parity cases pass in 18 bounded invocations; the two inherited skipped
semantic controls remain explicit. All 549 strict exec fixtures pass in each Go
mode and each official harness (2196 explicit passes); 183 AST fixtures per mode
pass with the existing warn policy explicitly selected. JVM compatibility is
530/549; all prior 548 source/oracle/status records stay unchanged. Nine raw
compile errors and ten default unverified diagnostics remain separate; all ten
exact strict diagnostics pass. Scoped vet, an identical compiler rebuild, 12
actual-checkout roots and the new fixture in both modes/harnesses pass. The
original wrapper retains the same three inherited evidence/admission failure
labels. This is affected-root coverage, not a fresh full repository unit suite or
exhaustive normative v12 acceptance.

All expensive work serializes through the original common runner: 3 GiB maximum,
2 GiB high, zero swap, 128 pids and 8 GiB host reserve. Across 199
pre-close reports, peak observed memory is 1.506 GiB;
no OOM is observed, and 11 scopes lack final event samples.
This census includes owned cleanup and excludes external publication/seal/audit.
Owned cache/tmp cleanup removes 4516974592 allocated bytes;
the separately observed immediate filesystem-free delta is
1577078784 bytes. All source snapshots,
compilers, raw checks/timing/JIT/JFR records and initial failures remain.

Next: complete normative and foreign/producer coverage, quantify actual iterator,
construction, host and polling costs before optimizing, and qualify representative
applications against native Go. Existing Go iterator adapters discard exceptions
raised by close; direct Array metadata writes are also still unsupported in Graal.
Cleanup-failure propagation and host-driver/snapshot round trips
remain separate work. Normal close invocation is covered. The legacy Go input
borrow marker still needs review/proof under section 16.2. General void-union
coercion, inferred/top-level propagation and nil/void Error implementations remain
unchosen. Full v12 and the universal performance gate are not established.

The optional Go AOT control builds the fixture, then fails at runtime resolving
Error.cause for Issue. Both Go interpreters and Graal pass the fixture.
See aot-fixture-probe8b.json; this is a functional control, not the speed baseline.
The initial probe8 attempt failed in harness setup (missing containing Go module);
the corrected probe8b tests the same generated output in the proper module.

The separately authorized shared Go build cache cleanup reduces its allocated
size by 143539773440 bytes. Its observed immediate filesystem-free
delta is 38512046080 bytes. Active cache users are checked
before running go clean -cache; module/source caches and retained evidence are outside this action.

The shared go clean -cache command reports directory not empty after removal
and leaves 2707456 allocated bytes; command exit 1 is retained.


Every test root uses a fresh process and a 59-second limit; fixture children use 50 seconds. Builds, tests, diagnostics and timing serialize through the original verified 3 GiB/zero-swap runner with an 8 GiB host reserve. Frozen v10/v11, archived stdlib and canonical external stdlib remain unchanged.

Retain failed intermediate checkpoints: the first new fixture exposed a union residual compile error; the initial emitter produced invalid dead-edge stack maps; a fallback test reached Graal's currently unsupported Array metadata-write path; the first Go fixture exposed a lazy zero handle and a pre-existing difference in display of concrete Error structs. The shared fixture explicitly prints the Error payload. No existing oracle is altered. Later checkpoints must be reported separately from these failures.

## Remaining work

Full normative v12 acceptance and the universal <=1.02x standalone native-Go elapsed-time target remain unestablished. Previous compiler scores do not transfer. General tasks continue to use JVM virtual threads. Broader producer/consumer, open/interface, foreign/redefinition and runtime-generated graphs still require coverage.

Direct Array metadata writes such as `array.length = 3` remain unsupported in Graal. The fallback growth test uses the existing kernel `push` operation; it does not establish metadata-write coverage or remove that gap.

Existing Go iterator adapters discard errors raised by `close`; the bytecode close helper also discards callable errors. Normal cleanup invocation on body failure is covered here, but cleanup-failure propagation and its host-driver/snapshot round trip remain separate work. Do not silently invent retry/closed-state semantics.

The legacy Go input borrow marker still needs removal/review or a proof under §16.2. General coercion into unions containing void, inferred/top-level propagation and whether nil/void can implement Error remain unchosen. The API correction to actual !void success does not settle those questions.

Next: use the final exact pipe artifact to quantify remaining traversal/call/profile, construction, polling and host costs. Preserve actual iterator selection, evaluation order, mutation visibility, cleanup, error identity and peer progress when optimizing. Existing scheduler budgets and biased sampling alone do not establish machine-code costs.

## Inherited callable identity regression

The complete source7 corpus exposes a new failure in the existing
08_01_bytecode_if_indexing fixture. Importing Enumerable exposes the canonical
Array iterator through both its parent and child dictionaries. The inherited
slot already reuses the parent function, but the candidate pool treats the two
paths as competing calls. Source8 collapses only the same nonnil function
signature pointer with matching parameter/return carriers, captured dictionary
evidence and Self-return convention, after ordinary specificity ranking.
Independent declarations, different functions and differing proofs stay
ambiguous. No interface-category priority or nominal-type exception is added.

Focused controls cover concrete calls, bound method values, implementation
order, the unchanged failed fixture and unrelated interface implementations
with identical source bodies. The last remain ambiguous. Source7's failed
corpus record remains separate. Source8 reruns the broader affected JVM
selection and complete corpus. Its only changes from source7 are three files
under cmd/ablegraal; source7's reference Go/AST/fixture validation is retained
with an explicit byte-for-byte relative-input identity proof.

## Diagnostic limits

The earlier source6 pipe JAR receives 80000 excluded warmup and 40000 profile calls
on a virtual root, with all 120000 results checked. This diagnostic recording
contains compilation/deoptimization events and is not timing qualification.
It contains 2197 execution and 3318 native samples; 2150 execution and 260 native
samples include the guest. Execution leaves include 1035 Futures.poll frames and
798 argument-profile frames at BCI 878. Poll callers include 905 at BCI 625,
84 at BCI 1040 and 46 in the source append helper at BCI 309. These are sampled
contexts, not poll operation counts or elapsed attribution. The budget remains
1024. Sampled allocation weights have high variance and may include accumulated
warmup allocation; they do not prove exact allocation costs, retained Union
allocation or native-code hoisting. The actual argument class has not been
captured/disassembled in this new recording. Preserve that distinction when
planning further optimization.

## Exact checkpoint and handoff

Workspace: `/var/tmp/able-graal-array-iteration-hqkdbleu`. Source8 pins 6081 inputs; 6079 match the actual repositories.
Selected and directly timed compiler8 SHA-256: `2cdf069bac2a543c5651aaf11b903c81e640479e67417f4ed84a8038a02c925d`. Earlier compiler6
class/metadata comparisons and its separate timing records remain retained. The final external audit
verifies all 37462 preceding sealed files unchanged.

Machine record: [validation](../docs/graal-array-iteration-protocol-2026-11-08.json).
Performance: [native-Go comparison](../docs/perf-baselines/2026-11-08-graal-array-iteration-protocol.md).
All new source/design files stay under 1000 lines. Existing long historical logs
retain their unrelated contents. Frozen and archived workspaces are untouched.
