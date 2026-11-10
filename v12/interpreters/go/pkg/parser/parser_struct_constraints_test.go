package parser

import (
	"able/interpreter-go/pkg/ast"
	"testing"
)

func TestStructBoundsRetainDeclarationAndDependentArguments(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(`struct Named T {value:T} where T:Score
struct Positional T {T} where T:Score
struct Inline T:Score {value:T}
struct Dependent A B {left:A,right:B} where A:Relate B, B:Clone`))
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{0, 1} {
		def := module.Body[index].(*ast.StructDefinition)
		if len(def.WhereClause) != 1 || len(def.WhereClause[0].Constraints) != 1 {
			t.Fatalf("%s lost trailing bounds: %#v", def.ID.Name, def.WhereClause)
		}
		if def.WhereClause[0].TypeParam.(*ast.SimpleTypeExpression).Name.Name != "T" {
			t.Fatal("wrong bound parameter")
		}
		if def.WhereClause[0].Constraints[0].InterfaceType.(*ast.SimpleTypeExpression).Name.Name != "Score" {
			t.Fatal("wrong bound interface")
		}
	}
	inline := module.Body[2].(*ast.StructDefinition)
	if len(inline.GenericParams[0].Constraints) != 1 {
		t.Fatal("inline bound lost")
	}
	dependent := module.Body[3].(*ast.StructDefinition)
	if len(dependent.WhereClause) != 2 {
		t.Fatal("dependent bounds lost")
	}
	bound := dependent.WhereClause[0].Constraints[0].InterfaceType.(*ast.GenericTypeExpression)
	if bound.Base.(*ast.SimpleTypeExpression).Name.Name != "Relate" || bound.Arguments[0].(*ast.SimpleTypeExpression).Name.Name != "B" {
		t.Fatal("dependent argument lost")
	}
	if dependent.WhereClause[0].Span().Start.Line != 4 {
		t.Fatal("bound source span lost")
	}
}
