# Future annotation contracts and cancellation completion

## Reproduced gaps

The checker represented spawn expressions as FutureType, while explicit Future T
annotations used an undeclared AppliedType base. Missing methods and incorrect
native calls could silently infer Unknown. A read-only overlay against the
unchanged W9 baseline reproduces seven missed-diagnostic cases after correcting
the initial alias parser setup. Baseline sources remain intact.

The Go Future cancel method also returned nil, despite section 12.2.3 and the
canonical external stdlib requiring void. Both reference execution modes produce
true,false,1,17,false,false,true for the new completion fixture. In particular,
the nil result enters an or handler and stops the helper at postfix !. The
corrected result is true,true,0,after,17,true,false,true. The JVM already returns
actual void; strict annotations now allow the complete program to reach it.

## Implementation

Register native runtime signatures on the builtin generic Future type in the
parent type scope, using the existing canonical FutureStatus union,
payload/FutureError value type and void cancellation result. Ordinary source
declarations can shadow the type; there is no global Future-name normalization.
The checker retains ordinary field, method and receiver-style free function
selection before consulting these fallback signatures. Existing generic
substitution supplies the payload type through annotations and aliases. Native
contracts use internal checker metadata, without changing the AST contract.
Known generic nominal members now report a missing-member diagnostic.
Undeclared native placeholder bases retain their prior unknown behavior; this
correction does not invent native helper signatures. Generic empty definitions
and the callback-array compatibility case have focused controls.
The earlier pending-handle helper capture behavior remains usable. Two checker
controls and a strict JVM control preserve an existing concrete free helper
whose name overlaps a native method. The initial interface-based draft rejected
that valid program and is withdrawn. The accepted metadata path changes no
previous annotated selection priority; the broader inferred/captured native/free
selection audit remains open.

The separate Able-to-Go compiler has an independent generated Future cancellation
helper in pkg/compiler/generator_render_runtime_future.go that still returns nil.
This increment changes the two Go reference interpreter modes and the shared
Graal frontend; it does not refresh or claim that AOT path. Align the generated
helper and add an executable native regression separately. Handwritten standalone
Go remains the performance reference throughout.

Both Go modes use the same native cancellation helper. Its pending and terminal
completion paths now return runtime.VoidValue, preserving cancellation/status
mechanics. The inferred checker contract also returns void. Canonical external
Future declarations already agree, so no stdlib source edit is required.

The initial stricter checker exposed incomplete primitive /% result metadata:
the declaration had quotient/remainder fields, but the operator built a separate
empty DivMod base. Canonical numeric stdlib preload then emitted four false
missing-member errors and skipped module evaluation. The preserved prior runtime
control passes. Source2 shares the complete generic builtin declaration between
the type environment and operator result, preserving substitution and integer
widths. It adds no named nominal/container-specific compiler lowering.

The new shared 12_35 fixture checks annotated/aliased pending handles, a bound
ordinary helper, Pending status before cancellation, repeated cancellation,
postfix continuation, skipped or handlers, resolved payload observation, actual
void completion and false/nil payload distinction. An unbuffered channel proves
capture does not observe a pending result. Its executor uses goroutines; the
strict JVM regression uses one virtual-thread carrier. Existing fixture sources
and oracles remain unchanged.

## Validation and isolation

Explicit Future T annotations and aliases now expose the canonical checked
status, value and cancel contracts while preserving existing ordinary method/free
function selection. Known missing
generic members and wrong argument/result types produce diagnostics. User type
shadows retain their own fields and methods. Both Go reference modes now return
actual void from cancel, including repeated/terminal cancellation, matching the
existing JVM and canonical stdlib contract. Successful cancellation continues
through postfix ! and skips or handlers. False/nil task payloads remain distinct.

The stricter missing-member checks exposed incomplete quotient/remainder type
metadata for the primitive /% operator. Its result now uses the same complete
generic DivMod declaration as the builtin; numeric stdlib preload and width checks
pass. No nominal/container-specific compiler lowering is added.

333 full checker roots pass (207 subtests), plus 263 selected fresh Go
interpreter roots (140 subtests) and 148 selected fresh JVM roots (136 subtests).
There are no skips; longest selected Go/JVM roots are 4.50s/23.22s.
All 541 strict shared fixtures pass in both Go modes and both execution/parity
harnesses (2164 explicit fixture passes). Fresh JVM compatibility is 522/541:
all 540 preceding sources/oracles/statuses are preserved; nine compile-error outcomes and
ten default diagnostic cases remain. Ten exact strict diagnostics, actual-checkout
unit/new-fixture smokes, scoped vet and byte-identical compiler rebuilds pass.
The required wrapper retains three inherited fingerprint/admission failures.

Unit, scoped-vet and complete Go fixture results use source4. Final source5
changes only two JSON catalog separators; every implementation, fixture program,
manifest, oracle and supplemental example byte is identical. Those scopes are
retained without reruns. Compiler5's identical rebuild, JVM corpus, ten strict
diagnostics, application controls and actual-checkout smokes are fresh.

All 1343 application class instances match the W9 compiler after only literal
compiler-path normalization, with five checksum smokes per app. These controls
are unranked and do not refresh timings. W9's million-iteration Future/counter
row retains its own qualified 0.936918x handwritten native-Go scope; the smaller
1.011850x mean remains unqualified. The clean current pipe row remains a
3.330562x miss in its preceding compiler scope. Full normative v12 and
application-wide <=1.02x native-Go acceptance remain incomplete. Ordinary tasks
remain virtual threads.

Next: general producer graphs, direct/captured native/free specificity and the
remaining fixture sources/oracles and compile errors; small-row stability and general append/copy,
host marshalling and rendezvous/IO costs. Broader Go alias/qualified-call gaps,
canonical test discovery, unresolved native Array helper typing and wider
void-union/propagation/Error questions remain
explicit. No broader language rule is selected by this correction.
The separate Able-to-Go generated Future.cancel helper still returns nil;
align that existing AOT gap with a native execution regression separately.

Audit the legacy fixtures against current v12 before counting missing features.
12_05's methods lack Self annotations; adding only those annotations makes the
existing compiler print 1,2 on one carrier. 10_17 overloads an interface method,
which section 7.7 forbids. 11_01 has a bare return in an i32 function, which
section 11.1 forbids. Runtime-versus-static diagnostic phases and legacy oracles
need alignment; raw compatibility counts are not normative coverage percentages.
All existing fixture bytes/oracles remain preserved in this increment.

Design: `v12/design/graalvm-future-annotation-contracts.md`.
Validation: `v12/docs/graal-future-annotation-contracts-2026-11-08.json`.
Controls: `v12/docs/perf-baselines/2026-11-08-graal-future-annotation-controls.md`.
Workspace: `/var/tmp/able-graal-future-annotations-0mcyorjc`; source5 (6023 inputs), compiler5
`bd42f54c4804b488c7fd4090e3133ea5ba22eeded29f7f89dc9dd66a3c5ebbe4`.
All heavy jobs retain the original serial 3 GiB/zero-swap limits and 8 GiB host
reserve. Peak observed memory is 1.223 GiB; no OOM is observed.
Owned cache/tmp cleanup removes 2060476416 allocated bytes;
immediate filesystem-free change is 222519296 bytes. All 42793
preceding sealed files verify unchanged. Authoritative spec, canonical stdlib,
frozen and archived implementations remain unchanged.

Source1's numeric preload failure, source2's native Array placeholder diagnostic,
source3's valid free-helper rejection, the initial parser draft and diagnostic
overlay compile setup error are preserved separately from accepted source5.
The unchanged supplemental example is pinned before source2, source3, source4 and source5
build/test jobs. The initial captured specificity probe had same-package duplicate
declarations; corrected controls isolate the forms in separate folders.
The initial JVM corpus partition reached 46 passing programs before detecting
malformed catalog JSON. Source5 corrects only the two separators. Earlier unit
and complete Go fixture scopes retain source4 provenance; every implementation
and program/oracle byte remains identical. The source5 compiler/artifact/corpus
and strict-diagnostic checks are fresh, with failed catalog logs retained.
The source1 example pin was added before its consuming root after earlier roots
had already run; it is not retroactive evidence for those earlier jobs.
Empty .git directories support unchanged test-root discovery with BuildVCS off.
Java tool wrappers use this workspace's own temporary directory; stale inherited
W8 tmp flags were corrected before the first W12 job.

Application controls compare W9 and the new compiler after only literal compiler
path normalization. No class or checksum difference is observed. They establish
artifact compatibility for those programs, without granting a new timing result
to the new compiler. The native performance baseline remains standalone
handwritten Go compiled by ordinary go build.

This increment closes the reproduced annotation/completion gaps. Native/free
method competition and direct-versus-captured specificity still need a unified
audit; this change does not define a new priority policy. General producer
graphs and full normative coverage remain open. It does not choose broader
coercion into void-containing unions, inferred/top-level propagation, or user
nil/void Error implementation rules. Future handle observation, returned versus
raised failures, eval results and host void/nil boundaries keep their contracts.
