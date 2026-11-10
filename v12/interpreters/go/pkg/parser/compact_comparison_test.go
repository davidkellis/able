package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestCompactComparisonsAndExplicitTypeArguments(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, source := range []string{"a<b", "a < b", "a>b", "a > b", "1<2", "1 < 2"} {
		t.Run(source, func(t *testing.T) {
			module, err := p.ParseModule([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			binary, ok := module.Body[0].(*ast.BinaryExpression)
			if !ok || binary.Operator != "<" && binary.Operator != ">" {
				t.Fatalf("comparison became %#v", module.Body[0])
			}
		})
	}
	for _, source := range []string{"identity<i64>(7_i64)", "identity <i64>(7_i64)", "identity<T>(value)", "identity <T>(value)"} {
		t.Run(source, func(t *testing.T) {
			module, err := p.ParseModule([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			call, ok := module.Body[0].(*ast.FunctionCall)
			if !ok || len(call.TypeArguments) != 1 || len(call.Arguments) != 1 {
				t.Fatalf("generic call became %#v", module.Body[0])
			}
		})
	}
}

func TestCompactLoopComparison(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte("fn compact(n:i32){i:=0;while i<n{i+=1};i}"))
	if err != nil {
		t.Fatal(err)
	}
	body := module.Body[0].(*ast.FunctionDefinition).Body.Body
	loop, ok := body[1].(*ast.WhileLoop)
	if !ok {
		t.Fatalf("loop became %T", body[1])
	}
	if condition, ok := loop.Condition.(*ast.BinaryExpression); !ok || condition.Operator != "<" {
		t.Fatalf("condition became %#v", loop.Condition)
	}
}
