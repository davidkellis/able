# Array iteration protocol: complete pipe versus native Go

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

Exact evidence: `/var/tmp/able-graal-array-iteration-hqkdbleu/qualification-pipe8`; selected source `/var/tmp/able-graal-array-iteration-hqkdbleu/source8.json`.
