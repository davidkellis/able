package graal

import "able/interpreter-go/pkg/ast"

func localIntegerLiteralTail(expr ast.Expression) bool {
	if block, ok := expr.(*ast.BlockExpression); ok && len(block.Body) != 0 {
		tail, _ := block.Body[len(block.Body)-1].(ast.Expression)
		return localIntegerLiteralTail(tail)
	}
	return untypedInteger(expr)
}

// Always-executed lexical sequences share the surrounding frame. Resolved
// identifiers keep their source scopes, while each write may use a new slot.
// Conditional/deferred bodies retain the shared-storage path.
func linearLocalAssignments(node ast.Node, roots map[*ast.AssignmentExpression]bool, declared map[string]bool) {
	switch n := node.(type) {
	case *ast.BlockExpression:
		if _, indexed := indexCompoundReads[n]; indexed {
			return // A failed getter skips the remaining indexed update.
		}
		for _, stmt := range n.Body {
			linearLocalAssignments(stmt, roots, declared)
			switch stmt.(type) {
			case *ast.ReturnStatement, *ast.RaiseStatement, *ast.RethrowStatement, *ast.BreakStatement, *ast.ContinueStatement:
				return
			}
		}
	case *ast.AssignmentExpression:
		linearLocalAssignments(n.Right, roots, declared)
		if id, ok := n.Left.(*ast.Identifier); ok && id.Name != "_" {
			roots[n] = true
			if n.Operator == ast.AssignmentDeclare {
				declared[id.Name] = true
			}
		}
	case *ast.ReturnStatement:
		linearLocalAssignments(n.Argument, roots, declared)
	case *ast.RaiseStatement:
		linearLocalAssignments(n.Expression, roots, declared)
	case *ast.IfExpression:
		regionLocalAssignments(n.IfBody, roots, declared)
		for _, arm := range n.ElseIfClauses {
			regionLocalAssignments(arm.Body, roots, declared)
		}
		regionLocalAssignments(n.ElseBody, roots, declared)
	case *ast.MatchExpression:
		for _, arm := range n.Clauses {
			if body, ok := arm.Body.(*ast.BlockExpression); ok {
				regionLocalAssignments(body, roots, declared)
			}
		}
	case *ast.WhileLoop:
		regionLocalAssignments(n.Body, roots, declared)
	case *ast.ForLoop:
		regionLocalAssignments(n.Body, roots, declared)
	case *ast.LoopExpression:
		regionLocalAssignments(n.Body, roots, declared)
	}
}
