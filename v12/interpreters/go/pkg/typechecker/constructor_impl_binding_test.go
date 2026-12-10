package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

// An implementation for a bare constructor (`impl Seq A for Box`) binds A from
// the receiver through the method's `C A` self parameter, so a default method
// returning `?A` has a known result on `Box i32` instead of `?Unknown`.
func TestConstructorImplementationBindsElementFromReceiver(t *testing.T) {
	source := `struct Box T { value: T }
interface Seq A for C _ {
  fn first(self: C A) -> A
  fn maybe(self: C A) -> ?A { self.first() }
}
impl Seq A for Box {
  fn first(self: Box A) -> A { self.value }
}
fn f(b: Box i32) -> String { b.maybe() }
`
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	diags, err := New().CheckModule(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, diag := range diags {
		if strings.Contains(diag.Message, "returns ?i32, expected String") {
			return
		}
	}
	t.Fatalf("expected the default method to return ?i32, got %v", diags)
}
