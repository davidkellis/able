package parser

import (
	"able/interpreter-go/pkg/ast"
	"testing"
)

func TestSpawnOperandContainsWholeCall(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, source := range []string{
		"spawn receiver(box).work<i64>(argument(),fn(n){n+1})",
		"spawn factory()(7)",
		"spawn callbacks[0]!(7)",
	} {
		t.Run(source, func(t *testing.T) {
			module, err := p.ParseModule([]byte("fn run(){" + source + "}"))
			if err != nil {
				t.Fatal(err)
			}
			body := module.Body[0].(*ast.FunctionDefinition).Body.Body
			task, ok := body[0].(*ast.SpawnExpression)
			if !ok {
				t.Fatalf("spawn nested inside %T", body[0])
			}
			call, ok := task.Expression.(*ast.FunctionCall)
			if !ok {
				t.Fatalf("spawn operand is %T", task.Expression)
			}
			if task.Span().Start.Line != 1 || call.Span().Start.Line != 1 {
				t.Fatal("spawn/call source span lost")
			}
			if source == "spawn receiver(box).work<i64>(argument(),fn(n){n+1})" {
				member, ok := call.Callee.(*ast.MemberAccessExpression)
				if !ok {
					t.Fatalf("method callee is %T", call.Callee)
				}
				if _, ok := member.Object.(*ast.FunctionCall); !ok {
					t.Fatalf("receiver is %T", member.Object)
				}
				if len(call.TypeArguments) != 1 || len(call.Arguments) != 2 {
					t.Fatal("method call arguments lost")
				}
			}
		})
	}
	for _, source := range []string{"(spawn receiver(box)).value()", "(spawn do {7}).value()"} {
		module, err := p.ParseModule([]byte("fn run(){" + source + "}"))
		if err != nil {
			t.Fatal(err)
		}
		call := module.Body[0].(*ast.FunctionDefinition).Body.Body[0].(*ast.FunctionCall)
		member := call.Callee.(*ast.MemberAccessExpression)
		if _, ok := member.Object.(*ast.SpawnExpression); !ok {
			t.Fatalf("parenthesized spawn result is %T", member.Object)
		}
	}
}
