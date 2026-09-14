# Semantic bytecode captured-callable boundary: no-go

Date: 2026-08-17

Decision: reject captured-callable binding/invocation as the shared owner of
the audio/scene verifier failures. Retain verifier tests, but retain no live
runtime, semantic ABI, compiler, CLI, or stdlib code.

## Third application

The current application inventory selected `concurrent_state_machines` as the
unlike control. It already completes through semantic bytecode with canonical
output and zero ordinary crossings, while exercising the same general shape:
a factory-created closure with primitive captures is passed through an
interface method, invoked with nominal and primitive arguments, and returns an
`i64` scalar.

This is a stronger control than another failing graphics/audio family member:
the candidate boundary must preserve an already-correct use of the same
language/runtime mechanism.

## Frozen inventory

The three-row inventory is 1,020 bytes at SHA-256
`83f9f0e6593f5f0704fd6668c81dd73606d06feb8b22958dc809e812621e38ba`.

| Application | Factory | Frozen captures | Closure operands | Nested static calls |
| --- | --- | --- | --- | --- |
| audio voices | `make_envelope` | `attack, decay, sustain, wobble` | `r0, r1, r2, r3` | `min_i64`, `min_i64`, `max_i64` |
| scene tiles | `make_shader` | `bands, bias, scale, twist` | `r2, r0, r1, r3` | `abs_i64` three times |
| state machines | `make_adjuster` | `bias, factor, twist` | `r0, r1, r2` | none |

Every capture has frozen type `i64`; every nested callable loads capture
ordinals in the same order as its record. The scene operand permutation is
correct: capture names are alphabetical while operands still point to the
matching factory parameter registers.

## Binding and scalar probes

Two factory calls per application allocate disjoint `BindingCell` identities
and retain their own expected values. No cell is shared between calls.

At fixed, non-symmetric inputs, semantic execution produced:

| Application | Semantic scalar | Tree-walker scalar | Bytecode scalar |
| --- | ---: | ---: | ---: |
| audio voices | 609 | 609 | 609 |
| scene tiles | 217 | 217 | 217 |
| state machines | 760 | 760 | 760 |

The inputs distinguish callable argument positions and the formulas use every
capture. Matching all three lanes therefore checks factory arguments, capture
name/operand association, `BindingCell` values, callable argument order, and
the returned scalar.

A temporary executor-local diagnostic also observed the first live callback
for all four lanes of all three full applications. Every lane carried its
expected factory-specific capture values and returned the scalar implied by
its live arguments. The diagnostic was removed; no observation hook remains
in production code.

## Decision

The authorized boundary is already correct. There is no name-independent
capture binding or invocation correction to advance, and a live change would
be speculative. No application performance A/B is due because production
execution and selection are unchanged.

The audio and scene output mismatches remain real, but the evidence moves their
earliest unbounded point past closure construction and first invocation. The
next probe must compare the callback sequence and its consumer state rather
than altering the boundary that now has direct parity evidence.

## Verification

- Captured-callable inventory, isolation, fixed-scalar, canonical tree-walker,
  canonical bytecode, and frozen full-application boundary guards passed three
  times in 25.647 seconds.
- The full `internal/semanticruntime` package passed under
  `GOMAXPROCS=2`, `GOMEMLIMIT=2GiB`, and disk-backed `/var/tmp` scratch.
- Source files remain below 1,000 lines.
- No runtime, semantic ABI/image, compiler, CLI, stdlib, language, dependency,
  benchmark-specific, named-container, non-primitive nominal, legacy-owner,
  or WASM behavior changed.

## Next tranche

Build a production-neutral invocation-sequence checkpoint across audio voices,
scene tiles, and state machines. For each application, record rolling hashes
of callback inputs, capture values, returned scalars, and the immediately
consuming state at deterministic checkpoints; compare semantic execution with
canonical bytecode/tree-walker execution and bisect to the first differing
invocation or first downstream state transition. Repeat three times.

Authorize live work only if one name-independent semantic rule explains both
failing applications and preserves the state-machine control. Otherwise retain
no live code and narrow again.

This matters because the factory/capture/invocation boundary is now proven
correct. Sequence bisection is the shortest path to distinguish a later
callable arithmetic divergence from a wrong callback input or a downstream
state-update defect, without re-opening a checked-good boundary or introducing
boxing/interpreter crossings.
