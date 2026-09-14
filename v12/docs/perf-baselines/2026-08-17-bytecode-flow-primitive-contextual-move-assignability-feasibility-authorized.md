# Bytecode Flow Primitive Contextual Move Assignability Feasibility Authorized

Date: 2026-08-17

Decision: authorize live general checked contextual primitive constant-carrier
lowering. Retain only the test-owned primitive model, exact source-current
inventory, and this decision. No production lowerer, validator, image,
executor, interpreter, compiler, stdlib, language, dependency, selection, or
WASM change was made in this feasibility tranche.

## Immediate question

The renewed corpus ranked `primitive-contextual-move-assignability` first with
five reachable rejections across four programs and three unlike families. The
question was whether these are legal contextual literal types lost during flow
construction, or whether admitting them would silently add broad numeric
coercion.

They are legal contextual literal types lost during flow construction. The
typechecker records the exact carrier selected for each unsuffixed integer
literal after its fit check. The standalone flow lowerer instead reads only the
literal's syntactic suffix, so an unsuffixed literal is emitted as `i32` even
when its checked context has already selected `i64` or `i8`. The following
strict move then correctly rejects the mismatched frozen register types.

The validator must remain strict. An ordinary `i32` value is not implicitly
assignable to `i64` or `i8`; only the checker-owned literal fact authorizes
construction of the constant in another primitive carrier.

## Exact inventory

Three complete corpus reports are byte-identical at SHA-256
`6c51b47e63f91fbfc648556f4162f7630e76262a73cdaaccefd74c189dd293d5`.
The corpus remains at 46,993 flow functions, 353 preflight functions, 118
reachable rejections, 235 unreachable rejections, and 243 frozen fixtures.

The owner contains ten rejected functions: five reachable and five
unreachable. The five reachable rows are:

- `06_01_literals_numeric_contextual` / `main`: `i64 <- i32` for the checked
  unsuffixed `3_000_000_000` assigned to `wide: i64`;
- `06_12_04_stdlib_numbers_bigint` / `bigint_to_i64_with_limit`:
  `i64 <- i32` for the checked unsuffixed zero return;
- `06_12_05_stdlib_numbers_biguint` / `biguint_sub`: `i64 <- i32` for the
  checked unsuffixed zero assigned to `borrow: i64`;
- `06_12_05_stdlib_numbers_biguint` / `biguint_to_i64_with_limit`:
  `i64 <- i32` for the checked unsuffixed zero return; and
- `07_13_explicit_invariant_reconstruction` / `main`: `i8 <- i32` for the
  checked unsuffixed seven assigned to `small: i8`.

The five unreachable rows are the analogous checked `i64` zero initializers
in `bigint_add_abs`, `bigint_mul_abs`, `bigint_sub_abs`, `biguint_add`, and
`biguint_mul`. Every one of the ten source literals is syntactically
unsuffixed, has exactly one checked contextual type, and retains the same
literal value in the typechecker's inference map. No row is an ordinary value
widening, explicit-suffix conversion, nominal move, or dynamic boundary.

## Test-owned proof

The deterministic version-1 model contains nine type records and five legal
facts in 1,145 JSON bytes. Its legal facts cover wide and narrow signed
integers, an unsigned integer, integer-to-float contextual adoption, and
alias-normalized primitive identity. It authorizes a non-identity move only
when all of these hold:

1. source and destination canonicalize to native primitive carriers;
2. the source has unsuffixed integer-literal provenance;
3. exactly one checked context selected the resolved carrier;
4. the resolved carrier is the destination carrier; and
5. the literal fits the selected integer carrier, or targets the language's
   legal `f32`/`f64` integer-literal context.

The model rejects ordinary numeric widening, explicit-suffix widening, signed
overflow, unsigned underflow, ambiguous context, forged resolution, direct and
aliased nominal targets, alias cycles, unknown type IDs, and missing literal
data. Canonical primitive alias identity is legal without conversion; aliases
to nominal types gain no primitive rule.

The exact ten-row source inventory encodes in 3,297 bytes and repeats
identically three times. It independently checks the source AST, checker
inference fact, current rejection, frozen function reachability, and exact
reachable pair census of four `i64 <- i32` plus one `i8 <- i32`.

## Authorized live shape

The live tranche may carry exact typechecker facts for literal AST nodes into
flow construction. Program lowering must filter those facts to recognized
primitive `IntegerType`/`FloatType` results and syntactically unsuffixed integer
literals. Flow constant emission may then encode the load's type, tag, format,
and data directly in that checked native carrier, including compile-time float
rounding required by the language.

Missing, conflicting, explicit-suffix, out-of-range, dynamic, or non-primitive
facts must fail closed or retain the existing path. Primitive aliases may
canonicalize only through the existing transparent alias rules. The live
change does not authorize relaxed move validation, a runtime conversion
instruction, boxing, callbacks, interpreter crossings, or nominal-name
special cases.

## Verification and scope

- focused model, corruption, and exact inventory tests pass three times;
- all semantic ABI packages pass; program lowering is the longest at 48.580
  seconds;
- semantic runtime passes in 22.741 seconds, typechecker in 0.026 seconds,
  driver in 0.010 seconds, and CLI in 59.468 seconds;
- all 284 fixture parity rows pass in 16 bounded batches, slowest 2.925
  seconds;
- canonical stdlib tree-walker passes in 24 seconds and bytecode in 15
  seconds;
- the new test file is below 1,000 lines and every test remains below one
  minute;
- work used disk-backed `/var/tmp`, at most two Go workers, and a 2 GiB limit;
- production behavior and the same 12 admitted external applications are
  unchanged, so no equivalent-language A/B timing was triggered.

## Next recommendation

Next implement M5CI live general checked contextual primitive constant-carrier
lowering.

Why: the proof establishes that the widest current owner is lost checked type
information, not a missing numeric conversion rule.

What it entails: freeze exact primitive literal carrier facts from the
typecheck result into per-module flow options; emit unsuffixed integer literals
directly as their checked integer or float constants; preserve strict move
validation and alias normalization; add malformed/missing-fact, explicit
suffix, overflow, nominal, execution, zero-crossing, corpus, application,
fixture, and stdlib guards; and run A/B timing only if an external application
becomes newly admitted.

Why it matters: this converts five reachable preflight boundaries into native
primitive flow without creating any runtime conversion or interpreter
crossing, advancing Able's single-owner bytecode path while preserving its
type semantics.
