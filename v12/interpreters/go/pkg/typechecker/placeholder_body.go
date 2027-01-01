package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// checkPlaceholderBody checks the body of a placeholder lambda whose parameter
// types want gives, as the explicit lambda it stands for (spec 7.6.3), and
// returns the function type with the body's result. The check is speculative:
// the lowering rewrites the lambda itself, so nothing is recorded on the nodes.
func (c *Checker) checkPlaceholderBody(env *Environment, expr ast.Expression, want FunctionType) ([]Diagnostic, FunctionType) {
	if branchMayBeLambda(expr) {
		return nil, want
	}
	for _, param := range want.Params {
		if !c.closedType(param) {
			return nil, want
		}
	}
	delete(c.openUsing, expr) // the types of its placeholders are known now
	owned := map[*ast.PlaceholderExpression]Type{}
	for placeholder, typ := range c.placeholderTypes {
		owned[placeholder] = typ
	}
	spec := c.speculativeChecker()
	spec.placeholderTypes = owned
	saved := saveCallAnnotations(expr)
	defer saved.restore()
	outside := false
	spec.boundNestedPlaceholders(env, expr, func(placeholder *ast.PlaceholderExpression) {
		index := 1
		if placeholder.Index != nil {
			index = *placeholder.Index
		}
		if index < 1 || index > len(want.Params) {
			outside = true
			return
		}
		owned[placeholder] = want.Params[index-1]
	})
	if outside {
		return nil, want
	}

	params := make([]*ast.FunctionParameter, len(want.Params))
	for i := range params {
		params[i] = ast.NewFunctionParameter(ast.NewIdentifier(fmt.Sprintf("__placeholder_%d", i+1)), nil)
	}
	expected := want
	if !c.closedType(want.Return) {
		expected.Return = UnknownType{}
	}
	lambda := ast.NewLambdaExpression(params, expr, nil, nil, nil, false)
	pending := len(spec.pendingDiagnostics)
	diags, typ := spec.checkLambdaExpressionWithExpectedType(env, lambda, &expected)
	diags = append(diags, spec.pendingDiagnostics[pending:]...)
	if got, ok := typ.(FunctionType); ok && len(diags) == 0 && c.closedType(got.Return) {
		want.Return = got.Return
	}
	return diags, want
}

// placeholderLambdaCall checks the body of a placeholder lambda that is called
// where it stands (`"a" |> (@ + 1)`) or by its name (`f := (@ + 1)`) with the
// types of the arguments. Each call has its own types, as for a generic function.
func (c *Checker) placeholderLambdaCall(env *Environment, call *ast.FunctionCall, args []Type, result Type) ([]Diagnostic, Type, bool) {
	body, scope := call.Callee, env
	if name, ok := body.(*ast.Identifier); ok {
		body, scope = env.lookupPlaceholderLambda(name.Name)
	}
	if body == nil || len(call.Using) != 0 || placeholderElement(body) {
		return nil, nil, false
	}
	fn, ok := c.infer[body].(FunctionType)
	if !ok || len(fn.Params) != len(args) || !undecidedPlaceholders(fn) || !c.isPlaceholderLambda(scope, body) {
		return nil, nil, false
	}
	if result == nil {
		result = UnknownType{}
	}
	for _, arg := range args {
		if !c.closedType(arg) {
			return nil, nil, false
		}
	}
	diags, typed := c.checkPlaceholderBody(scope, body, FunctionType{Params: args, Return: result})
	if !c.closedType(typed.Return) {
		return diags, UnknownType{}, true
	}
	return diags, typed.Return, true
}

// placeholderElement reports a placeholder in a literal inside expr, as in
// `Steps { all: [@ + 1] }.all[0]!!`: the element is the lambda, not expr.
func placeholderElement(expr ast.Expression) bool {
	found := false
	ast.Walk(expr, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.StructLiteral, *ast.ArrayLiteral, *ast.MapLiteral:
			found = found || ast.ContainsPlaceholder(node.(ast.Expression))
			return false
		}
		return !found
	})
	return found
}

func undecidedPlaceholders(fn FunctionType) bool {
	return isUnknownType(fn.Return) && !slices.ContainsFunc(fn.Params, func(param Type) bool { return !isUnknownType(param) })
}

// closedType reports a type without unknown parts and without parameters of
// other declarations, which a call has yet to infer.
func (c *Checker) closedType(t Type) bool {
	if t == nil || containsUnknownType(t) {
		return false
	}
	for _, name := range typeParameterNames(t) {
		if !c.typeParamInScope(name) {
			return false
		}
	}
	return true
}

// placeholderOwned reports an expression inside a placeholder lambda under
// check whose placeholders are that lambda's parameters.
func (c *Checker) placeholderOwned(expr ast.Expression) bool {
	if len(c.placeholderTypes) == 0 {
		return false
	}
	owned := false
	ast.Walk(expr, func(node ast.Node) bool {
		placeholder, ok := node.(*ast.PlaceholderExpression)
		if ok {
			_, ok = c.placeholderTypes[placeholder]
		}
		owned = owned || ok
		return !owned
	})
	return owned
}

// branchMayBeLambda reports a form whose inspected value has no placeholder: a
// branch in the position of a function may be the lambda instead
// (`maybe or { @ + 1 }`), which the lowering decides.
func branchMayBeLambda(expr ast.Expression) bool {
	switch n := expr.(type) {
	case *ast.OrElseExpression:
		return !ast.ContainsPlaceholder(n.Expression)
	case *ast.MatchExpression:
		return !ast.ContainsPlaceholder(n.Subject)
	case *ast.RescueExpression:
		return !ast.ContainsPlaceholder(n.MonitoredExpression)
	case *ast.IfExpression, *ast.EnsureExpression, *ast.BlockExpression, *ast.LoopExpression:
		return true
	}
	return false
}

func (c *Checker) isPlaceholderLambda(env *Environment, expr ast.Expression) bool {
	if isLambda(expr) || !ast.ContainsPlaceholder(expr) {
		return false
	}
	_, ok := c.placeholderLambdaPlan(env, expr)
	return ok
}

type receiverCheck struct {
	env   *Environment
	diags []Diagnostic
	typ   Type
}

// keepReceiverCheck checks the receiver of a method call and keeps the result
// for the check of the call itself. Without it each link of a chain
// `xs.map(@ + 1).map(@ * 2)` would check all links before it twice.
func (c *Checker) keepReceiverCheck(env *Environment, receiver ast.Expression) {
	if kept, ok := c.receiverChecks[receiver]; ok && kept.env == env {
		return
	}
	diags, typ := c.checkTypeNamePosition(env, receiver)
	if c.receiverChecks == nil {
		c.receiverChecks = map[ast.Expression]receiverCheck{}
	}
	c.receiverChecks[receiver] = receiverCheck{env: env, diags: diags, typ: typ}
}

func (c *Checker) checkMemberReceiver(env *Environment, receiver ast.Expression) ([]Diagnostic, Type) {
	if kept, ok := c.receiverChecks[receiver]; ok && kept.env == env {
		return kept.diags, kept.typ
	}
	return c.checkTypeNamePosition(env, receiver)
}
