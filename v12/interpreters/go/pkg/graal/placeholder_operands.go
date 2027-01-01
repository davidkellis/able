package graal

import (
	"sort"

	"able/interpreter-go/pkg/ast"
)

// Postfix, range and branching forms do not expect a function either, so a
// placeholder in the value they inspect makes the whole form the lambda
// (`@ or { -1 }` is `{ x => x or { -1 } }`, spec 7.6.3). A placeholder only in
// a handler or a clause belongs to that branch's own value.
func placeholderOperands(expr ast.Expression) ([]ast.Expression, bool) {
	switch n := expr.(type) {
	case *ast.OrElseExpression:
		return []ast.Expression{n.Expression}, true
	case *ast.PropagationExpression:
		return []ast.Expression{n.Expression}, true
	case *ast.UnwrapExpression:
		return []ast.Expression{n.Expression}, true
	case *ast.RangeExpression:
		return []ast.Expression{n.Start, n.End}, true
	case *ast.MatchExpression:
		return []ast.Expression{n.Subject}, true
	case *ast.RescueExpression:
		return []ast.Expression{n.MonitoredExpression}, true
	}
	return nil, false
}

// placeholderBranches lists the parts that belong to the lambda only once an
// operand of the form does.
func placeholderBranches(expr ast.Expression) []ast.Expression {
	clauses := func(list []*ast.MatchClause) []ast.Expression {
		var parts []ast.Expression
		for _, clause := range list {
			if clause != nil {
				parts = append(parts, clause.Guard, clause.Body)
			}
		}
		return parts
	}
	switch n := expr.(type) {
	case *ast.OrElseExpression:
		if n.Handler != nil {
			return []ast.Expression{n.Handler}
		}
	case *ast.MatchExpression:
		return clauses(n.Clauses)
	case *ast.RescueExpression:
		return clauses(n.Clauses)
	}
	return nil
}

// mapPlaceholderOperands copies the form with its operands, and its branches
// when branch is given, replaced.
func mapPlaceholderOperands(expr ast.Expression, operand, branch func(ast.Expression) ast.Expression) ast.Expression {
	if branch == nil {
		branch = func(part ast.Expression) ast.Expression { return part }
	}
	block := func(body *ast.BlockExpression) *ast.BlockExpression {
		if body == nil {
			return nil
		}
		mapped, _ := branch(body).(*ast.BlockExpression)
		return mapped
	}
	clauses := func(list []*ast.MatchClause) []*ast.MatchClause {
		out := make([]*ast.MatchClause, len(list))
		for i, clause := range list {
			if clause == nil {
				continue
			}
			copied := *clause
			if clause.Guard != nil {
				copied.Guard = branch(clause.Guard)
			}
			copied.Body = branch(clause.Body)
			out[i] = &copied
			inheritSyntaxSource(clause, &copied)
		}
		return out
	}
	var out ast.Expression
	switch n := expr.(type) {
	case *ast.OrElseExpression:
		copied := *n
		copied.Expression, copied.Handler = operand(n.Expression), block(n.Handler)
		out = &copied
	case *ast.PropagationExpression:
		copied := *n
		copied.Expression = operand(n.Expression)
		out = &copied
	case *ast.UnwrapExpression:
		copied := *n
		copied.Expression = operand(n.Expression)
		out = &copied
	case *ast.RangeExpression:
		copied := *n
		copied.Start, copied.End = operand(n.Start), operand(n.End)
		out = &copied
	case *ast.MatchExpression:
		copied := *n
		copied.Subject, copied.Clauses = operand(n.Subject), clauses(n.Clauses)
		out = &copied
	case *ast.RescueExpression:
		copied := *n
		copied.MonitoredExpression, copied.Clauses = operand(n.MonitoredExpression), clauses(n.Clauses)
		out = &copied
	default:
		return expr
	}
	inheritSyntaxSource(expr, out)
	return out
}

// rewritePlaceholderBlock rewrites the block's expression statements;
// declarations and other statements bound their own placeholders.
func rewritePlaceholderBlock(body *ast.BlockExpression, prefix string) *ast.BlockExpression {
	copied := *body
	copied.Body = make([]ast.Statement, len(body.Body))
	for i, stmt := range body.Body {
		copied.Body[i] = stmt
		if expr, ok := stmt.(ast.Expression); ok && containsPlaceholder(expr) {
			if rewritten, ok := rewriteNamedPlaceholder(expr, prefix).(ast.Statement); ok {
				copied.Body[i] = rewritten
			}
		}
	}
	inheritSyntaxSource(body, &copied)
	return &copied
}

// eachPlaceholderLambda visits the outermost placeholder lambdas written in
// body itself, not in its nested functions. argument reports an argument whose
// parameter may expect a function.
func eachPlaceholderLambda(body ast.Node, root func(ast.Expression) bool, argument func(*ast.FunctionCall, int) bool, visit func(ast.Expression)) {
	ast.Walk(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.IteratorLiteral:
			return false
		case *ast.SpawnExpression:
			if n == nil {
				return false
			}
			// The caller evaluates a spawned call's arguments.
			_, block := n.Expression.(*ast.BlockExpression)
			return !block
		}
		expr, ok := node.(ast.Expression)
		if !ok || !containsPlaceholder(expr) {
			return true
		}
		if pipe, ok := expr.(*ast.BinaryExpression); ok && isPipe(pipe.Operator) && containsPlaceholder(pipe.Right) {
			visit(pipe.Right)
			return true
		}
		if root(expr) {
			visit(expr)
			return false
		}
		if call, ok := expr.(*ast.FunctionCall); ok {
			for i, arg := range call.Arguments {
				if containsPlaceholder(arg) && !root(arg) && argument(call, i) {
					visit(arg)
				}
			}
		}
		return true
	})
}

func (g *gen) expectsFunction(call *ast.FunctionCall, index int) bool {
	params := g.placeholderArgumentContexts(call)
	return index < len(params) && params[index].kind == kindFunc && g.placeholderIn(call.Arguments[index], true, true, valType{})
}

func mayExpectFunction(*ast.FunctionCall, int) bool { return true }

func (g *gen) rootsPlaceholder(expr ast.Expression) bool {
	return g.visiblePlaceholder(expr, true, valType{}) || operatorForm(expr) && g.placeholderIn(expr, true, true, valType{})
}

// operatorForm reports a form whose operands are never functions: with a nested
// call on `@` it is a lambda itself (`inc(@) + n`), or the program is refused.
func operatorForm(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.BinaryExpression, *ast.UnaryExpression, *ast.PropagationExpression, *ast.UnwrapExpression,
		*ast.OrElseExpression, *ast.MatchExpression, *ast.TypeCastExpression, *ast.MemberAccessExpression, *ast.IndexExpression, *ast.StringInterpolation:
		return true
	}
	return false
}

// mayRootPlaceholder decides without types: a call may be the lambda even if
// its argument turns out to be one of its own.
func mayRootPlaceholder(expr ast.Expression) bool {
	switch expr.(type) {
	case *ast.IfExpression, *ast.BlockExpression, *ast.LoopExpression, *ast.EnsureExpression:
		return false
	}
	arity := ast.PlaceholderLambdaArity
	if operatorForm(expr) {
		arity = ast.PlaceholderFunctionArity
	}
	_, root, err := arity(expr)
	return root || err != nil
}

// placeholderFrees names what the body's placeholder lambdas may capture.
func placeholderFrees(body *ast.BlockExpression, root func(ast.Expression) bool, argument func(*ast.FunctionCall, int) bool) []string {
	found := map[string]bool{}
	eachPlaceholderLambda(body, root, argument, func(expr ast.Expression) {
		ast.Walk(expr, func(node ast.Node) bool {
			if id, ok := node.(*ast.Identifier); ok && id != nil {
				found[id.Name] = true
			}
			return true
		})
	})
	names := make([]string, 0, len(found))
	for name := range found {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
