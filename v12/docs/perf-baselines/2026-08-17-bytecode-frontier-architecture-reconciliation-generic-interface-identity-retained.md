# Bytecode Frontier Architecture Reconciliation: Generic Interface Identity Retained

Date: 2026-08-17

Decision: retain one general program-image catalogue correction. Generic
interface arguments are now part of implementation-function provenance. No
runtime execution, compiler, stdlib, bytecode opcode, image format, language,
dependency, benchmark, default-selection, or WASM change is retained.

## Immediate question

The M5UAI handoff had no qualifying per-function lowering owner, while 47 of
66 external applications failed before image audit. This tranche reconciled
those application failures with program-image blockers and the remaining
53 reachable / 27 unreachable flow gaps. Production work was permitted only
for a general owner that demonstrably opened broad unlike applications.

## Selected static image owner

All 47 external audit failures had the same erased function identity:
`impl:Iterable:String.iterator`. The canonical stdlib legitimately defines
three different implementations for the same target:

- `Iterable u8 for String`;
- `Iterable char for String`; and
- `Iterable Grapheme for String`.

The same defect rejected the three generic `Formatter String` / `Formatter
i32` fixtures. The typechecker already resolves calls to exact implementation
AST functions; only the program-image catalogue name had discarded the
interface arguments.

The retained rule serializes every interface argument through the existing
general type-name encoding and includes the resulting instantiation in
implementation provenance. For example, the two fixture functions become
`impl:Formatter<String>:Printer.format` and
`impl:Formatter<i32>:Printer.format`. This is an interface-instantiation rule,
not a `String`, `Formatter`, `Iterable`, container, or nominal-type special
case.

## External admission result

Three complete, deterministic 66-application refreshes produced the same
report:

| Measure | Before | After | Change |
|---|---:|---:|---:|
| Successful image audits | 19 | 60 | +41 |
| Image-audit failures | 47 | 6 | -41 |
| Fully preflight-admitted applications | 9 | 12 | +3 |
| Audited applications reaching explicit preflight rejection | 10 | 48 | +38 |

The newly admitted unlike applications are `fib`, `nbody`, and
`unicode_scalar_pipeline`. The other 38 newly audited applications now expose
their real static/dynamic host or lowering boundaries instead of failing in
catalogue construction. Across all 60 audited applications, 26 mention
concurrency/mutex host services, 26 filesystem/stream-I/O services, 15 a
dynamic call or preflight-only function, and one BigInt host services; these
categories overlap.

The six remaining image-audit failures are
`config_validation_extraction`, `log_routing_redaction`,
`policy_record_dispatch`, `regex_set_audit`, `regex_stream_audit`, and
`regex_suffix_audit`. All six now stop at the separate legal method-overload
collision `AutomataDSL.seq`.

## Corpus reconciliation

The corrected catalogue removes the 37 `Iterable String` and three
`Formatter Printer` duplicate-catalogue failures. Frozen fixtures rise from
204 to 219. Because 15 additional fixtures now contribute their full function
graphs, the source-current census expands from 29,177 flow / 80 preflight to
33,675 flow / 123 preflight and from 53 reachable / 27 unreachable rejections
to 65 reachable / 58 unreachable rejections. Those larger raw rejection
counts are newly visible coverage, not a lowering regression.

The remaining admission ranking is:

1. typecheck admission diagnostics: 30 programs, 19 families;
2. overloaded `AutomataDSL.seq` catalogue identity: 24 programs, 24 families;
3. generic-interface upcast ambiguity: one program (`10_11`).

Among functions that now reach flow analysis, the next qualified lowering
owner is primitive contextual move assignability: five reachable occurrences
in four programs across three families. It remains behind the broader
overload image barrier for six external applications.

## Verification and scope

- the new focused generic-interface catalogue, closure, deterministic-codec,
  and round-trip regression passes;
- the complete `internal/semanticabi/...` suite passes;
- the 66-application report regenerates byte-for-byte twice after its initial
  generation (three identical complete runs total);
- the full 284-fixture corpus report completes under the guarded runner;
- Go workers were limited to two, memory to at most 2 GiB, and all task work
  used disk-backed `/var/tmp`;
- no image/program version or opcode change is required because only symbol
  contents change;
- no runtime/interpreter crossing, box, wrapper, allocation, conversion, or
  carrier representation is added.

## Next recommendation

Next complete production-neutral overload-aware callable-identity
feasibility.

Why: legal overloads in `AutomataDSL` are now the only repeated external
image-construction failure, blocking six applications and 24 fixture families.

What it entails: define a deterministic numeric or signature-backed identity
for same-owner/same-name functions, cover parameter/generic/constraint and
named-implementation distinctions, prove that typechecker-selected AST targets
map one-to-one to image functions, and rerun all six applications plus the
corpus without changing dispatch or execution.

Why it matters: clearing the remaining broad static image defect lets the
semantic runtime profile regex, policy, log-routing, and configuration
applications and exposes the real boundary owners that performance work must
remove. The already visible primitive contextual-move owner should be taken
only after that application-level image gate is understood.

