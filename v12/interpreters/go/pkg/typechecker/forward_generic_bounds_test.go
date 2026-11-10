package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func TestForwardGenericBoundsResolveAllBindersBeforeConstraints(t *testing.T) {
	for _, output := range []string{"String", "bool"} {
		t.Run(output, func(t *testing.T) {
			source := `interface Add Rhs Output {fn add(self:Self,rhs:Rhs)->Output}
struct Box {}
impl Add i32 String for Box {fn add(self:Self,rhs:i32)->String {"ok"}}
type U=bool
fn forward<T:Add U V,U,V>(lhs:T,rhs:U)->V {lhs+rhs}
fn main(){forward<Box,i32,` + output + `>(Box {},7)}`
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
			if output == "String" {
				if len(diagnostics) != 0 {
					t.Fatalf("satisfied forward bound: %v", diagnostics)
				}
			} else {
				found := false
				for _, diagnostic := range diagnostics {
					found = found || strings.Contains(diagnostic.Message, "does not implement")
				}
				if !found {
					t.Fatalf("missing result-type evidence was accepted: %v", diagnostics)
				}
			}
		})
	}
}
