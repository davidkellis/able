# Semantic-runtime M5UAI live general union injection retained

Date: 2026-08-17

Decision: retain the live general union-injection assignability rule.

## Outcome

The semantic image now freezes each instantiated union's canonical member
type IDs plus one numeric source/union/member selection for each statically
checked injection move. Generic substitution, generic alias normalization,
and interface conformance happen during lowering. The verifier consumes only
numeric records; it does not split or branch on Result, Option, PersistentMap,
HAMT, or any other non-primitive nominal name.

Execution is unchanged. `MoveValue` copies the existing semantic cell into the
target register. There is no union wrapper, box, conversion, allocation, new
opcode, interpreter callback, or ordinary compiled/interpreted crossing.
Image and semantic formats advance to 12 and the enclosing program format to
13 so stale nested function images reject. The append-only opcode manifest
remains at 56 opcodes.

## Verifier and lowering proof

The image codec round-trips byte-identically. Repeated guards reject duplicate
union records, invalid or duplicate members, unowned member tails, missing
selections, selected members outside the target union, duplicate selections,
and unowned selections. Ambiguous, missing, invariant-mismatched, and dynamic
sites produce no selection and therefore fail move validation before
execution.

A source-level lowering guard covers three unlike forms together: direct
primitive injection (`Val <- String`), invariant generic and alias injection
(`Maybe<i32> <- Some<i32>`), and interface-mediated injection
(`Result<i32> <- DivisionError` through `Error`). The selected instantiated
member is frozen as a type ID even where the source struct literal initially
carries only its generic constructor name.

## Live and parity gates

The two now fully admitted union fixtures execute in the semantic runtime
three times with exact output, zero ordinary crossings, no retained roots or
hosts, and zero objects after cleanup collection:

- `04_06_01_union_payload_patterns`
- `04_06_03_union_construction_result_option`

`able.collections.persistent_map.create_branching_node` is now a validated
flow function with its generic `HamtSlot<K,V>` injection frozen. Its enclosing
fixture still has unrelated explicit dynamic calls. The `Val <- String` row
also disappears, while the same function honestly exposes a later, distinct
`i32 <- Val` union-narrowing move. Those deeper boundaries are not broadened
into this tranche.

All four governing fixtures pass tree-walker/legacy-bytecode parity three
times. All 284 fixture rows pass in 16 bounded batches. Semantic ABI, flow and
program lowering, semantic runtime, driver, typechecker, CLI, generated
manifest, and ownership checks pass. The complete canonical stdlib passes in
both tree-walker and legacy-bytecode modes. No stdlib change was required.

## Admission

Corpus admission improves from 29,174 flow / 83 preflight functions to 29,177
/ 80. Reachable rejections fall from 56 to 53 and unreachable rejections stay
at 27. All four original union-injection rejection rows are gone; three whole
functions become flow validated. Representative admission stays 1,670 / 0.

The 66-application external scan admits no new application, so no A/B timing
claim is triggered. It reports 19 successful image audits and 47 application
audit errors. The fresh corpus selector has no qualifying local lowering
owner.

## Next

Complete a bytecode-frontier architecture reconciliation.

Why: after the retained M5 migrations, no remaining per-function owner meets
the broad unlike-program selector, while 47 of 66 external applications fail
earlier image audits. Continuing with isolated syntax rows would improve the
fixture census without advancing end-to-end performance.

What it entails: correlate the current external admission failures with
program-image catalogue/typecheck blockers and the remaining 53 reachable and
27 unreachable flow gaps; separate true language-dynamic boundaries from
static image defects; rank owners by unlike applications and families; and
authorize a production tranche only if one general owner can admit broad
applications. Retain no code if the reconciliation selects none.

Why it matters: the immediate mission is application performance against
Python and Ruby. Work must now remove the boundary that prevents applications
from reaching the semantic runtime, rather than optimizing code those
applications cannot yet execute.
