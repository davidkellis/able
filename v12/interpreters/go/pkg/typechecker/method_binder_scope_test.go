package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func TestMethodBinderShadowsReceiverAndInterfaceParameters(t *testing.T) {
	for _, call := range []string{"shadow.twice(Box {value:6})", "calculator.twice(Box {value:7})", "shadow.twice(Missing {})"} {
		t.Run(call, func(t *testing.T) {
			source := `interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
struct Box {value:i32}
struct Missing {}
impl Add Box Box for Box {fn add(self:Self,rhs:Box)->Box {Box {value:self.value+rhs.value}}}
struct Shadow T {value:T}
methods Shadow T {fn twice<T:Add T T>(self:Self,value:T)->T {value+value}}
interface Calculator T {fn twice<T:Add T T>(self:Self,value:T)->T}
struct Worker {}
impl Calculator bool for Worker {fn twice<X:Add X X>(self:Self,value:X)->X {value+value}}
fn main(){shadow:=Shadow i32 {value:17};calculator:Calculator bool:=Worker {};` + call + `}`
			moduleParser, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer moduleParser.Close()
			module, err := moduleParser.ParseModule([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			diagnostics, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(call, "Missing") {
				if len(diagnostics) != 0 {
					t.Fatalf("shadowed binder: %v", diagnostics)
				}
			} else {
				missing := false
				for _, diagnostic := range diagnostics {
					missing = missing || strings.Contains(diagnostic.Message, "does not implement")
				}
				if !missing {
					t.Fatalf("missing method evidence accepted: %v", diagnostics)
				}
			}
		})
	}
}
