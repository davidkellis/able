package graal

import "able/interpreter-go/pkg/ast"

// Conditional error scopes have separate, resolved handler trees. Flow
// analyses must visit the trees that emission uses and skip impossible edges.
func (g *gen) walkFlowSyntax(node ast.Node, visit func(ast.Node) bool) {
	ast.Walk(node, func(child ast.Node) bool {
		if !visit(child) {
			return false
		}
		if expr, ok := child.(*ast.OrElseExpression); ok {
			if plan, ready := g.orPlans[expr]; ready {
				g.walkFlowSyntax(expr.Expression, visit)
				if plan.errorFailure || expr.ErrorBinding == nil && plan.nilFailure {
					g.walkFlowSyntax(expr.Handler, visit)
				}
				if plan.nilFailure && expr.ErrorBinding != nil {
					g.walkFlowSyntax(nilHandlerScopes[expr].body, visit)
				}
				return false
			}
		}
		return true
	})
}

func (g *gen) flowNever(expr ast.Expression) bool {
	if _, failed := g.evaluationFailureOf(expr); failed {
		return true
	}
	switch n := expr.(type) {
	case *ast.FunctionCall:
		// Placeholder-owned expressions run in the constructed callable.
		if containsPlaceholder(n) {
			return false
		}
		if member, ok := n.Callee.(*ast.MemberAccessExpression); ok && member.Safe {
			if g.statementTerminates(member.Object) {
				return true
			}
			plan := g.safeMemberCalls[n]
			if plan == nil || plan.optional || plan.open {
				return false
			}
		}
		if g.statementTerminates(n.Callee) {
			return true
		}
		for _, argument := range n.Arguments {
			if g.statementTerminates(argument) {
				return true
			}
		}
	case *ast.SpawnExpression:
		if call, ok := n.Expression.(*ast.FunctionCall); ok {
			return g.flowNever(call)
		}
	case *ast.MemberAccessExpression:
		return g.statementTerminates(n.Object)
	case *ast.BinaryExpression:
		if containsPlaceholder(n) {
			return false
		}
		if arithmetic(n.Operator) || isComparison(n.Operator) {
			return g.statementTerminates(n.Left) || g.statementTerminates(n.Right)
		}
		if n.Operator != "&&" && n.Operator != "||" {
			return false
		}
		if g.statementTerminates(n.Left) {
			return true
		}
		truth, known := literalFlowTruth(n.Left)
		return known && (n.Operator == "&&" && truth || n.Operator == "||" && !truth) && g.statementTerminates(n.Right)
	case *ast.UnaryExpression:
		return !containsPlaceholder(n) && g.statementTerminates(n.Operand)
	case *ast.TypeCastExpression:
		return !containsPlaceholder(n) && g.statementTerminates(n.Expression)
	case *ast.MatchExpression:
		if g.statementTerminates(n.Subject) {
			return true
		}
		for _, clause := range n.Clauses {
			if clause.Guard != nil && g.statementTerminates(clause.Guard) {
				continue
			}
			if !g.statementTerminates(clause.Body) {
				return false
			}
		}
		return len(n.Clauses) != 0
	case *ast.IfExpression:
		if cutoff := g.firstTerminatingIfCondition(n); cutoff >= 0 {
			bodies := []*ast.BlockExpression{n.IfBody}
			for _, clause := range n.ElseIfClauses {
				bodies = append(bodies, clause.Body)
			}
			for _, body := range bodies[:cutoff] {
				if !g.statementTerminates(body) {
					return false
				}
			}
			return true
		}
	case *ast.AssignmentExpression:
		if (n.Operator == ast.AssignmentDeclare || n.Operator == ast.AssignmentAssign) && !containsPlaceholder(n.Right) && g.statementTerminates(n.Right) {
			return true
		}
		switch n.Left.(type) {
		case *ast.MemberAccessExpression, *ast.ImplicitMemberExpression, *ast.IndexExpression:
			if rhs, ok := n.Right.(ast.Statement); n.Operator == ast.AssignmentAssign && ok && g.statementTerminates(rhs) {
				return true
			}
		}
		if target, ok := n.Left.(*ast.IndexExpression); ok && n.Operator == ast.AssignmentAssign && g.openIndexAssignment(target) {
			for _, operand := range []ast.Expression{target.Object, target.Index} {
				if stmt, ok := operand.(ast.Statement); ok && g.statementTerminates(stmt) {
					return true
				}
			}
		}
	case *ast.LoopExpression:
		plan, ok := g.loops[n]
		return ok && plan.result.typ.kind == kindNever
	case *ast.BreakpointExpression:
		plan, ok := g.bps[n]
		return ok && plan.result.typ.kind == kindNever
	case *ast.OrElseExpression:
		plan, ok := g.orPlans[n]
		return ok && plan.result.kind == kindNever
	case *ast.EnsureExpression:
		if g.statementTerminates(n.EnsureBlock) {
			return true
		}
		plan, ok := g.ensures[n]
		return ok && plan.result.typ.kind == kindNever
	case *ast.RescueExpression:
		plan, ok := g.rescues[n]
		return ok && plan.result.kind == kindNever
	}
	return false
}

// Literal-only facts do not invoke return inference while it is being seeded.
func literalFlowTruth(expr ast.Expression) (bool, bool) {
	switch n := expr.(type) {
	case *ast.BooleanLiteral:
		return n.Value, true
	case *ast.NilLiteral:
		return false, true
	case *ast.IntegerLiteral, *ast.FloatLiteral, *ast.CharLiteral, *ast.StringLiteral:
		return true, true
	case *ast.Identifier:
		return true, n.Name == "void"
	}
	return false, false
}

func (g *gen) firstTerminatingIfCondition(expr *ast.IfExpression) int {
	if g.statementTerminates(expr.IfCondition) {
		return 0
	}
	for i, clause := range expr.ElseIfClauses {
		if g.statementTerminates(clause.Condition) {
			return i + 1
		}
	}
	return -1
}
