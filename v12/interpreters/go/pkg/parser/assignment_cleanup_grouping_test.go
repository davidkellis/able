package parser

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestAssignmentCleanupRespectsParentheses(t *testing.T) {
	for _, suffix := range []string{"rescue {case _ => 0}", "ensure {print(x)}"} {
		for _, grouped := range []bool{false, true} {
			t.Run(suffix+"/"+map[bool]string{false: "rhs", true: "whole"}[grouped], func(t *testing.T) {
				p, err := NewModuleParser()
				if err != nil {
					t.Fatal(err)
				}
				defer p.Close()
				expr := "x = work()"
				if grouped {
					expr = "((" + expr + "))"
				}
				source := []byte("fn main(){" + expr + " " + suffix + "}")
				// Check grammar coverage before asserting canonical AST mapping.
				tree := p.parser.Parse(source, nil)
				defer tree.Close()
				if tree.RootNode().HasError() || grouped && !strings.Contains(tree.RootNode().ToSexp(), "(parenthesized_expression") {
					t.Fatal("missing valid grouped parse tree")
				}
				module, err := p.ParseModule(source)
				if err != nil {
					t.Fatal(err)
				}
				body := module.Body[0].(*ast.FunctionDefinition).Body.Body[0]
				var cleanup ast.Expression
				if grouped {
					cleanup = body.(ast.Expression)
				} else {
					assignment, ok := body.(*ast.AssignmentExpression)
					if !ok {
						t.Fatalf("ungrouped assignment became %T", body)
					}
					cleanup = assignment.Right
				}
				var monitored ast.Expression
				switch e := cleanup.(type) {
				case *ast.RescueExpression:
					monitored = e.MonitoredExpression
				case *ast.EnsureExpression:
					monitored = e.TryExpression
				default:
					t.Fatalf("missing cleanup: %T", cleanup)
				}
				_, assignment := monitored.(*ast.AssignmentExpression)
				if assignment != grouped {
					t.Fatalf("grouped=%v monitored %T", grouped, monitored)
				}
			})
		}
	}
}
