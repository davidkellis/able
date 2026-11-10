package interpreter

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func TestPipeCannotSupplyAnImplicitFirstParameter(t *testing.T) {
	for _, source := range []string{
		`struct Box {value:i32};fn main(){box:=Box{value:4};box |> #inc}`,
		`struct Box {value:i32};fn outer(first:Box){fn inner(){1 |> #value};inner()}`,
		`struct Box {value:i32};fn outer(first:Box){inner:=fn(){1 |> #value};inner()}`,
		`struct Box {value:i32};box:=Box{value:4};box |> #value`,
	} {
		p, err := parser.NewModuleParser()
		if err != nil {
			t.Fatal(err)
		}
		module, err := p.ParseModule([]byte(source))
		p.Close()
		if err != nil {
			t.Fatal(err)
		}
		for mode, interp := range map[string]*Interpreter{"treewalker": New(), "bytecode": NewBytecode()} {
			_, _, err := interp.EvaluateModule(module)
			if err == nil || !strings.Contains(err.Error(), "first parameter") {
				t.Fatalf("%s accepted an unbound implicit member: %v", mode, err)
			}
		}
	}
}
