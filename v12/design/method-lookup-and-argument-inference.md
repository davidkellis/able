# Type-directed method lookup and argument-position inference

Date: 2026-11-09. Status: spec approved and committed (`6c35ec1e`);
implementation not started. This note is the handoff for that work.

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
   unsuffixed literals stay pending until then.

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
