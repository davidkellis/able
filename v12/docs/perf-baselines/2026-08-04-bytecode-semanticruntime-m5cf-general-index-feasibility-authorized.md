# Bytecode Semantic Runtime M5CF General Index Feasibility

Date: 2026-08-04

Decision:
**`authorize-live-general-index-program-image-implementation`**.

M5CF proves a production-neutral, language-wide `Index`/`IndexMut` model.
Frozen protocol targets, semantic cells, shared nominal identity, and
enumerated roots are sufficient for reads, writes, value-returning assignment,
compound assignment, and `IndexError` behavior without a live interpreter
conversion boundary.

M5CF retains no execution code and changes no engine selection. The
machine-readable record is
`2026-08-04-bytecode-semanticruntime-m5cf-general-index-feasibility-authorized.json`.

## Starting evidence

M5RC selected `IndexExpression` as the largest exact reachable program-image
gap: 19 occurrences in 17 verified programs from 10 fixture families. M5CF
does not treat that census as permission for an Array or other container fast
path. It models the language catalogue contract:

- `receiver[key]` invokes frozen `Index.get` and returns `!Value`;
- `receiver[key] = value` invokes frozen `IndexMut.set`, returning the assigned
  value after a successful `!void`;
- assignment evaluates the RHS first;
- receiver and key expressions are each evaluated exactly once;
- error results remain semantic values;
- mutation preserves receiver identity and alias visibility.

## Production-neutral model

The test-only model contains four frozen protocol functions, eight numeric
instructions, ten expression records, and eight static sites. Its records
contain only fixed-width numeric IDs, flags, counts, and numeric instruction
operands.

Each site freezes receiver, key, value, and result type IDs plus the required
program-function targets. Assignment sites validate both `Index.get` and
`IndexMut.set`, as required by the language contract, while successful plain
assignment invokes only `set`. Two unrelated numeric nominal receiver types
use distinct target IDs and the same executor operations. The executor never
checks a container or nominal name.

Receivers are semantic `StructInstance` cells using the retained shared
nominal layout. Arguments, registers, results, and errors remain semantic
cells in enumerated frame roots. Successful mutation updates the existing
generation-checked ObjectID. No AST pointer, `runtime.Value`, legacy
Environment, Go callback field, `any`, or container-name record participates
in the model.

The binary encoding round-trips deterministically. Reflection guards reject
non-image record carriers.

## Semantic proofs

The model proves:

- two aliases retain one ObjectID and observe the same indexed mutation;
- successful indexed assignment returns its RHS while `set` itself returns
  semantic `nil`;
- a second unrelated nominal receiver type follows the same operations through
  different frozen targets;
- compound assignment evaluates RHS, receiver, and key in that order, with
  each expression evaluated once;
- the RHS can mutate the key binding before the key is read, matching the
  governing RHS-first fixture;
- out-of-bounds reads and writes return semantic `IndexError` cells carrying
  index and length;
- failed writes are atomic and propagation preserves the Error cell identity;
- a dynamic index site fails preflight before evaluating receiver, key, or
  value and requires pre-start legacy-instance selection;
- every invoked target has enumerated frame roots, and closing scenario roots
  followed by collection leaves zero live objects and zero roots;
- ordinary crossings remain zero.

## Unlike-program verification

Six programs from five fixture families passed tree-walker/bytecode parity in
three repeated runs:

| Fixture | Coverage |
| --- | --- |
| `04_07_02_alias_generic_substitution` | generic aliases, reads, Result propagation |
| `06_01_compiler_compound_assignment` | RHS-first, single evaluation, read-modify-write |
| `06_01_compiler_index_assignment_value` | assignment expression returns RHS |
| `06_03_operator_overloading_interfaces` | user-defined `Index` and `IndexMut` |
| `06_08_array_ops_mutability` | alias identity, mutation, failed assignment |
| `11_03_rescue_rethrow_standard_errors` | `IndexError`, rescue, ensure, propagation |

The focused model passed three repeated runs under a 60-second timeout.
No production program-image, opcode, lowerer, executor, compiler, stdlib,
language, dependency, runtime/interpreter selection, named-container rule,
benchmark-specific behavior, or WASM path changed.

## Required next lane

Complete M5CI, the live general index program-image implementation.

This is next because M5RC proves the boundary is broad and M5CF proves the
representation and lifecycle are sound. M5CI will version the program image,
codec, validator, flow lowerer, and semantic executor for general frozen
`Index.get`/`IndexMut.set` targets and the three expression forms. It must
retain RHS-first single evaluation, semantic Result/Error behavior, nominal
identity, roots and cleanup, and pre-start rejection of dynamic targets.

M5CI must first execute the six governing fixtures with exact output and zero
ordinary crossings, then rerun representative/corpus admission and the full
bounded parity and stdlib gates. It may not contain Array-, HashMap-,
stdlib-container-, or other named nominal branches.

This work is important because the proven protocol boundary can admit many
currently preflight-only functions to the frozen semantic runtime. Only the
separate live implementation can establish that improvement and provide a
candidate for subsequent verifier-backed repeated A/B performance
measurement.
