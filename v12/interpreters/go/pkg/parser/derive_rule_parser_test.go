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
		"fn f() { each a in T { 1 } }":                                           "`each` stands for the fields or members of the type in a `derive rule` only",
		"derive rule I for struct T { fn f() -> T { T { each a => 1, b: 2 } } }": "nothing can stand beside it",
		"derive rule I for T { fn f() -> i32 { 1 } }":                            "syntax error",
	} {
		if _, err := p.ParseModule([]byte(source)); err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("%s\n got %v\nwant %s", source, err, message)
		}
	}
}

func TestParseDeriveRuleForUnions(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(`derive rule Show for union T with field kind where each member: Show, empty member: Text, one member: Text {
  fn show(self: Self) -> String {
    each empty m in T { print(m.name) }
    self match {
      case each empty m => m.name
      case each m => m.value.show(),
      case _ => kind
    }
  }
}
derive Show, Text for Shape with field "type" { Circle: "circle", geo.Path: "path", }
derive Show for Cell T with field "kind" where T: Show {
  Red: "red"
}
empty := 1
field := empty
with_field := field
`))
	if err != nil {
		t.Fatal(err)
	}
	rule := module.Body[0].(*ast.DeriveRuleDefinition)
	if !rule.IsUnion || rule.KindField == nil || rule.KindField.Name != "kind" || len(rule.FieldBounds) != 1 || len(rule.SingleBounds) != 1 || len(rule.EmptyBounds) != 1 {
		t.Fatalf("rule = %+v", rule)
	}
	body := rule.Definitions[0].Body.Body
	if each, ok := body[0].(*ast.EachStatement); !ok || !each.OfEmpty || each.Binding.Name != "m" {
		t.Fatalf("statement = %#v", body[0])
	}
	clauses := body[1].(*ast.MatchExpression).Clauses
	if len(clauses) != 3 || clauses[0].Each == nil || !clauses[0].OfEmpty || clauses[1].Each == nil || clauses[1].OfEmpty || clauses[2].Each != nil {
		t.Fatalf("clauses = %+v", clauses)
	}
	for index, want := range []struct {
		field string
		names int
		where int
	}{{"type", 2, 0}, {"type", 2, 0}, {"kind", 1, 1}} {
		impl := module.Body[index+1].(*ast.ImplementationDefinition)
		if impl.KindField == nil || impl.KindField.Value != want.field || len(impl.MemberNames) != want.names || len(impl.WhereClause) != want.where {
			t.Errorf("derive %d = %+v", index, impl)
		}
	}
	for source, message := range map[string]string{
		"derive Show for Shape with tag \"type\"":                                      "expected `with field`, found `with tag`",
		"derive rule I for struct T with field k { fn f() -> T { 1 } }":                "`with field` is for a rule for unions",
		"derive rule I for struct T where one field: Show { fn f() -> T { 1 } }":       "can constrain its fields only",
		"derive rule I for union T where T: Show { fn f() -> T { 1 } }":                "can constrain the members only",
		"derive rule I for union T { fn f() -> T { each other m in T { print(1) } } }": "expected `each member` or `each empty member`, found `each other`",
		"fn f(x: i64) { x match { case each m => 1 } }":                                "in a `derive rule` only",
	} {
		if _, err := p.ParseModule([]byte(source)); err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("%s\n got %v\nwant %s", source, err, message)
		}
	}
}
