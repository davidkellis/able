# Type-directed method lookup and argument-position inference

Date: 2026-11-09. Status: spec approved (`6c35ec1e`); implemented
2026-11-10 except Graal block-scoped imports (see "Implementation").
Widening to the expected type approved and added 2026-11-10 (`6706837b`; see
"Widening to the expected type").

## What the spec now says

1. **Method lookup (§7.4.3, §7.7, §9.4, §13.4).** For `value.m(...)` the
   candidates are:
   - inherent methods from every *visible method set* of the receiver's
     canonical type. A method set is visible when declared (a) in the package
     that defines the receiver's nominal type, (b) in the current package, or
     (c) in a package imported at the call site in any form (selective,
     wildcard, plain/alias package import), directly or via re-export. The
     method's name need not be in scope. Primitive/kernel types are defined
     by `able.kernel`; other packages' method sets on them use (b)/(c);
   - interface methods whose impls are in scope (unchanged);
   - free/UFCS functions only when their name is in scope (unchanged).
   A definition reachable both by name and through a method set counts once.
   After specificity, on an exact tie, a function whose name is bound at the
   call site wins over methods visible only through their method set.
   `Type.m(receiver, ...)` considers only `Type`'s visible method sets.
   Bare calls `m(value)` still need `m` in scope.
2. **Inference (§4.1.6, §4.1.7, §7.1.4, §7.7).** A generic call in argument
   position gets the enclosing parameter type as its expected type once that
   type is fully known (receiver/explicit type args/earlier arguments), and
   only if all remaining overload candidates agree on it. If the expected
   type is an interface `I A…` and the call returns nominal `N T…`, solve
   through the single most-specific visible `impl I B… for N P…`. Argument
   types bind first; the expected type fills the rest and must agree;
   unsuffixed literals stay pending until then. If the result under those
   bindings does not fit the expected type, inference is repeated with the
   expected type first and the arguments converted into it (added
   2026-11-10, below).

## Current behavior (all implementations)

Checker (`pkg/typechecker/member_access.go:818` `allowMethodSetsForMember`)
and runtime (`pkg/interpreter/interpreter_method_resolution.go`,
`resolveMethodCallableFromPool`, `allowInherent` near line 543) share one
heuristic: if the *method name* or the *receiver type name* is in scope, all
method sets for the type (from any package) are candidates. Local functions
and inherent methods are merged into one overload set; identical signatures
give a runtime `Ambiguous overload for m` (line ~685 and
`eval_expressions_calls_overloads.go`), while the checker accepts. Method-set
declaring packages are not tracked. `lookupMethod` is in
`member_access_methods.go:8`. Graal resolution lives in `cmd/ablegraal`
(start with `lower_iface.go`, `lower_impl_generic.go`; not yet explored).

Probe (package `shapes` = subdirectory `shapes/` of a project whose
`package.yml` has `name: proj`; import as `proj.shapes`):

```able
## shapes/shapes.able (no package line; directory name is the package)
struct Widget { value: i32 }
methods Widget { fn bump(self: Self) -> String { "shapes" } }

## case.able
import proj.shapes.{Widget}
fn bump(w: Widget) -> String { "app" }
fn main() -> void { w := Widget { value: 1 }; print(w.bump()) }
```

| Form | Today | Required |
|---|---|---|
| `w.bump()` with local `bump` | checker ok, runtime "Ambiguous overload" | `"app"` |
| `bump(w)` | `"app"` | `"app"` |
| `w.bump()`, no local `bump` | `"shapes"` | `"shapes"` |
| `import proj.shapes` (alias only), `w.bump()` | error (fixture below) | `"shapes"` |
| `shapes.bump(w)` | `"shapes"` | `"shapes"` |
| `{bump::lib_bump}` then `w.lib_bump()` | `"shapes"` | `"shapes"` |
| `Widget.bump(w)` | error "function expects 0 arguments, got 1" | `"shapes"` |
| `do { import proj.shapes.{bump}; w.bump() }` | checker "unsupported statement *ast.ImportStatement" | `"shapes"` |
| `x: ?i32; expect(x).to(eq(5))` | "EqMatcher i32, expected Matcher i32?" | ok |

## Work order and acceptance

1. Checker: track each method set's declaring package and the packages
   imported per scope; implement the visibility rule, dedupe, tie-break,
   `Type.m(receiver)` and block/function-scoped imports.
2. Go runtimes (tree-walker + bytecode share the resolver): same rule and
   tie-break; keep the bound-method cache keyed correctly.
3. Graal (`cmd/ablegraal`): same rule in static and dynamic lowering.
4. Checker inference per (2) above.
5. Fixtures: flip `v12/fixtures/ast/errors/method_scope_missing_import`
   (alias import then `inst.bump(1)`) to a positive fixture; add negatives for
   `bump(inst)` without the name, ambiguity between two non-local method sets,
   and private methods; add exec fixtures for the table above (all runtimes).
6. Stdlib (`../able-stdlib`): make `RaiseErrorMatcher` generic over the
   callable result; fix remaining genuine test bugs (`!` in void callbacks,
   `BeWithinMatcher` types). Goal: the stdlib suite passes strict checking and
   runs on tree-walker, bytecode and Graal. Baseline: 525 diagnostics —
   372 matcher inference, 90 `raise_error`, 36 method visibility
   (`Array … has no member len`), 27 `!` propagation.

## Running the checks

- Stdlib override: `export ABLE_HOME=$(mktemp -d)` then
  `able override add https://github.com/davidkellis/able-stdlib.git /home/david/sync/projects/able-stdlib`
  (`go build -o /tmp/able-tw ./cmd/able`). Without it, the stale cached
  v0.1.0 in `~/.able` is used silently.
- Stdlib suite: `cd ../able-stdlib && ablegraal test --list tests` (or
  `able test tests`) — reports the strict diagnostics.
- Graal suite: `env -u JAVA_TOOL_OPTIONS ABLE_HOME=… ABLEGRAAL=<binary>
  go test -count=1 -timeout 300m ./cmd/ablegraal` inside a
  `systemd-run --user --scope -p MemoryMax=3G -p MemorySwapMax=0` scope
  (~1 h; baseline 1746/1747, `TestMatchesGoCompiler` fails). Do not use
  `run_bounded.py` for it: it injects `JAVA_TOOL_OPTIONS` and tests require
  empty JVM stderr.
- `pkg/interpreter` exceeds an hour as one process; run it by `-run` groups.

## Implementation (2026-11-10)

All three implementations now follow the probe table above (Graal except the
block-import rows). Shared rules, as implemented:

- **Visible method sets.** A method set records its declaring package and
  whether that package declares the target's struct/union/interface (the kernel
  counts as declaring every type it has methods for). Visible: the current
  package, packages imported in scope (any form), the declaring package of the
  type, and dependencies of an imported package that re-exports the type
  (exposes it without declaring it, e.g. `type Range = KernelRange`). Method
  sets of merely transitive dependencies are hidden; private methods stay in
  their package. Impl visibility is unchanged (still transitive).
- **Name tie-break.** A free function bound by name wins an equally specific
  inherent method. Inherent methods reachable by name (selective import of a
  method name, wildcard import) get no priority. The checker and Go runtime
  approximate "equally specific" as: same parameter count and the function's
  receiver parameter has the method target's nominal type (a bare type
  parameter loses); Graal requires the remaining signatures to be equally
  specific in both directions (incomparable signatures stay ambiguous).
- **Interface default bodies (Graal).** A default method is lowered once per
  concrete `Self`, but its body is checked with `self: Self`, a type
  parameter. A call on a `Self`-typed receiver that names a method of the
  default's interface (or a base) therefore takes no inherent candidates of the
  concrete type. Without this, `impl Iterable char for String` used String's
  inherent `iterator() -> Iterator u8` inside the `each` default once the
  defining package's method set became visible everywhere.
- **`Type.m(receiver)`** selects a `Self` method unbound from `Type`'s method
  sets only; `Type.f` never takes free functions.
- **Block imports.** Checker: names bind in the block environment and the
  package's method sets/impls are added until the block ends. Go runtime:
  imports evaluated in a non-package environment are recorded per environment
  and consulted by walking the call-site environment chain (results under such
  scopes are not cached). The loader now loads packages imported only inside
  functions.
- **Name-based nominal identity.** The checker identifies nominal types by
  name, so other packages' method sets targeting a type name that the current
  module declares are excluded (a local `struct Channel` no longer picks up the
  kernel's `methods Channel T`). The runtime and Graal compare declarations.
- **Argument-position inference.** The checker resolves the callee before
  checking arguments; a call argument is checked with the parameter type as
  expected type when that type is fully known after explicit type arguments,
  receiver bindings and earlier arguments (overloads must agree after arity
  filtering). An expected interface application is solved through the single
  most-specific visible unnamed impl (a tie binds nothing). Expected types only
  fill unbound or pending-literal parameters.

Consequences found while testing:

- Kernel method sets were previously invisible to the checker in user modules,
  so calls on `Array`/`String` values often degraded to unknown types and were
  not checked. They are now checked; 13 exec fixtures and 14 stdlib test
  diagnostics cleared, and one stdlib source file needed an explicit
  `import able.collections.array` (`src/io.able`, `push_all`).
- `Array.get`/`set` returning `?T`/`!void` live in `able.collections.array`;
  the `Index`/`IndexMut` impls in the same package are still visible
  transitively. A module that stops seeing the method set silently gets
  `Index.get -> !T` instead, so an out-of-range `get` raises rather than
  returning `nil` and `case nil` arms stop matching. Found by checking the
  whole stdlib with those impls removed: `src/term.able`,
  `tests/list.test.able` and `tests/text/string_methods.test.able` now import
  `able.collections.array`.
- `expect(x).to(eq(v))` was an error when `v` binds `T` to a narrower type
  than `x` (`eq(nil)` or `eq("s")` for `x: ?String`, `eq(Less)` for an
  `Ordering`); the stdlib tests had ~70 such calls. Resolved by widening,
  below.

Full `./cmd/ablegraal` suite at `54631911`: only the known baseline failure
(`TestMatchesGoCompiler` arrayreserve/arrayslot) remains.

## Widening to the expected type (2026-11-10)

Rule (§7.1.4, §4.1.6, §7.7): arguments bind first. If the call's result under
those bindings is not assignable to the expected type, inference is repeated
with the expected type first (explicit type arguments and receiver bindings
stay fixed; an expected interface goes through the single most-specific
implementation) and the arguments bind only what is left. The repeat is used
when every argument converts into its substituted parameter (union, nullable
or interface upcast) and the new result fits. Results that already fit keep
their argument bindings, so no program that checked before changes meaning.
It runs after overload selection, on the selected candidate only.

```able
xs: Array ?String := wrap("a")   ## T = ?String (Array String does not fit)
y: ?String := identity("a")      ## T = String (the String result fits)
expect(s).to(eq(nil))            ## s: ?String; EqMatcher ?String
m := eq("a")                     ## no expected type: EqMatcher String
```

Implementation:

- Checker: `pkg/typechecker/expected_widening.go`, called at the end of
  `instantiateFunctionCall`. Overload candidates are instantiated with
  widening suppressed; `instantiateSelectedOverload` repeats instantiation for
  the winner. When the expected type is an interface and the result a
  different nominal, only the implementation rule may bind (plain structural
  unification would pair `Pair A B` with `Matcher ?i32` by position).
- Graal: `cmd/ablegraal/expected_call_types.go`. Graal had not received the
  2026-11-09 argument-position rule either: method-call arguments were emitted
  without an expected type, an expected interface never bound a call's type
  parameters, and an unsuffixed literal did not adopt a resolved nullable
  parameter (`expect(x).to(eq(5))` with `x: ?i32` failed to compile). All
  three now follow the spec, and `specializationArgumentTypes` applies the
  widening retry.
- Go runtimes: a generic struct's runtime type arguments were rebuilt from its
  field values, so `EqMatcher T { expected }` inside `eq<?i32>(5)` became
  `EqMatcher i32` and was rejected by a `Matcher ?i32` parameter, even with an
  explicit type argument. Struct literals now resolve their type arguments
  against the enclosing generic call's runtime type bindings, and nullable,
  union, result and function bindings are representable
  (`runtime.TypeRefValue.Type`).

Full `./cmd/ablegraal` suite at `2e6d2b55`: only the known baseline failure
(`TestMatchesGoCompiler` arrayreserve/arrayslot), plus
`TestDynamicCanonicalArrayMethodsRetainDefinition`, whose JVM was killed while
the Go suites shared the machine; it passes alone.

Effect: stdlib test diagnostics 112 → 60 (`able test --list tests`). All
narrower-`eq` cases cleared except `expect(values.find(...)).to(eq(nil))`,
where the checker does not know `find`'s element type (`Unknown?`), so there
is no fully known expected type to widen to.

Tests: `pkg/typechecker` `TestArgumentPositionInference` (widening cases,
including ones that must stay errors); `cmd/ablegraal`
`TestExpectedTypesReachGenericCalls`,
`TestExpectedTypeWideningSharedFixture`; exec fixture
`07_01_04_expected_type_widening` (both Go runtimes and Graal).

Tests: `pkg/typechecker` `TestMethodSetVisibility`,
`TestArgumentPositionInference`; `pkg/interpreter`
`TestMethodSetVisibilityRuntimeWithoutTypecheck`,
`TestMethodCallWithPackageAliasImport`,
`TestDynamicMethodScopeDefiningPackage`; `cmd/ablegraal`
`TestMethodSetVisibility*`, `TestDefaultBodySelfCallsUseInterfaceMethod`; exec fixtures `09_04_method_set_visibility`,
`09_04_method_set_visibility_diag`, `09_04_method_set_block_imports`; AST
fixture `functions/method_scope_package_alias_import` (was
`errors/method_scope_missing_import`).
