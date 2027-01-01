package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestParseReplaceStatement(t *testing.T) {
	parser, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer parser.Close()
	module, err := parser.ParseModule([]byte("fn example() -> void {\n" +
		"  replace shop.send_mail with { text => text }\n" +
		"  replace impl Convert (Array i64) for Box i64 with other.Named\n" +
		"  replace := 3\n" +
		"  replace(replace)\n" +
		"}\n"))
	if err != nil {
		t.Fatal(err)
	}
	body := module.Body[0].(*ast.FunctionDefinition).Body.Body
	if len(body) != 4 {
		t.Fatalf("got %d statements", len(body))
	}
	function, ok := body[0].(*ast.ReplaceStatement)
	if !ok || function.InterfaceName != nil {
		t.Fatalf("statement 1 is %T", body[0])
	}
	if _, member := function.Function.(*ast.MemberAccessExpression); !member {
		t.Fatalf("target is %T", function.Function)
	}
	if _, lambda := function.Replacement.(*ast.LambdaExpression); !lambda {
		t.Fatalf("replacement is %T", function.Replacement)
	}
	implementation, ok := body[1].(*ast.ReplaceStatement)
	if !ok || implementation.InterfaceName == nil || implementation.InterfaceName.Name != "Convert" ||
		len(implementation.InterfaceArgs) != 1 || implementation.Target == nil {
		t.Fatalf("statement 2 is %#v", body[1])
	}
	if _, assignment := body[2].(*ast.AssignmentExpression); !assignment {
		t.Fatalf("statement 3 is %T", body[2])
	}
	if _, call := body[3].(*ast.FunctionCall); !call {
		t.Fatalf("statement 4 is %T", body[3])
	}
}
