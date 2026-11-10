package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestMapLiteralKeepsOrderedCanonicalClauses(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte("empty:=#{};values:=#{\"a\":1,...base,\"b\":2,}"))
	if err != nil {
		t.Fatal(err)
	}
	empty := module.Body[0].(*ast.AssignmentExpression).Right.(*ast.MapLiteral)
	if len(empty.Elements) != 0 {
		t.Fatalf("empty clauses: %#v", empty.Elements)
	}
	literal := module.Body[1].(*ast.AssignmentExpression).Right.(*ast.MapLiteral)
	if len(literal.Elements) != 3 {
		t.Fatalf("literal clauses: %#v", literal.Elements)
	}
	first := literal.Elements[0].(*ast.MapLiteralEntry)
	spread := literal.Elements[1].(*ast.MapLiteralSpread)
	last := literal.Elements[2].(*ast.MapLiteralEntry)
	if first.Key.(*ast.StringLiteral).Value != "a" || spread.Expression.(*ast.Identifier).Name != "base" || last.Key.(*ast.StringLiteral).Value != "b" {
		t.Fatal("map clause order was lost")
	}
	for _, node := range []ast.Node{literal, first, spread, last} {
		if node.Span().Start.Line != 1 {
			t.Fatal("map source span was lost")
		}
	}
}

func TestMapLiteralExplicitArgumentsAndMultilineClose(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte("empty:=#<String,u8>{}\nnested:=#<String,Array i32>{\"a\":[1],...base}\nwide:=#<\nString,\ni32|bool\n>{}\ncall:=make<\nString,\ni32\n>()"))
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range module.Body[:3] {
		lit := stmt.(*ast.AssignmentExpression).Right.(*ast.MapLiteral)
		if len(lit.TypeArguments) != 2 || lit.TypeArguments[0].(*ast.SimpleTypeExpression).Name.Name != "String" {
			t.Fatalf("explicit map type arguments: %#v", lit)
		}
		if lit.TypeArguments[0].Span().Start.Line < 1 {
			t.Fatal("map type argument span was lost")
		}
	}
	nested := module.Body[1].(*ast.AssignmentExpression).Right.(*ast.MapLiteral)
	if _, ok := nested.TypeArguments[1].(*ast.GenericTypeExpression); !ok || len(nested.Elements) != 2 {
		t.Fatalf("nested type and clauses: %#v", nested)
	}
	call := module.Body[3].(*ast.AssignmentExpression).Right.(*ast.FunctionCall)
	if len(call.TypeArguments) != 2 {
		t.Fatalf("multiline ordinary type arguments: %#v", call)
	}
}
