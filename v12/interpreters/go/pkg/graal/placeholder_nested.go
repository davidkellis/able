package graal

import "able/interpreter-go/pkg/ast"

// Make inner callable boundaries explicit before arity collection and rewriting
// create an enclosing shorthand lambda. Its parameters must remain independent.
// context is the type expr's position expects, if known.
func (g *gen) bindNestedPlaceholderArguments(expr ast.Expression, context valType) (ast.Expression, error) {
	var err error
	original := expr
	visit := func(child ast.Expression) ast.Expression {
		if err != nil {
			return child
		}
		var result ast.Expression
		result, err = g.bindNestedPlaceholderArguments(child, valType{})
		return result
	}
	part := func(value ast.Expression, contexts []valType, i int) ast.Expression {
		if err != nil {
			return value
		}
		var want, bound = valType{}, value
		if i < len(contexts) {
			want = contexts[i]
		}
		if want.kind == kindFunc {
			bound, err = g.bindPlaceholderBoundary(value, want)
		} else {
			bound, err = g.bindNestedPlaceholderArguments(value, want)
		}
		return bound
	}
	switch n := expr.(type) {
	case *ast.ArrayLiteral:
		copy := *n
		copy.Elements = append([]ast.Expression(nil), n.Elements...)
		contexts := g.literalPartContexts(n, context)
		for i, element := range n.Elements {
			copy.Elements[i] = part(element, contexts, i)
		}
		expr = &copy
	case *ast.StructLiteral:
		copy := *n
		copy.Fields = append([]*ast.StructFieldInitializer(nil), n.Fields...)
		contexts := g.literalPartContexts(n, context)
		for i, field := range n.Fields {
			if field == nil || err != nil {
				continue
			}
			bound := *field
			bound.Value = part(field.Value, contexts, i)
			copy.Fields[i] = &bound
		}
		expr = &copy
	case *ast.FunctionCall:
		copy := *n
		copy.Callee = visit(n.Callee)
		copy.Arguments = append([]ast.Expression(nil), n.Arguments...)
		params := g.placeholderArgumentContexts(n)
		for i, arg := range n.Arguments {
			if err != nil {
				break
			}
			if i < len(params) && params[i].kind == kindFunc {
				saved, hinted := g.hint, g.hinted
				// A parameter known only to be a function bounds the lambda
				// without typing it; its parameters stay generic.
				_, typed := knownFunctionShape(params[i])
				g.hint, g.hinted = params[i], typed
				// Under a receiver that is itself a placeholder the method
				// is not chosen yet, so the lambda stays generic.
				savedOpen := g.openPlaceholder
				g.openPlaceholder = !typed && placeholderReceiver(n)
				lambda, owned, failure := g.placeholderFunction(arg)
				g.hint, g.hinted, g.openPlaceholder = saved, hinted, savedOpen
				if failure != nil {
					return nil, failure
				}
				if owned {
					copy.Arguments[i] = lambda
					continue
				}
			}
			var want valType
			if i < len(params) && params[i].kind != kindFunc {
				want = params[i]
			}
			copy.Arguments[i], err = g.bindNestedPlaceholderArguments(arg, want)
		}
		expr = &copy
	case *ast.BinaryExpression:
		if isPipe(n.Operator) {
			break
		}
		copy := *n
		copy.Left, copy.Right = visit(n.Left), visit(n.Right)
		expr = &copy
	case *ast.UnaryExpression:
		copy := *n
		copy.Operand = visit(n.Operand)
		expr = &copy
	case *ast.TypeCastExpression:
		copy := *n
		copy.Expression = visit(n.Expression)
		expr = &copy
	case *ast.MemberAccessExpression:
		copy := *n
		copy.Object = visit(n.Object)
		expr = &copy
	case *ast.IndexExpression:
		copy := *n
		copy.Object, copy.Index = visit(n.Object), visit(n.Index)
		expr = &copy
	default:
		if containsPlaceholder(expr) {
			expr = mapPlaceholderOperands(expr, visit, nil)
		}
	}
	if expr != nil && expr != original {
		inheritDesignationRegion(original, expr)
	}
	return expr, err
}

// placeholderFunction is placeholderLambda for an expression whose position
// expects a function.
func (g *gen) placeholderFunction(expr ast.Expression) (*ast.LambdaExpression, bool, error) {
	outer := g.functionPosition
	defer func() { g.functionPosition = outer }()
	g.functionPosition = expr
	return g.placeholderLambda(expr)
}

// bindPlaceholderBoundary makes a value in a position that expects a function
// an explicit lambda when it holds its own placeholders.
func (g *gen) bindPlaceholderBoundary(value ast.Expression, want valType) (ast.Expression, error) {
	saved, hinted := g.hint, g.hinted
	_, typed := knownFunctionShape(want)
	g.hint, g.hinted = want, typed
	lambda, owned, err := g.placeholderFunction(value)
	g.hint, g.hinted = saved, hinted
	if err != nil {
		return nil, err
	}
	if owned {
		return lambda, nil
	}
	return g.bindNestedPlaceholderArguments(value, valType{})
}

func placeholderReceiver(call *ast.FunctionCall) bool {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	return ok && containsPlaceholder(member.Object)
}
