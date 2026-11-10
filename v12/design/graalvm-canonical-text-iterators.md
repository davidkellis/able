# Canonical Unicode text and inherited iterator dictionaries

The canonical external `able-stdlib` now segments extended grapheme clusters in
shared Able source. Both checked Go modes and GraalVM pass all 1,093 Unicode 16
break cases through this implementation. Full v12 conformance and the universal
warmed 1.02x native Go requirement remain open.

## Shared Unicode implementation

`src/text/string_graphemes.able` implements UAX #29 revision 45, including
control/CRLF, Hangul, Extend/ZWJ/SpacingMark, Prepend, Indic conjunct,
pictographic ZWJ and regional-indicator rules. The state machine operates on
the existing validated UTF-8 decoder. Grapheme counts, raw/wrapped iterators,
remaining size and empty-delimiter splitting use the same boundary function.
Grapheme byte access continues to return independent snapshots.

The private property classifiers contain 683 disjoint ranges. Algorithmic
Hangul syllable classification avoids expanding its alternating categories.
Eight generated files keep every file under 1,000 lines. The balanced primitive
comparisons allocate no mutable global property table. This is ordinary shared
source; no compiler rule recognizes the nominal cursor or container names.

`tools/generate_graphemes.py` validates the exact SHA-256 of three official
Unicode 16 inputs before regenerating the classifiers. The source manifest
records their original URLs and generator hash, and the Unicode license is
adjacent to the generated sources. Regeneration reproduces the frozen files.

The independent `v12/graal/check_source_graphemes.py` oracle checks every
published break case in groups of 50. It checks actual cluster strings and byte
lengths, count, empty split elements, repeated remaining-size observations,
exhaustion and close in both checked Go modes and JVM output. Each subprocess
has a 45-second limit. The corpus supplies expected boundaries independently
of the implementation's property tables. The checked-in shared fixture adds
combining, emoji, Hangul, control, empty, snapshot and base-conversion coverage.

## Optional size capability and pending public API

The external library adds `SizedIterator T : Iterator T` with a non-consuming
`size() -> u64`. All six raw/wrapped byte, scalar and grapheme cursor types
implement it. Size reports remaining elements; close exhausts the cursor.
Scalar/grapheme size scans without advancing or cloning the cursor's bytes.
Plain generators retain the ordinary Iterator contract and acquire no size
implementation.

Existing public String method return types remain `Iterator u8`, `Iterator
char` and `Iterator Grapheme`. Tests explicitly cast to SizedIterator to expose
the additional capability. The public signature decision is pending: the spec
requires size but erases that operation in its declared Iterator return type.
Returning SizedIterator would support direct `.size()` while preserving value
upcasts; function types remain invariant, so an exact stored function type
would change. Separate sized helper methods are the alternative presented to
the user. Preserve this decision boundary; the prototype patch is evidence,
not an accepted API change. The full spec text remains unchanged.

## General interface fixes

The checker now retains declared interface bases, substitutes their generic
arguments transitively for loop element types and allows a value upcast to a
declared base. Array/container and function types remain invariant. Tests use
multiple parameters and nested arguments to catch accidental first-argument
selection. A matching method name alone supplies no nominal protocol evidence.

Graal loop lowering finds the actual Iterator base layout, its substituted
element argument and its declaring scope. A shadowed consumer IteratorEnd does
not replace the producer sentinel. Derived iterators close normally on early
exit. A generator satisfies ordinary Iterator but cannot satisfy a derived
interface's additional size requirement without an implementation.

Native string-loop recognition now checks ordinary source callable resolution
first. A source `chars` function or a nominal method named `graphemes` retains
its actual return type, side effects and iteration behavior. The previous
spelling-based loop shortcut bypassed these methods.

Both Go modes now find inherited default methods in their declaring interface
and construct dictionaries with transitively bound base arguments. The regression
uses unrelated generic Parent/Middle/Child interfaces, alongside the shared
SizedIterator fixture. Lowering an interface default with an abstract Self
target also stops resolving Self back into itself; it supplies no concrete
struct proof until a concrete target is known.

## Validation boundaries and continuation

The relocated frozen library intentionally exercises shared source without
Go's existing canonical-path fast paths. The first broad Go runs used that
relocated path globally, causing fast-path assertions and a root-collision test
to fail. Those logs remain. Rerun the broad suites with the canonical checkout
path and audit its files against the same frozen snapshot. Keep both the pure
source Unicode oracle and canonical-path broad results.

Compiler-only conformance retains the preceding OS library snapshot. Ported
conformance uses a new frozen library root; previous frozen roots stay
immutable. The 56-workload timing comparison keeps every preceding benchmark,
native control, library root, warmup/sample budget and JVM flag. It does not
measure a new canonical-source Unicode workload; source correctness must not
be presented as a measured performance improvement.

Final counts, checks, all timing misses, failed trials, source/dependency
snapshots and matching compiler/reference rebuilds are recorded in
`../docs/perf-baselines/2026-10-28-graal-canonical-text.md`.
Continue the pending String API clarification, indexed-write language decision,
remaining general dynamic/erased/contextual lowering, host/async gaps, every
conformance/speed miss and the normative review. No claim of full v12 or
universal 1.02x performance follows from this checkpoint.
