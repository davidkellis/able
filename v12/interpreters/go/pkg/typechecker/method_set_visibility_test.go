package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/parser"
)

// Method-set visibility and name precedence (§9.4). Each case is checked as a
// program: shapes defines Widget and its methods; other packages are optional.
// Return types distinguish which candidate was selected: shapes' bump returns
// String, every app-local bump returns i32.

const visibilityShapes = `package shapes
struct Widget { value: i32 }
methods Widget {
  fn bump(self: Self) -> String { "shapes" }
  private fn secret(self: Self) -> String { "secret" }
}
fn make() -> Widget { Widget { value: 1 } }
`

const visibilityFactory = `package factory
import shapes.{Widget, make}
fn widget() -> Widget { make() }
`

const visibilityExt = `package ext
import shapes.{Widget}
methods Widget { fn extra(self: Self) -> String { "ext" } }
`

const visibilityExt2 = `package ext2
import shapes.{Widget}
methods Widget { fn extra(self: Self) -> String { "ext2" } }
`

type visibilityPackage struct {
	name, source string
	imports      []string
}

func checkVisibilityProgram(t *testing.T, app string, extra ...visibilityPackage) []ModuleDiagnostic {
	t.Helper()
	packages := []visibilityPackage{{name: "shapes", source: visibilityShapes}}
	packages = append(packages, extra...)
	packages = append(packages, visibilityPackage{name: "app", source: "package app\n" + app})
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	program := &driver.Program{}
	for _, pkg := range packages {
		module, err := p.ParseModule([]byte(pkg.source))
		if err != nil {
			t.Fatalf("parse %s: %v", pkg.name, err)
		}
		program.Modules = append(program.Modules, annotatedModule(pkg.name, module, pkg.name+".able", pkg.imports))
	}
	program.Entry = program.Modules[len(program.Modules)-1]
	result, err := NewProgramChecker().Check(program)
	if err != nil {
		t.Fatal(err)
	}
	return result.Diagnostics
}

func TestMethodSetVisibility(t *testing.T) {
	factory := visibilityPackage{name: "factory", source: visibilityFactory, imports: []string{"shapes"}}
	ext := visibilityPackage{name: "ext", source: visibilityExt, imports: []string{"shapes"}}
	ext2 := visibilityPackage{name: "ext2", source: visibilityExt2, imports: []string{"shapes"}}
	opts := visibilityPackage{name: "opts", source: `package opts
union Maybe T = nil | T
union Outcome T = String | T
methods Maybe T { fn pick(self: Self) -> i32 { 1 } }
methods Outcome T { fn pick(self: Self) -> String { "outcome" } }
`}
	// wrap re-exports Widget under its own path and depends on ext, which
	// declares methods for Widget; importing wrap makes them visible.
	wrap := visibilityPackage{name: "wrap", source: `package wrap
import shapes.{Widget::ShapesWidget}
import ext
type Widget = ShapesWidget
`, imports: []string{"shapes", "ext"}}
	for _, tc := range []struct {
		name  string
		app   string
		extra []visibilityPackage
		want  string // empty: no diagnostics; otherwise a diagnostic substring
	}{
		{name: "selective_type_import", app: `import shapes.{Widget}
fn f(w: Widget) -> String { w.bump() }`},
		{name: "local_name_wins_tie", app: `import shapes.{Widget}
fn bump(w: Widget) -> i32 { 1 }
fn f(w: Widget) -> i32 { w.bump() }`},
		{name: "local_call_form", app: `import shapes.{Widget}
fn bump(w: Widget) -> i32 { 1 }
fn f(w: Widget) -> i32 { bump(w) }`},
		{name: "generic_local_is_less_specific", app: `import shapes.{Widget}
fn bump<T>(x: T) -> i32 { 1 }
fn f(w: Widget) -> String { w.bump() }`},
		{name: "package_alias_import", app: `import shapes
fn f() -> String { shapes.make().bump() }`},
		{name: "package_alias_import_selects_method", app: `import shapes
fn f() -> i32 { shapes.make().bump() }`, want: "returns String"},
		{name: "package_qualified_call", app: `import shapes
import shapes.{Widget}
fn bump(w: Widget) -> i32 { 1 }
fn f(w: Widget) -> String { shapes.bump(w) }`},
		{name: "renamed_method_name", app: `import shapes.{Widget, bump::lib_bump}
fn f(w: Widget) -> String { w.lib_bump() }`},
		{name: "type_qualified_call", app: `import shapes.{Widget}
fn bump(w: Widget) -> i32 { 1 }
fn f(w: Widget) -> String { Widget.bump(w) }`},
		{name: "type_qualified_function_ignores_free_function", app: `import shapes.{Widget}
methods Widget { fn new() -> Widget { Widget { value: 2 } } }
fn new(w: Widget) -> i32 { 1 }
fn f() -> Widget { Widget.new() }`},
		{name: "block_import_binds_name", app: `import shapes.{Widget}
fn bump(w: Widget) -> i32 { 1 }
fn f(w: Widget) -> String {
  import shapes.{bump}
  w.bump()
}`},
		{name: "block_import_is_scoped", app: `import shapes.{Widget}
fn f(w: Widget) -> String {
  do { import ext }
  w.extra()
}`, extra: []visibilityPackage{ext}, want: "has no member 'extra'"},
		{name: "block_import_method_set", app: `import shapes.{Widget}
fn f(w: Widget) -> String {
  import ext
  w.extra()
}`, extra: []visibilityPackage{ext}},
		{name: "defining_package_needs_no_import", app: `import factory
fn f() -> String { factory.widget().bump() }`, extra: []visibilityPackage{factory}},
		{name: "unimported_method_set_hidden", app: `import shapes.{Widget}
fn f(w: Widget) -> String { w.extra() }`, extra: []visibilityPackage{ext}, want: "has no member 'extra'"},
		{name: "alias_imported_method_set", app: `import shapes.{Widget}
import ext
fn f(w: Widget) -> String { w.extra() }`, extra: []visibilityPackage{ext}},
		{name: "two_imported_method_sets_ambiguous", app: `import shapes.{Widget}
import ext
import ext2
fn f(w: Widget) -> String { w.extra() }`, extra: []visibilityPackage{ext, ext2}, want: "ambiguous"},
		{name: "name_imported_method_gets_no_priority", app: `import opts.*
fn f(x: Outcome i64) -> String { x.pick() }`, extra: []visibilityPackage{opts}},
		{name: "free_function_on_other_nominal_does_not_win", app: `import shapes.{Widget}
interface Bumpable for Self { fn tag(self: Self) -> i32 }
impl Bumpable for Widget { fn tag(self: Self) -> i32 { 1 } }
fn bump(x: Bumpable) -> i32 { 1 }
fn f(w: Widget) -> String { w.bump() }`},
		{name: "local_type_shadows_other_method_sets", app: `struct Widget { value: i32 }
methods Widget { fn bump(self: Self) -> i32 { 1 } }
fn f(w: Widget) -> i32 { w.bump() }`, extra: []visibilityPackage{factory}},
		{name: "reexporting_package_exposes_dependency_methods", app: `import wrap.{Widget}
fn f(w: Widget) -> String { w.extra() }`, extra: []visibilityPackage{ext, wrap}},
		{name: "call_form_needs_name", app: `import shapes.{Widget}
fn f(w: Widget) -> String { bump(w) }`, want: "undefined identifier 'bump'"},
		{name: "private_method_hidden", app: `import shapes.{Widget}
fn f(w: Widget) -> String { w.secret() }`, want: "has no member 'secret'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := checkVisibilityProgram(t, tc.app, tc.extra...)
			if tc.want == "" {
				if len(diags) != 0 {
					t.Fatalf("unexpected diagnostics: %v", diags)
				}
				return
			}
			for _, diag := range diags {
				if strings.Contains(diag.Diagnostic.Message, tc.want) {
					return
				}
			}
			t.Fatalf("expected diagnostic containing %q, got %v", tc.want, diags)
		})
	}
}
