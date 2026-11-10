package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestMethodCallBeforeOrHandlerIsAnExpression(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(`result:=ch.receive() or {"missing"}`))
	if err != nil {
		t.Fatal(err)
	}
	assignment, ok := module.Body[0].(*ast.AssignmentExpression)
	if !ok {
		t.Fatalf("assignment parsed as %T", module.Body[0])
	}
	handler, ok := assignment.Right.(*ast.OrElseExpression)
	if !ok {
		t.Fatalf("method/or parsed as %T", assignment.Right)
	}
	call, ok := handler.Expression.(*ast.FunctionCall)
	if !ok {
		t.Fatalf("handler subject %T", handler.Expression)
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Member.(*ast.Identifier).Name != "receive" {
		t.Fatalf("method target %#v", call.Callee)
	}
}

func TestAssignmentOrHandlerSubjectFollowsParentheses(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, test := range []struct {
		source      string
		declaration bool
		whole       bool
		chained     bool
	}{
		{"value = source or { fallback }", false, false, false},
		{"(value = source) or { fallback }", false, true, false},
		{"((value = source)) or { fallback }", false, true, false},
		{"result := (value = source) or { fallback }", true, true, false},
		{"(value = source) or { first } or { second }", false, true, true},
	} {
		t.Run(test.source, func(t *testing.T) {
			module, err := p.ParseModule([]byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			node := module.Body[0]
			if test.declaration {
				decl, ok := node.(*ast.AssignmentExpression)
				if !ok || decl.Operator != ast.AssignmentDeclare {
					t.Fatalf("declaration parsed as %#v", node)
				}
				node = decl.Right
			}
			var assignment *ast.AssignmentExpression
			if test.whole {
				handler, ok := node.(*ast.OrElseExpression)
				if !ok {
					t.Fatalf("whole-assignment handler parsed as %T", node)
				}
				if test.chained {
					subject := handler.Expression
					handler, ok = subject.(*ast.OrElseExpression)
					if !ok {
						t.Fatalf("chained handler subject %T", subject)
					}
				}
				assignment, ok = handler.Expression.(*ast.AssignmentExpression)
				if !ok {
					t.Fatalf("handler subject %T, want assignment", handler.Expression)
				}
			} else {
				var ok bool
				assignment, ok = node.(*ast.AssignmentExpression)
				if !ok {
					t.Fatalf("ordinary assignment parsed as %T", node)
				}
				handler, ok := assignment.Right.(*ast.OrElseExpression)
				if !ok {
					t.Fatalf("RHS handler parsed as %T", assignment.Right)
				}
				id, ok := handler.Expression.(*ast.Identifier)
				if !ok || id.Name != "source" {
					t.Fatalf("RHS handler subject %#v", handler.Expression)
				}
				return
			}
			id, ok := assignment.Right.(*ast.Identifier)
			if !ok || id.Name != "source" {
				t.Fatalf("parenthesized assignment RHS %#v", assignment.Right)
			}
		})
	}
}
