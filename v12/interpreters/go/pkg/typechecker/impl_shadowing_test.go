package typechecker

import (
	"fmt"
	"strings"
	"testing"
)

// An imported implementation stays off a module's own struct or union of the
// same name (that name is a different type there), but a module's interface of
// that name does not hide it: no value has an interface's name as its type.
// The stdlib's `interface Range` beside the kernel's `struct Range` and its
// `impl Iterable i32 for Range` is the case that needs this.

const shadowingShow = `package show
import shapes.{Widget}
interface Show for Self { fn show(self: Self) -> String }
impl Show for Widget { fn show(self: Self) -> String { "widget" } }
`

func TestImportedImplSurvivesLocalInterfaceOfSameName(t *testing.T) {
	show := visibilityPackage{name: "show", source: shadowingShow, imports: []string{"shapes"}}
	diags := checkVisibilityProgram(t, `import shapes.{Widget::ShapeWidget, make}
import show.{Show}
interface Widget for Self { fn width(self: Self) -> i32 }
fn shown(value: Show) -> String { value.show() }
fn use_it() -> String { shown(make()) }
`, show)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}
}

func TestImportedImplStaysOffLocalStructOfSameName(t *testing.T) {
	show := visibilityPackage{name: "show", source: shadowingShow, imports: []string{"shapes"}}
	diags := checkVisibilityProgram(t, `import show.{Show}
struct Widget { width: i32 }
fn shown(value: Show) -> String { value.show() }
fn use_it() -> String { shown(Widget { width: 1 }) }
`, show)
	if len(diags) == 0 || !strings.Contains(fmt.Sprint(diags), "Show") {
		t.Fatalf("expected the local Widget not to implement Show, got %v", diags)
	}
}
