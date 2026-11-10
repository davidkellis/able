# JVM local array scalar replacement

Date: 2026-10-23

## Motivation and boundary

The dynamic-call pilot retained 48 allocated bytes per iteration in its
four-element integer array kernel. JVM method linking was already direct;
the remaining object was the backing storage. Graal can remove some object
allocations through escape analysis, but this measured variable-index shape
kept its backing array.

The compiler now recognizes a conservative class of non-escaping array
literals and represents their elements as ordinary typed JVM locals. This
is an optimization of the language's Array literal/indexing kernel, not a
rule for a named non-primitive nominal type or a particular program. The
same rule works for primitive and reference elements and arbitrary literal
widths within JVM resource budgets. User structs, containers, interfaces,
and generic nominal types retain their shared translation rules.

## Eligibility proof

- The declaration is directly in the function body and initializes a
  nonempty literal. The declaration precedes every use and its initializer
  does not refer to the array being declared.
- Every occurrence of that binding is the declaration target, an indexed
  load/store receiver, or a zero-argument `size`, `len`, `capacity`, or
  `is_empty` call.
- The binding is not captured, passed, returned, aliased, reassigned,
  resized, used in compound index assignment, or observed through another
  operation. Deferred execution, placeholders, and unknown syntax reject
  eligibility. The ordinary representation remains available without a
  semantic fallback to another interpreter.
- The use audit visits exported canonical AST children, including maps and
  fixed arrays. Only known synchronous evaluation contexts are accepted.
- The plan accounts for typed locals, per-site index temporaries, existing
  scratch storage, and a conservative bytecode growth budget. Over-budget
  plans use ordinary arrays. These limits follow the current assembler's
  local-index and branch constraints, not benchmark sizes.

Array identity cannot be observed under this proof. Elements keep their
normal carriers and reference identities. An array used as an element can
still escape; removing its containing local array does not copy that element
or change its identity. Captured and aliased arrays keep ordinary shared
storage. No thread-local pool or shared scratch array is introduced.

## Lowering

Initialize typed element/scratch locals at method entry for JVM verification.
Evaluate literal elements in source order and store their values in the
element locals. Skip constructing the otherwise-unused array binding.

Constant valid indexes become direct local loads/stores. Runtime indexes
retain full `i64` negative/upper-bound checks. Small arrays use a balanced
decision tree; arrays with at least 16 elements use a JVM `tableswitch`.
Boolean arrays with 16–64 elements use one packed primitive long and checked
bit selection/mutation. These rules depend on cardinality and primitive
representation, never on a nominal container or application name.
Reads preserve any outer expression operands on
the JVM stack; writes use distinct per-site temporaries so nested operations
cannot overwrite an outer operation's state. Metadata calls return the
literal length/capacity, and nonempty literals report false for `is_empty`.

Bounds failures construct the same `IndexError` payload (`index`, `length`)
and use the existing Able raise mechanism. Invalid large `i64` indexes never
truncate to JVM `int` before checking.

Packed booleans preserve element evaluation order, including nonconstant
initializers. Tests visit every bit through index 63, mutate and reread it,
exercise the high sign bit, and reject negative/large indexes before any
shift. The same escape/use proof excludes captured or aliased arrays.

The all-array switch experiment was rejected: it improved the 17-element
numeric kernel but regressed smaller arrays, especially booleans. Independent
wide boolean/reference kernels then exercised the representation policy;
raw experiments and final retained results live in the dated performance
records. Their remaining native Go gaps remain completion failures.

The tests exposed an inherited evaluation-order mismatch: normal index
assignment evaluated its receiver/index before its RHS. Spec 5.3 requires
RHS evaluation first. Both ordinary and scalarized index assignment now
evaluate the RHS once into a per-site typed temporary, then resolve the
receiver/index and perform the write. Plain field mutation likewise evaluates
the RHS before its receiver. This preserves behavior when the RHS replaces
the target binding. Compound assignments remain part of the conformance
inventory; this pass conservatively rejects compound array uses.

## Runtime helper reuse

Every compiler process previously invoked `javac` to rebuild immutable `Dyn`
helper classes, including processes launched by runtime definitions. Those
classes now use a persistent cache keyed by embedded Java source contents,
compile policy, resolved launcher/content, toolchain identity, and relevant
JVM/javac environment options. Helpers target Java 21 and disable annotation
processing; generated user methods are still compiled anew.

For installed JDKs the identity includes release/build metadata and module
image size/modification time, avoiding a JVM launch just to check a cache.
Custom launcher scripts use `javac -version` as well as their own contents.
An installed toolchain update, changed wrapper, helper change, option change,
or protocol change selects a different entry.

Cache entries validate their key, ZIP CRCs, class headers, and required class
set. Corruption triggers rebuilding. Writers publish complete archives with
an atomic rename; concurrent cold compilers may duplicate work but cannot
publish a partial entry. A cache read/write failure leaves compilation
functional. This caches immutable infrastructure, never Able source results,
function definitions, or dynamic lookup targets.

Configuration: `ABLEGRAAL_RUNTIME_CACHE` selects an isolated cache directory;
otherwise use the user's cache directory under `able/graal/runtime`.
`ABLEGRAAL_JAVAC` selects an explicit Java compiler. Runtime definition and
redefinition continue to use the current Able compiler and publish fresh
user code through the existing symbol registry.

## Evidence and limitations

`array_scalar_test.go` covers indexed mutation, nested reads/writes, metadata,
literal/RHS/index evaluation order, huge/negative bounds, reference identity,
nested arrays, heap fallback, captures, aliasing, resizing, reassignment,
compound-use fallback, and local-budget fallback. Supported numeric/escape
cases compare with Go-generated programs. Boolean/reference and typed bounds
cases use spec-based outputs where the Go backend still needs a missing
interpreter bridge or fails to rescue a native index error.

The subsequent straight-line forwarding pass reuses a scalar store's RHS
for a proven identical later read. Its purity, immutability, effect, capture,
and bounds rules are documented in `graalvm-lexical-values-conformance.md`.
The `2026-10-23-graal-lexical-values` A/B compiler control disables only that
pass; its raw measurements preserve every remaining native Go miss.

Cache tests use separate compiler processes and real generated programs.
They check hits, source-program changes, compiler identity changes,
corruption, unavailable directories, and concurrent publication.

Measurement records are under `v12/docs/perf-baselines/` with the
`2026-10-23-graal-local-array-scalar`, `graal-runtime-helper-cache`, and
`graal-array-and-cache` prefixes. Independent process cohorts alternate
implementation order and verify every checksum. Warming, first definition,
initial source compilation, steady execution, and allocation are separate.
These kernels do not establish application-wide native Go performance.

Next inspect generated/JIT machine code for wider scalar selections, bring
representative applications into the comparison, and complete the missing
numeric/dynamic/concurrency surfaces. Prefer shared lowering improvements;
do not add rules for a chosen literal length, input, or container name.

## References

- [Graal compiler and escape analysis](https://www.graalvm.org/latest/reference-manual/java/compiler/)
- [Graal indexed-load implementation](https://github.com/oracle/graal/blob/master/compiler/src/jdk.graal.compiler/src/jdk/graal/compiler/nodes/java/LoadIndexedNode.java)
- Language contracts: spec sections 5.3, 6.8, 6.10, and 12.
