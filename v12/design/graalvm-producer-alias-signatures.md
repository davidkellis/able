# Producer-private helper aliases

The sealed predecessor rejects `type Count = i64; private fn helper(x:Count)`
when an imported default uses that helper. The same signature spelled `i64`
works. This contradicts §4.7: aliases are transparent substitutions, including
closed applications of generic aliases.

## Implementation

Restore explicit nongeneric signature candidates without guessing their ABI
from source spelling. During ordinary function collection, after aliases and
type declarations are available, resolve parameters and results through the
shared type resolver in the producer's declaration environment. Admit the
existing scalar ABI when the resolved types support it. Unsupported signatures
stay reserved to the producer and cannot bind a consumer's same-named helper.
Both ordinary references and lexical UFCS retain that diagnostic.

Only signatures are restored. The original producer still owns executable
bodies, private bindings, global cells and publication. Initializers are not
replayed. Named calls relink after compatible replacement; saved functions and
partials keep their selected targets. Incompatible scalar replacements retain
complete width/signedness checking, even where JVM physical types match.

No alias-specific runtime representation, hot dispatch, new nominal translation
rule, runtime helper, scheduler or host-ABI change is introduced. General tasks
remain independent JDK virtual threads. Existing void/nil/Error, returned-versus-
raised failure and Future handle/value contracts are unchanged.

Coverage includes ordinary/UFCS calls, bound/partial snapshots, producer and
consumer type/value shadows, compatible replacement, incompatible replacement
and repair, all integer widths through 128 bits, floats, characters, String,
false, nil, void and a single-carrier blocking task. A nominal alias remains an
unsupported helper signature; tests check both reservation and a local parameter
that safely shadows an unused helper.

## Go reference difference

The original shared-fixture draft also shadows producer `Amount` and `Total`
aliases in the consumer. Both modes of the preceding sealed Go CLI fail this
valid case: tree-walker reports an `Identity<Amount>` parameter mismatch;
bytecode reports a String return mismatch. The current Graal integration test
retains the full positive spec case and expected output. Go runtime sources are
unchanged, and the predecessor ELF, source and both failures are preserved in
`reference-alias-shadow3`.

The accepted shared fixture exercises alias signatures, consumer **value**
shadowing and snapshots separately. This does not fix or conceal the Go alias
namespace problem; declaration-owned alias lookup remains work. An earlier
attempt to use a predecessor test binary discovered zero matching fixtures;
that attempt is invalid evidence. The explicit predecessor CLI replay executes
the preserved source and independently reproduces both failures.

## Native Go workload

The new producer-alias variant uses the existing UFCS workload, with only the
private helper signature changed to `Identity Count`/`Count`. The native Go
reference retains identical measured arithmetic and concrete counter/helper
methods. Only its cold workload-name argument check changes. Native Go is
compiled directly by ordinary `go build`; Able-to-Go output is not timed.

Five alternating cohorts use 40,000 excluded JVM warmups, 100 Go warmups and
1,000 samples per implementation. One million iterations have independent
wrapping checksum 500000500000000000. All 200,500 warmup and 10,000 measured
checksums pass. Mean elapsed time is 549,664 ns for Graal and 719,458 ns for
native Go: **0.763997x**, paired descriptive 95% interval **0.616075–0.921892**,
maximum cohort ratio 0.901664. All five timed JIT windows are clean and active
guest methods are verified. This qualifies only this workload on this compiler;
it does not estimate alias overhead by comparing different historical runs.

Actual benchmark Java uses the recorded SDK binary and explicit JVM flags,
including `-Xmx512m`, inside the verified 3 GiB scope. Compile/test Java wrappers
have their own smaller limits. Normal background host work is allowed. Every
cohort, raw stream, native ELF, Graal JAR and JIT event/span review is retained.

Workspace: `/var/tmp/able-graal-producer-alias-rm_v7ble`.
Source: `source1.json`, 5,999 inputs, eleven changed/new production paths.
Compiler: `compiler1`, SHA-256
`a286bd62042d56f2615b5549ffd50743c3df32858a97d5e22813d29705e7568a`.

## Validation and resumption

All 108 selected fresh JVM roots pass, with 101 subtests, no skips and maximum
root time 23.02s. Seven actual-checkout JVM smoke roots pass. One existing
integration root hit the helper's 30s Java child timeout; the identical source,
binary and environment replay passes in 19.49s. The original failure is retained.
All 538 strict execution and parity fixtures pass in each Go mode (2152 fixture
pass events), with an exact unique-case census and no empty runs counted.

Fresh single-run JVM compatibility is 519/538, with nine compile cases and ten
default-diagnostic cases separate. All preceding 536 source/oracle/status entries
are unchanged and both newer fixtures pass. All ten exact strict diagnostics
match. This census does not establish full normative conformance. Three inherited
wrapper fingerprint/admission failures remain; the canonical spec is unchanged.

Three unchanged complete applications recompile to the same 1340 class files
after normalizing only the literal compiler executable path. Five unranked
checksum samples plus a warmup pass per application. These controls establish
code-generation stability for those inputs; they inherit no timing qualification.

Scoped vet and byte-identical rebuilds pass. All 5999 staged inputs and 5997
mapped actual inputs verify, as do all 6783 predecessor sealed files. All 165
jobs verify the 3 GiB/zero-swap limit and 8 GiB host reserve; peak observed memory
is 1.154 GiB with no observed OOM. Sixteen short scopes end before an event
sample; no missing counters are invented. Only this workspace's disposable Go
cache is removed (665886720 allocated bytes). The immediate filesystem-free
counter rises by only 749568 bytes. All raw evidence and selected binaries remain.

Validation: `v12/docs/graal-producer-alias-signatures-2026-11-07.json`.
The workspace's `sealed-evidence1.json` and `public-handoff1.json` bind source,
artifacts and published records. Resume in a fresh bounded workspace; sealed
inputs and the canonical/archived stdlib remain untouched by this increment.

## Remaining work

Complete nominal/union/Future and other non-scalar helper signatures, inferred
and generic functions, overload families, executable/static dependency graphs,
unloaded sources and mixed retained generations through shared ABI machinery.
Do not turn source spelling into an eligibility rule for those types.

The normative acceptance matrix, corpus/reference and foreign graph gaps remain.
The prior complete application replay's rendezvous and pipe misses remain open;
this narrow dynamic-call qualification does not refresh those measurements or
the earlier buffered-channel qualification. Direct canonical stdlib test-root
discovery and the Go alias namespace issue remain explicit. Broader void-union
coercion, inferred/top-level propagation and nil/void Error implementation
questions are unchanged. Full v12 and universal <=1.02x acceptance are incomplete.
