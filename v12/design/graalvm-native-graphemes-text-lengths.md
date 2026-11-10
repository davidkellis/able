# Native grapheme boundaries and private text lengths

The native String boundary now implements extended grapheme clusters for
length, direct/held iteration, remaining size and empty-delimiter split.
Private scalar-replaced text arrays can retain exact UTF-8 lengths through
literal initialization and copies. Full v12 conformance and the universal
warmed 1.02x native Go requirement remain open.

## Native Unicode boundary

Section 6.12.1 distinguishes UTF-8 bytes, Unicode scalars and extended
grapheme clusters. The native implementation previously used scalar counts
and scalar advancement for graphemes. One existing JVM expectation incorrectly
required two graphemes for `e` followed by a combining acute accent. Correct
that expectation to one; preserve its two-scalar assertion.

The runtime compiles one immutable `Pattern` for `\X`. Each native grapheme
iterator owns a matcher and its UTF-16 cursor. Direct string loops retain a
matcher in a private local; held loops and `next()` use the iterator's matcher.
`size()` uses a separate matcher on the remaining suffix, preserving the next
element and iterator position. Empty strings, exhausted/closed cursors and
repeated size observations have explicit tests. Empty-delimiter split uses the
same boundaries. Grapheme byte snapshots are fresh independent arrays.

The JDK documents extended grapheme matching and immutable Pattern sharing in
[Pattern](https://docs.oracle.com/en/java/javase/25/docs/api/java.base/java/util/regex/Pattern.html).
The independent oracle uses all 1,093 published
[Unicode 16 break-test cases](https://www.unicode.org/Public/16.0.0/ucd/auxiliary/GraphemeBreakTest.txt).
The checked-in corpus preserves every case, grouping eight per line and
removing comments; its header records the original URL and SHA-256. The
Unicode license is adjacent. The oracle checks actual generated iterator
payloads, initial/remaining counts, exhaustion and close against those expected
boundaries. This covers combining marks, Hangul, Indic conjuncts, emoji ZWJ,
modifiers, regional indicators, controls and CR/LF. Dynamic definitions and
redefinition exercise the same compiler/runtime path.

## Scope of source-backed text

Canonical `able.text.string` still has scalar-based segmentation stubs in
`count_graphemes` and its iterator implementations. An imported source method
can therefore report three clusters for `e` + combining acute + `x`, while the
native direct iterator yields two. Also, its erased `Iterator Grapheme` return
hides the required size operation, and the Go checker rejects related iteration
and size probes. Raw checked-CLI diagnostics/outputs are retained.

These source-backed cases remain failures to complete the language. No source
method is suppressed to make a probe pass, and no shared fixture is changed to
accept a scalar-based oracle. Complete canonical source segmentation and the
general iterator/interface surface in subsequent work. This checkpoint claims
native boundary coverage, not complete source-backed String conformance.

## UTF-8 length metadata

A diagnostic JFR run of the retained text-array workload records 71 sampled
frames in `Str.lenBytes`, including repeated character access. The optimization
removes repeated byte counting where the compiler already proves array storage
and identity cannot escape.

Only primitive String arrays initialized entirely from literals qualify. All
writes must be literal Strings or copies from that same private array, and
there must be an eligible direct length consumer. Keep a typed length local
beside each scalar element and each indexed read/write. Literal lengths use
their actual UTF-8 source values. Copy assignments snapshot both the String
and its size before evaluating the destination index. Every original index,
argument effect, bounds/error path and String value still follows the normal
scalar-array machinery.

The direct length consumer discards the selected immutable String and uses
its selected length. Graal can eliminate that unused String load. A source
callable prevents this consumer rewrite, preserving its ordinary effects and
resolution. Unknown writes, escaping/captured arrays, other nominal element
types, safe/deferred targets and local-slot pressure retain normal lowering.
Disable older store forwarding for these arrays so it cannot bypass length
metadata. There is no container-name rule or global String cache.

Behavior tests cover byte widths through supplementary scalars, combining
sequences, empty strings, copies/self-copies, mutation, RHS-before-index effects,
full-width bounds failures, aliases, captured arrays and source callbacks.

## Evidence and handoff

The paired five-cohort trial keeps native controls and all sources unchanged.
Text arrays improve from 1.085938x to 0.749011x Go; wide text arrays improve
from 1.182972x to 0.340167x. These are supplemental paired measurements, not a
replacement for the complete quiet window. The after-profile records no `Str.lenBytes` sample frames, and javap confirms
the dynamic step no longer calls it. JFR is diagnostic and does not establish
exact allocation counts.

Final validation, the complete unchanged 56-workload timing window, source
and dependency snapshots and matching compiler/reference rebuilds are recorded
in `../docs/perf-baselines/2026-10-28-graal-native-graphemes-text-lengths.md`.
Preserve every preceding fixture/benchmark input and measured miss. Source-backed
graphemes and iterator size, general dynamic/erased values, concurrency/host
gaps, remaining conformance failures and the 227-heading normative review
remain. The indexed-write result decision is still pending.

## Final checkpoint

Compiler SHA-256: `bbbae8ebd63ba53865edf76fba0eb2737278bdb51397b31e4f37373f44c9602d`. JVM short 277.925s, focused 4.537s, full strict Go
136.800s / 141.563s, and vet pass. Conformance remains 351/395 ported and 343/395
compiler-only with every old source/pass retained. The root ledger failure
persists. The quiet window passes 48/56 means, 8 misses, all
120,000 warmup / 105,000 timed checksums valid and every preceding comparison
input unchanged. Text ratios are 0.775113x and
0.342155x Go. Keep all classification changes, paired
trials/profiles and canonical source/iterator gaps. Full v12 and universal
1.02 remain unmet.
