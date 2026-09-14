# M5AI live general array-pattern assignment retained

Decision: retain the live general array-pattern assignment program-image rule.
Image format and semantic version advance from 10 to 11, program format
advances from 11 to 12, and the append-only opcode manifest advances from 55
to 56 opcodes with `PatternMismatch`.

## Result

All five reachable array-pattern assignment rejection rows are gone. Four of
their functions move from preflight-only to flow-validated, taking the complete
corpus from 29,170/87 to 29,174/83 flow/preflight functions. Reachable
rejections fall from 60 to 56; unreachable rejections remain 27 and required
dynamic features remain 88.

The retained image extends the existing numeric match-site graph with an
assignment flag and a window of numeric target records. Each target records
the shared pattern binding, destination register and type, optional capture,
and whether the binding is new. There is no AST, legacy value, environment,
callback, `any`, named-container discriminator, or non-primitive nominal
special case in the representation.

Lowering evaluates the RHS first and exactly once. `PatternTest` completes the
whole structural match before `PatternBind` loads values into staging
registers. Required interface upcasts also occur in staging. Only after every
match and conversion succeeds are destination registers and captures updated.
Success returns the original RHS; failure executes `PatternMismatch`, returns
Able's falsy semantic `Error`, and commits no binding.

Four governing programs execute live three times, covering six real source
sites: nested exact/rest destructuring, nested nominal fields, RHS-call order,
declaration, reassignment, and exact/rest mismatch. A wildcard source and a
failed mixed existing/new reassignment execute three times as additional live
guards. The failed reassignment preserves the two existing values and returns
an Error. Encodings are deterministic, malformed site/target ownership rejects
deterministically, ordinary crossings are zero, and roots/heap cleanup pass.

## Honest boundary accounting

The fifth governing program,
`05_02_identifier_wildcard_typed_patterns`, no longer fails on its array
assignment. Its `main` function still preflights on a separate general union
injection (`Val <- String`) that occurs before the assignment. The assignment
owner is absent from the retained census; it was not hidden by weakening
validation.

The refreshed census selects the next eligible owner independently:
`union-injection-assignability`, with four reachable occurrences in four
programs and three fixture families. Its witnesses include primitive and
nominal payload injection (`Option<i32> <- i32`, `Val <- String`, `Op <- Add`,
and `HamtSlot<K,V> <- HamtLeaf<K,V>`). No union, Result/Option, PersistentMap,
or other named-type exception was added here.

## Broad gates

All five governing fixtures pass tree-walker/legacy-bytecode parity three
times. All 284 fixture rows pass in 16 bounded parity batches. Semantic ABI,
semantic runtime, program lowering, driver, typechecker, scoped CLI selection,
generated manifest ownership, and the complete canonical stdlib pass. The
stdlib completes in 14 seconds in tree-walker mode and 14 seconds in bytecode
mode.

The representative set remains 1,670 flow / zero preflight functions. The
66-application external scan admits no new application, so no equivalent-Go or
Python/Ruby A/B timing is triggered and no performance claim is made.
Production/default selection is unchanged.

All heavy work used disk-backed `/var/tmp`, `GOMAXPROCS` at most 2, and a 2 GiB
Go memory limit. Task-owned scratch was removed after the final evidence was
validated. No compiler, canonical stdlib, legacy interpreter/runtime,
language, dependency, benchmark-specific, default-selection, or WASM change
was made.

## Next

Complete M5CF, a production-neutral feasibility proof for general union
injection assignability.

Why: the exact post-M5AI census selects four reachable occurrences across four
programs and three families, making this the largest repeated eligible static
boundary.

What it entails: inventory the checked source/destination union types and
selected variants; define one numeric encoding for primitive and nominal
payload injection through the shared union representation; prove unique member
selection, ambiguity and mismatch rejection, identity, roots, cleanup, and
dynamic pre-start rejection; then run repeated four-program parity plus the
complete corpus and admission gates before authorizing any live lowering.

Why it matters: a general union injection rule keeps ordinary typed values in
native or shared nominal carriers while crossing neither interpreter boundary.
It also prevents the next implementation from becoming a Result/Option,
PersistentMap, or other named-type shortcut.
