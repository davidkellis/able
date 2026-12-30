package parser

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestParseDeriveRule(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(`derive rule Conv A for struct T where each f: Conv A + Show {
  fn conv(self: Self) -> T {
    each f in T { print(f.name) }
    T { each f => f.value }
  }
}
derive Conv i32, Conv (Array i32), Show for Point
rule := 1
each := rule
`))
	if err != nil {
		t.Fatal(err)
	}
	rule, ok := module.Body[0].(*ast.DeriveRuleDefinition)
	if !ok {
		t.Fatalf("first statement is %T", module.Body[0])
	}
	if rule.InterfaceName.Name != "Conv" || rule.Parameter.Name != "T" || len(rule.InterfaceArgs) != 1 || len(rule.FieldBounds) != 2 || len(rule.Definitions) != 1 {
		t.Fatalf("rule = %+v", rule)
	}
	body := rule.Definitions[0].Body.Body
	if each, ok := body[0].(*ast.EachStatement); !ok || each.Binding.Name != "f" || each.Target.Name != "T" {
		t.Fatalf("statement = %#v", body[0])
	}
	if literal, ok := body[1].(*ast.StructLiteral); !ok || literal.Each == nil || literal.Each.Binding.Name != "f" {
		t.Fatalf("literal = %#v", body[1])
	}
	var args []int
	for _, statement := range module.Body[1:] {
		if impl, ok := statement.(*ast.ImplementationDefinition); ok {
			args = append(args, len(impl.InterfaceArgs))
		}
	}
	if len(args) != 3 || args[0] != 1 || args[1] != 1 || args[2] != 0 {
		t.Fatalf("interface arguments of the derives = %v", args)
	}
	if len(module.Body) != 6 {
		t.Fatalf("%d statements; rule and each are ordinary names", len(module.Body))
	}
}

func TestParseDeriveRuleMistakes(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for source, message := range map[string]string{
		"fn f() { each a in T { 1 } }":                                           "`each` stands for the fields of the struct in a `derive rule` only",
		"derive rule I for struct T { fn f() -> T { T { each a => 1, b: 2 } } }": "nothing can stand beside it",
		"derive rule I for T { fn f() -> i32 { 1 } }":                            "syntax error",
	} {
		if _, err := p.ParseModule([]byte(source)); err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("%s\n got %v\nwant %s", source, err, message)
		}
	}
}
