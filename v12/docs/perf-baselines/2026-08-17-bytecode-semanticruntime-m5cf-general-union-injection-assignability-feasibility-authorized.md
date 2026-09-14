# M5CF general union-injection assignability feasibility authorized

Decision: authorize a live general union-injection assignability program-image
implementation. M5CF itself is production-neutral: it changes no image,
lowerer, executor, engine selection, or application path.

## Exact boundary

The post-M5AI census selects four reachable rejected functions in four
programs across three fixture families. Their checked sources contain 14
representative injection sites through six union definitions: five direct
member sites, eight sites requiring invariant generic substitution, and one
concrete-to-interface-to-union site. Five sources are primitive payloads and
nine are nominal payloads.

The four first rejected moves are `Op <- Add`, `Option<i32> <- i32`,
`Val <- String`, and `HamtSlot<K,V> <- HamtLeaf<K,V>`. The last row is not a
PersistentMap authorization: it is the same canonical member-assignability
rule as the three unlike fixture programs.

## Feasible representation

The test-only `AUI1` image contains 28 canonical type expressions, 16 type
links, six union definitions, five type parameters, 14 variants, one interface
conformance, 12 values, 14 static injection sites, and one unresolved dynamic
site. Its deterministic encoding is 1,560 bytes.

Every record field is numeric. Union membership is selected by canonical type
identity after invariant substitution of the destination union's type
arguments. Interface variants use the already-semantic conformance relation.
Selection returns the canonical variant record, not its ordinal, so permuting
variant order does not change the result. Aliases are normalized before the
records and therefore add no carrier or wrapper.

The model contains no AST, legacy runtime value, Go callback, `any`, union-name
branch, named-container discriminator, or non-primitive nominal fast path. Its
validator rejects duplicate and unknown records, bad windows and arity, cycles,
unresolved parameters, duplicate conformances, missing and ambiguous members,
invariant generic mismatches, wrong expected members, incompatible value
carriers, dynamic sites retaining static records, truncated bytes, and trailing
bytes.

All 14 static injections return the original `semanticabi.Cell` bit-for-bit.
They perform no allocation, boxing, wrapper creation, conversion, or ordinary
interpreter crossing. Primitive immediates retain their native semantic
carrier and nominal values retain their shared definition/instance identity.
Source evaluation occurs once, roots remain enumerable, and closing the source
root allows complete collection. The dynamic site rejects before source
evaluation or heap mutation.

## Gates

Model, codec, exact source/corpus inventory, malformed-record, identity,
roots, cleanup, order-independence, and dynamic pre-start tests pass three
times. All four governing programs preserve tree-walker/legacy-bytecode parity
three times. All 284 fixtures pass in 16 bounded parity batches. Semantic ABI,
semantic runtime, driver, typechecker, and CLI-selection packages pass. Both
canonical stdlib modes pass, including PersistentMap and its collision paths.

M5AI's complete-corpus and benchmark-admission reports regenerate identically.
Admission therefore remains 29,174 flow / 83 preflight functions with 56
reachable and 27 unreachable rejections. The external 66-application set is
unchanged, so no A/B timing or performance claim is triggered.

All work used bounded Go memory and disk-backed `/var/tmp`; the stdlib scratch
directory was removed by its cleanup trap and no recent Able task scratch was
left behind. The repository-wide wrapper retains the previously recorded
historical compiled-census/current-frontier content-hash mismatch. This
feasibility tranche does not modify that closed compiled evidence.

No production compiler, canonical stdlib, semantic runtime, legacy
interpreter/runtime, language, dependency, named non-primitive,
benchmark-specific, default-selection, or WASM change was made.

## Next

Complete M5UAI: implement the authorized general union-injection assignability
rule in the live semantic program image.

Why: M5CF proves that all 14 representative source sites can select union
membership structurally while preserving their existing carrier, but the four
governing functions still preflight in production.

What it entails: freeze canonical union member/type-argument references in the
numeric program image; teach move validation to accept a uniquely selected
member after invariant substitution and interface conformance; keep execution
as the original cell move with no union box; reject ambiguous, missing, and
dynamic cases before execution; then renew repeated live execution, full
parity/stdlib, corpus admission, and any newly admitted external benchmark A/B
gate. No Result/Option, PersistentMap/HAMT, union-name, or other non-primitive
nominal branch is allowed.

Why it matters: this should remove the next largest repeated static boundary
without adding runtime work. It directly advances the bytecode performance
mission by keeping primitive and nominal values in their native/shared Go
carriers and avoiding the compiled/interpreted boundary entirely.
