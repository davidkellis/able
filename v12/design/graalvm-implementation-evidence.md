# Constrained implementation evidence and strict UTF-8 decoding

Date: 2026-10-26
Status: partial v12. Full conformance and universal warmed 1.02 native Go parity remain unmet.

## Implementation selection

The preceding two-package private Score/Repack failure now executes as 7,107,
repeatedly and in either call order. Implementation eligibility includes captured
proof identities and caller scope. Target/constraint names resolve in declaration
scope; obligations select captured or caller-visible dictionaries. Bodies compile
in declaration scope with those selected proofs. Internal scope pointers occur
only in compiler cache keys; stable declaration/proof identities name emitted code.

One declaration can materialize several semantic dictionaries on the same erased
JVM carrier. Materializations retain constrained arguments and Self evidence;
concrete methods, generic methods, defaults, views and named calls use the selected
target. A closed primitive target with a Self constraint retains the caller's
selection and an input's captured private proof. Self obligations copy only proofs
for their declared interfaces; copying the receiver's own implementation dictionary
would recursively specialize that dictionary. A consumer's public third proof
cannot replace the captured choice, and fresh literals cannot borrow cached proofs.
Self-returning methods and bound method values preserve that selection
at subsequent nominal calls. No runtime proof field or container-specific branch
was added.

Late regression testing also found that a value carrying an additional, unrelated proof
could match both a smaller and a larger materialization of the same declaration.
The final compiler records the exact materialization selected for each request
within that declaration. It does not add a specificity rule between declarations.
Named and implicit tests cover both orders and repetitions with extra proofs.
Explicit captured dictionaries still take precedence. Cached private proofs do
not authorize fresh consumers; a consumer's public third implementation cannot
replace either captured private choice.

## Primitive UTF-8 boundary

The former decoder allocated a ByteBuffer, strict CharsetDecoder and decoded
buffer for each conversion. The runtime now scans the ASCII prefix and creates
an immutable String directly for wholly ASCII input. Other input uses one fused
strict validation/decode pass into characters, including surrogate pairs.
Overlong encodings, surrogate scalars, invalid continuations, truncations and
values above U+10FFFF still raise StringEncodingError at the offending sequence's
starting byte. Both String construction paths copy their input.

Encoding now invokes String.getBytes with StandardCharsets.UTF_8 rather than
looking up a charset name. These are primitive String/kernel changes, with no
nominal-name or benchmark-specific lowering.

A strict JDK decoder oracle checks 89,141 cases: every one/two-byte sequence,
Unicode boundary encodings, truncations, every byte mutation with and without an
ASCII prefix, and seeded random inputs. Values, error kind and exact byte offsets
agree. Existing immutable String and scalar/kernel checks also pass.

Exploratory variants are retained, including rejected regressions. Validation
followed by the JDK String constructor regressed long non-ASCII inputs. Fused
decoding without an ASCII path regressed a short ASCII case. The final decoder's
direct microprobe ratios versus the old decoder are 0.894 (3-byte ASCII), 0.403
(4096-byte ASCII), 0.861 (4096-byte Latin) and 0.933 (4096-byte supplementary text).
These probes are not application/native Go acceptance rows.

## Correctness evidence and remaining discrepancies

The new shared fixture exercises constrained generic/primitive implementations,
default/generic calls, views and qualified calls. It prints
7,107,14,214,7,107,7,107 on the JVM and both strict Go interpreter modes.
Both full Go interpreter suites pass (112.496s tree, 111.874s bytecode).
The final JVM short suite passes (62.914s), including extra-proof/captured-Self tests;
vet passes. Aggregate suite times are not individual test durations.

The Go native compiler, with fallback rejection enabled, prints only the first
six of that fixture's eight lines, omitting the final qualified calls. Its failed
check, exact expected/actual output and command remain evidence. Both Go
interpreters still fail the stronger two-private-package Score probe. No reference
behavior was changed or a fixture weakened to conceal those gaps.

Three-run fixture matrices pass **248/362 selected; 284/362 frozen/corrected
canonical**. All 361 preceding inputs/passes remain. Unsupported compilation,
output mismatches and unverified diagnostics/setup remain failures. All 227
numbered spec headings still need full normative coverage review. The repository
wrapper validates 362 seeded entries, then retains its historical evidence-ledger
failure before entering the Go suites.

The normative spec, AST/parser/generated frontend, both kernel source copies,
selected stdlib and external/frozen canonical inputs are unchanged in this phase.
Final builds reproduce with local and default Go caches. Eleven existing programs
and the private implementation, shared fixture and persistent collection programs
each compile five times to identical complete class images.

## Warmed measurement

All 39 existing native controls and Able/module inputs remain frozen. Five
alternating process cohorts use 50 excluded warmups and ten timed samples, with
the preceding compiler, implementation-only/original-codec control, checked
remainder control, current compiler and native Go. The explicit-map spelling
comparison adds no application row. All **50,000 warmup and 10,000 timed checksums**
match. The measured candidate's checks and corpora completed before primary
timing. All raw samples,
installation times, misses and A/B regressions remain; none were filtered.
Twenty-one diagnostic traces show no Able compilation/inlining events in timed
phases. Virtual-thread allocation counters return -1, so these runs do not establish
zero allocation.

The measured String source row improves from 3.690965x Go in the semantic control
to **2.266767x Go**, a 38.6% time reduction. The preceding compiler is 3.711997x Go.
The warmed gate remains **17/39 at <=1.02x Go; 22 miss**. Hash is 0.234788x, map
0.615846x, and explicit map 0.605321x. Their speed was already present; only the
String, hash and map Program classes change, due to the charset overload. The
shared decoder class changes on every row. Several other rows regress beyond
2% in this sample; the scorecard retains them. Representative application parity,
including persistent collections, remains unmeasured.

The late extra-proof and captured-Self corrections followed primary timing. The measured binary
is immutable and reproducible from archived source overrides. The final binary
emits identical complete class images for all 39 exact static inputs and all 39
exact dynamically installed inputs; all final static wrappers also pass runtime
checksum probes with final dynamic compilation. Timing therefore describes those
identical benchmark images, not a second measurement of the final compiler.

## Next work and reproducibility

The remaining String miss still crosses Array<u8> long storage and byte/String
snapshots. Inspect those conversions and allocations while preserving aliasing,
validation and immutable snapshots; every other measured miss remains open too.

The next reproduced correctness failure is a parameterized interface Read<T:Score> whose
default method calls self.get().score(). Two producers privately implement Score
for the same Key and return Read<Key> views. Compilation still reports that the
Key.score method is not lowered. Preserve per-use interface argument evidence and
project it into slots/default-body contexts without caching the first caller's
proof in a shared ABI layout. The retained probe specifies outputs 7,107.

Runtime heterogeneous private-proof selection, generic/dependent/contextual
inference, iterator-only spreads, PersistentQueue/List, host/IO/extern, propagation,
scheduler/error/dynamic value/type ABI and process-long exposed handle roots remain
open. Preserve earlier reference failures and the pending indexed-assignment result
decision. Full v12 and the requested performance limit are not complete.

Final compiler: `/var/tmp/ablegraal-v12-implementation-evidence-final3`.
SHA-256: `40fa1313e7ca7484bb23a2d3ee157015eaba597e8cc2e1d0ca91935b746428b2`.
Measured candidate: `/var/tmp/ablegraal-v12-implementation-evidence-final`.
SHA-256: `1a57abff564c3b3aec012ba91aa4ebca9400f9c59f0de202fe4ed05609d4d263`.
Evidence: `v12/docs/perf-baselines/2026-10-26-graal-implementation-evidence-*`.
Snapshot: `/var/tmp/able-graal-implementation-evidence-final-source`.

Process lessons: distinguish declaration identity, semantic materialization and
caller selection; test additional compatible evidence as well as conflicting
private choices, including closed Self obligations on incoming values. Compare strict decoder errors as well as valid strings. Preserve
failed optimization trials, exact executable identities and all speed misses;
keep post-measurement corrections distinct from their measured candidate. Use
distinct script directory/report tags for each validation candidate and verify
compiler identities before archiving comparisons.
