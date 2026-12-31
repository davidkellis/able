package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// droppedValueHint explains a result that does not fit a union with void, such
// as `!void`: only an expected type that is exactly void drops a value (spec
// 4.1.7). It names the branch the value comes from.
func (c *Checker) droppedValueHint(result ast.Node, expected Type) string {
	if isVoidType(expected) || !slices.ContainsFunc(expectedMembers(expected), isVoidType) {
		return ""
	}
	hint := ""
	visitResults(result, false, func(value ast.Node, branch bool) {
		typ, known := c.infer.get(value)
		if hint != "" || !known || typ == nil || isUnknownType(typ) || c.typeAssignableInExpectedContext(typ, expected) {
			return
		}
		place := "end the body"
		if branch {
			place = fmt.Sprintf("the branch at line %d gives %s: end it", value.Span().Start.Line, formatType(typ))
		}
		hint = fmt.Sprintf("; %s with `void` or a bare `return` to drop the value", place)
	})
	return hint
}

// visitResults visits the expressions that can give the value of a body, and
// tells whether each stands in a branch.
func visitResults(value ast.Node, branch bool, visit func(value ast.Node, branch bool)) {
	switch n := value.(type) {
	case *ast.BlockExpression:
		if n != nil && len(n.Body) != 0 {
			visitResults(n.Body[len(n.Body)-1], branch, visit)
		}
	case *ast.IfExpression:
		visitResults(n.IfBody, true, visit)
		for _, clause := range n.ElseIfClauses {
			if clause != nil {
				visitResults(clause.Body, true, visit)
			}
		}
		if n.ElseBody != nil {
			visitResults(n.ElseBody, true, visit)
		}
	case *ast.MatchExpression:
		for _, clause := range n.Clauses {
			if clause != nil {
				visitResults(clause.Body, true, visit)
			}
		}
	case *ast.RescueExpression:
		visitResults(n.MonitoredExpression, true, visit)
		for _, clause := range n.Clauses {
			if clause != nil {
				visitResults(clause.Body, true, visit)
			}
		}
	case *ast.EnsureExpression:
		visitResults(n.TryExpression, branch, visit)
	case nil:
	default:
		visit(value, branch)
	}
}
