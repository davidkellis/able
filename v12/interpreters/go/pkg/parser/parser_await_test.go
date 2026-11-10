package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestAwaitOperandContainsPostfixOperations(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, source := range []string{"await sequence(state)", "await source.arms()[0].all()"} {
		t.Run(source, func(t *testing.T) {
			module, err := p.ParseModule([]byte("fn run(){" + source + "}"))
			if err != nil {
				t.Fatal(err)
			}
			body := module.Body[0].(*ast.FunctionDefinition).Body.Body
			await, ok := body[0].(*ast.AwaitExpression)
			if !ok {
				t.Fatalf("await is nested inside %T", body[0])
			}
			if _, ok := await.Expression.(*ast.FunctionCall); !ok {
				t.Fatalf("await operand is %T", await.Expression)
			}
			if await.Span().Start.Line != 1 {
				t.Fatal("await source span was lost")
			}
		})
	}
	module, err := p.ParseModule([]byte("fn run(){(await arms).value()}"))
	if err != nil {
		t.Fatal(err)
	}
	call := module.Body[0].(*ast.FunctionDefinition).Body.Body[0].(*ast.FunctionCall)
	member := call.Callee.(*ast.MemberAccessExpression)
	if _, ok := member.Object.(*ast.AwaitExpression); !ok {
		t.Fatalf("parenthesized await result is %T", member.Object)
	}
}
