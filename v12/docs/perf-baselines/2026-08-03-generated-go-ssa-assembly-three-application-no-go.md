# Generated Go/SSA/assembly three-application gate: no-go

Date: 2026-08-03

## Decision

Close this tranche with no compiler, generated-runtime, interpreter, bytecode
VM, canonical-stdlib, language, dependency, benchmark, frozen-workspace, or
WASM production change.

The optimized instruction differences in Fib and Matrix Multiply do not belong
to one exact lowering rule:

- Fib's successful recursive path pays for Able's checked `i32` result
  addition and the native `*__ableControl` failure result from each recursive
  call.
- Matrix Multiply's numeric inner loop is direct `f64` arithmetic. Its extra
  work is native-Array row/slice access, `i32` index widening, bounds/error
  semantics, and the source program's capacity-plus-push construction.

QuickSort was rebuilt as the required unlike generated-hot census application.
It contains Fib's checked-integer/control shapes and Matrix's native-Array
shapes, but it cannot make either rule present in the missing side of the
Fib/Matrix pair. The exact material three-application instruction-rule
intersection is therefore empty. No candidate entered A/B/Go measurement.

## Product integrity

Fib, Matrix Multiply, and QuickSort were rebuilt with `--no-fallbacks` under
the current dirty-tree compiler. All three public-verifier smokes passed. Each
generated module resolves 96 packages and omits
`able/interpreter-go/pkg/interpreter`.

| Application | Argument | Able source SHA-256 | Generated `compiled.go` SHA-256 |
| --- | --- | --- | --- |
| Fib | `45` | `96683db985102a2ae6d82919b95c1da572febe499cccd2490971dcd9647019cd` | `3eaf44e3c411f57f8e0a22817c5b43c97588eec0df54302a51d1e2c4a7ed8782` |
| Matrix Multiply | `1000` | `ac3f407e202dd793db41431eb7b5b26e0c60472583e552624bad5ceca404c123` | `153ac9c84d1c4999f2b649c75656f409fed73ebe20d6442dc603b81e598eeefa` |
| QuickSort | `numbers.txt` | `13dc68cc43b87d80d21943a45ca24f0722614f3b151f2ed26ef4f1025b103338` | `9491a578dd127058df8ef71b94c4ca5fd083d0f508ed773aaddc99e5e789b230` |

The generated files are path-sensitive build artifacts, so their fingerprints
are evidence for this inspection rather than corpus identity claims.

## Fib classification

The emitted hot function is already primitive-native:

```go
func __able_compiled_fn_fib(n int32) (int32, *__ableControl)
```

The two recursive arguments lower to direct `int32` subtraction. The generated
body contains no interpreter call, `runtime.Value`, boxing, allocation, or
runtime dispatch. The remaining successful-path differences from the Go
reference are:

1. each recursive call returns a control pointer and is followed by a nil test;
2. the two `int32` results are sign-extended and added as `int64`;
3. the sum is checked against the `i32` range before narrowing;
4. the successful return clears the control result.

These operations implement required Able behavior. Ordinary fixed-width Able
addition raises `OverflowError`; the public Go reference's `int32` addition
wraps. The compiler cannot remove the check merely because the measured
invocation uses `45`, since `fib` remains callable with other runtime inputs.

The normal optimized functions are:

| Function | Text bytes | Static instructions | Static branches | Static calls |
| --- | ---: | ---: | ---: | ---: |
| generated Able `fib` | 229 | 68 | 6 | 6 |
| Go reference `fib` | 84 | 27 | 3 | 3 |

Static counts include cold overflow, failure-frame, and stack-growth paths and
are not dynamic instruction claims. They show why source/SSA/assembly—not a
new runtime profile owner—was the correct level of inspection. The inliner
reports the recursive Able function at cost 414; the Go reference is also
recursive and remains out of line.

## Matrix Multiply classification

The emitted hot function uses native carriers:

```go
func __able_compiled_fn_matmul(
    a *__able_array_array_f64,
    b *__able_array_array_f64,
) (*__able_array_array_f64, *__ableControl)
```

Its innermost multiply/accumulate is direct `MULSD` plus `ADDSD`; there is no
boxed float, interpreter entry, dynamic dispatch, or helper call in the hot
iteration. The relevant differences from the Go reference are instead:

- Able indexes with `i32`, requiring sign extension to the host slice index;
- `Array.get(...)!` preserves Able bounds/failure behavior for both row
  operands;
- the loop bound is the outer matrix length, so the compiler cannot assume
  every row has that length for a potentially ragged `Array (Array f64)`;
- native Array carriers are pointer wrappers around Go slices, so row
  data/length fields are loaded through those wrappers;
- `Array.with_capacity(n)` plus `push` has length-zero/append semantics, while
  the Go reference uses `make(..., n)` and indexed assignment.

The normal optimized functions are:

| Function | Text bytes | Static instructions | Static branches | Static calls |
| --- | ---: | ---: | ---: | ---: |
| generated Able `matmul` | 1,765 | 398 | 40 | 29 |
| Go reference `matmul` | 812 | 189 | 27 | 15 |

Again, the static totals include cold capacity, bounds-error, `growslice`,
write-barrier, and stack-growth paths. The hot multiply/add itself is already
the same native instruction pair as Go. Hoisting a potentially failing access,
changing a capacity-only Array to a length-`n` Array, or assuming rectangular
rows would change general Able evaluation/error semantics and is not an
admissible optimization from this evidence.

## Third-application census

QuickSort is an unlike generated-hot application and an established
Go-competitive row. The corrected strict corpus reports 1.943 seconds for
Able versus 2.7157 seconds for its Go reference, or 0.7155x the Go time.
Historical owner evidence places the generated QuickSort body and swap work on
the material path.

Its current generated source and assembly confirm:

- checked `i32` increment/decrement and checked midpoint arithmetic;
- native-Array index/read/write paths and `i32` index widening;
- control-pointer tests after swap and recursive calls;
- no interpreter dependency or dynamic carrier in the generated QuickSort
  signature.

The generated `quicksort` function is 837 text bytes with 221 static
instructions, 38 branches, and 15 calls. These counts are descriptive, not a
reason to optimize a row that already exceeds its Go reference.

| Exact lowering/instruction class | Fib material | Matrix material | QuickSort material | Decision |
| --- | --- | --- | --- | --- |
| checked fixed-width integer result arithmetic | yes | no; hot arithmetic is `f64` | yes | reject: absent from Matrix |
| control-pointer tests after compiled calls | yes | no repeated call in hot inner loop | yes | reject: not material in Matrix; broad ABI route is closed |
| native-Array wrapper/index/bounds work | absent | yes | yes | reject: absent from Fib |
| `i32`-to-host-index widening | absent | yes | yes | reject: absent from Fib |
| capacity-plus-push append mechanics | absent | yes | parsing only, not QuickSort hot body | reject: not three-way |

There is no exact row marked material in all three.

## Artifact evidence

Go 1.26.5 normal optimized builds produced SSA HTML and `go tool objdump`
artifacts for the Able and Go Fib/Matrix functions. Their SHA-256 fingerprints
are recorded in the adjacent JSON. The temporary artifacts are deliberately
not retained: the hashes, instruction classification, generated-source
fingerprints, and verifier/dependency results are the compact durable evidence.

The source comparison uses the corrected corpus measurements rather than a
new timing claim:

| Application | Able mean | Go mean | Able/Go time |
| --- | ---: | ---: | ---: |
| Fib | 3.7180 s | 3.4306 s | 1.0838x |
| Matrix Multiply | 1.2250 s | 0.9772 s | 1.2536x |
| QuickSort census control | 1.9430 s | 2.7157 s | 0.7155x |

No timing A/B was admitted because no production candidate cleared the
instruction-rule intersection.

## Host and safety

All builds were serial and disk-backed under `/var/tmp`. Able product builds
were wrapped in a user cgroup with `MemoryHigh=4G` and `MemoryMax=6G`; the
smaller reference/SSA diagnostic builds retained the Go process guards.
Go processes used `GOMEMLIMIT=1GiB`, `GOGC=50`, and `GOMAXPROCS=1`. This was
especially important because swap was already nearly full and an unrelated
MarketLab compression process was active. No process was killed and no memory
warning occurred.

## Next

Build semantics-aligned handwritten Go controls for the Fib and Matrix hot
functions while retaining the existing public idiomatic Go references.
Preserve Able's checked overflow, control/error result, Array length/capacity,
ragged-row, and bounds behavior in those diagnostic controls. Compare
generated Able, semantic-control Go, and public-reference Go with assembly and
at least five quiet balanced verifier-backed runs.

Why: this tranche shows that the two durable gaps are not one compiler rule,
and several of the extra instructions implement semantics the current Go
references do not share. A semantic control separates unavoidable language
contract cost from avoidable code-generation cost.

What it entails: write minimal diagnostic Go equivalents of the hot functions,
add overflow/error/bounds parity cases, inspect optimized SSA/assembly, and
measure three-way cohorts without changing canonical benchmark inputs or
production code. Admit a compiler candidate only for the residual generated
overhead beyond the semantic control and only if that exact residual is
material in a third unlike application.

Why it matters: the 95%-of-equivalent-Go goal needs an achievable,
semantics-equivalent denominator. This comparison will tell us whether Fib and
Matrix still expose compiler overhead or whether their remaining public gap is
the cost of stronger Able semantics/source operations.
